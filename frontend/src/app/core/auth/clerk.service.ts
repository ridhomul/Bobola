import type { Clerk } from '@clerk/clerk-js';
import { Injectable, inject, signal } from '@angular/core';
import { RuntimeConfigService } from '../config/runtime-config.service';

const CLERK_UI_URL = 'https://%s/npm/@clerk/ui@1/dist/ui.browser.js';

interface ClerkWindow extends Window {
  __internal_ClerkUICtor?: unknown;
}

/** Owns the Clerk browser session and exposes the current auth state. */
@Injectable({ providedIn: 'root' })
export class ClerkService {
  private readonly config = inject(RuntimeConfigService);
  private clerk: Clerk | null = null;
  private unsubscribe: (() => void) | null = null;

  readonly ready = signal(false);
  readonly signedIn = signal(false);
  readonly userLabel = signal<string | null>(null);
  readonly error = signal<string | null>(null);
  readonly role = signal<string | null>(null);
  readonly playerId = signal<string | null>(null);

  async initialize(): Promise<void> {
    if (this.ready() || this.error()) {
      return;
    }

    const publishableKey = this.config.clerkPublishableKey;
    if (!publishableKey) {
      this.error.set(
        'Authentication is not configured. Set CLERK_PUBLISHABLE_KEY for the frontend.',
      );
      return;
    }

    try {
      const domain = clerkDomain(publishableKey);
      await loadClerkUi(domain);

      const ui = (window as ClerkWindow).__internal_ClerkUICtor;
      const { Clerk } = await import('@clerk/clerk-js');
      const clerk = new Clerk(publishableKey);
      await clerk.load({
        ui: { ClerkUI: ui },
        appearance: {
          variables: {
            colorPrimary: '#005d1f',
            colorText: '#0b2a18',
            colorTextSecondary: '#4f6357',
            colorBackground: '#ffffff',
            colorInputBackground: '#ffffff',
            colorInputText: '#0b2a18',
            borderRadius: '0.375rem',
            fontFamily: '"IBM Plex Sans", "Segoe UI", system-ui, sans-serif',
            fontSize: '0.875rem',
          },
          elements: {
            card: {
              boxShadow: 'none',
              border: '1px solid #e3e8e0',
              borderRadius: '0.5rem',
            },
            cardBox: {
              boxShadow: 'none',
              border: '1px solid #e3e8e0',
              borderRadius: '0.5rem',
            },
            header: { display: 'none' },
            footer: { background: 'transparent' },
            // Clerk's default buttons carry a focus ring and a drop shadow.
            // The house style wants a flat fill with no depth on anything at
            // rest, so it is removed and the ring becomes a plain border.
            formButtonPrimary: {
              backgroundColor: '#005d1f',
              color: '#ffffff',
              borderRadius: '999px',
              boxShadow: 'none', /* taste-skill-ignore: Clerk's own drop shadow, removed to keep the button flat. */
              border: '1px solid #005d1f',
            },
            socialButtonsBlockButton: {
              backgroundColor: '#ffffff',
              color: '#0b2a18',
              boxShadow: 'none',
              border: '1px solid #e3e8e0',
            },
          },
        },
      } as Parameters<Clerk['load']>[0]);

      this.clerk = clerk;
      this.sync(clerk);
      void this.refreshClaims();
      this.unsubscribe = clerk.addListener(() => {
        this.sync(clerk);
        void this.refreshClaims();
      });
      this.ready.set(true);
    } catch {
      this.error.set('Could not initialize sign-in. Try again later.');
    }
  }

  async token(): Promise<string | null> {
    if (!this.clerk?.session) {
      this.applyClaims(null);
      return null;
    }
    const token = await this.clerk.session.getToken();
    this.applyClaims(token ?? null);
    return token ?? null;
  }

  async signOut(): Promise<void> {
    await this.clerk?.signOut();
    this.signedIn.set(false);
    this.userLabel.set(null);
    this.role.set(null);
    this.playerId.set(null);
  }

  mountSignIn(node: HTMLDivElement): void {
    this.clerk?.mountSignIn(node);
  }

  destroy(): void {
    this.unsubscribe?.();
    this.unsubscribe = null;
  }

  private sync(clerk: Clerk): void {
    this.signedIn.set(clerk.isSignedIn);
    const user = clerk.user;
    this.userLabel.set(
      user?.fullName ?? user?.primaryEmailAddress?.emailAddress ?? user?.id ?? null,
    );
  }

  private async refreshClaims(): Promise<void> {
    if (!this.clerk?.session) {
      this.applyClaims(null);
      return;
    }
    this.applyClaims(await this.clerk.session.getToken());
  }

  private applyClaims(token: string | null): void {
    const claims = token ? decodeJwtPayload(token) : null;
    const role = typeof claims?.['role'] === 'string' ? claims['role'] : null;
    const playerId = typeof claims?.['player_id'] === 'string' ? claims['player_id'] : null;
    this.role.set(role);
    this.playerId.set(playerId);
  }
}

function clerkDomain(publishableKey: string): string {
  const encoded = publishableKey.split('_')[2];
  if (!encoded) {
    throw new Error('Invalid Clerk publishable key');
  }
  return atob(encoded).replace(/\$$/, '');
}

async function loadClerkUi(domain: string): Promise<void> {
  const target = window as ClerkWindow;
  if (target.__internal_ClerkUICtor) {
    return;
  }

  await new Promise<void>((resolve, reject) => {
    const script = document.createElement('script');
    script.src = CLERK_UI_URL.replace('%s', domain);
    script.async = true;
    script.crossOrigin = 'anonymous';
    script.onload = () => resolve();
    script.onerror = () => reject(new Error('Failed to load Clerk UI'));
    document.head.appendChild(script);
  });
}

function decodeJwtPayload(token: string): Record<string, unknown> | null {
  const parts = token.split('.');
  if (parts.length < 2) {
    return null;
  }
  const base64 = parts[1].replace(/-/g, '+').replace(/_/g, '/');
  const padded = base64.padEnd(Math.ceil(base64.length / 4) * 4, '=');
  try {
    return JSON.parse(atob(padded)) as Record<string, unknown>;
  } catch {
    return null;
  }
}
