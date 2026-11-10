import { Injectable } from '@angular/core';

export interface RuntimeConfig {
  readonly clerkPublishableKey: string;
}

/** Loads browser-visible runtime configuration before the app bootstraps. */
@Injectable({ providedIn: 'root' })
export class RuntimeConfigService {
  private config: RuntimeConfig = { clerkPublishableKey: '' };
  private loaded = false;

  async load(): Promise<void> {
    if (this.loaded) {
      return;
    }
    this.loaded = true;

    try {
      const response = await fetch('/config.json', { cache: 'no-store' });
      if (!response.ok) {
        return;
      }
      const raw = (await response.json()) as {
        clerkPublishableKey?: unknown;
      };
      if (typeof raw.clerkPublishableKey === 'string') {
        this.config = {
          clerkPublishableKey: raw.clerkPublishableKey.trim(),
        };
      }
    } catch {
      // Leave the key empty. ClerkService reports the configuration error.
    }
  }

  get clerkPublishableKey(): string {
    return this.config.clerkPublishableKey;
  }
}
