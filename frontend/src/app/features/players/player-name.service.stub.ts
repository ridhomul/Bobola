import { signal } from '@angular/core';

/**
 * Stands in for the shared player-name lookup.
 *
 * The real service reads the squad through the API, which the page specs do
 * not expect. A stub keeps each page spec about its own screen.
 */
export class FakePlayerNameService {
  private readonly names = signal<ReadonlyMap<string, string>>(new Map());

  load(): void {
    // The stub holds no data; the page falls back to the identifier.
  }

  nameFor(playerId: string): string | null {
    return this.names().get(playerId) ?? null;
  }

  set(names: ReadonlyMap<string, string>): void {
    this.names.set(names);
  }
}
