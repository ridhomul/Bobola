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
      await clerk.load({ ui: { ClerkUI: ui } } as Parameters<Clerk['load']>[0]);

      this.clerk = clerk;
      this.sync(clerk);
      this.unsubscribe = clerk.addListener(() => this.sync(clerk));
      this.ready.set(true);
    } catch {
      this.error.set('Could not initialize sign-in. Try again later.');
    }
  }

  async token(): Promise<string | null> {
    if (!this.clerk?.session) {
      return null;
    }
    return this.clerk.session.getToken();
  }

  async signOut(): Promise<void> {
    await this.clerk?.signOut();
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
