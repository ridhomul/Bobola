import { Injectable, computed, inject, signal } from '@angular/core';
import { catchError, of } from 'rxjs';
import { PermissionsService } from '../../core/auth/permissions.service';
import { PlayerApi } from './player-api';

/**
 * Resolves player IDs to player names for the lists that only carry an ID.
 *
 * The performance, medical, and contract APIs reference a player by ID only.
 * Rather than print a truncated UUID in the identity column, this service
 * loads the squad once and keeps the names to hand. The lookup is only
 * attempted when the signed-in role may read the player list; other roles keep
 * the identifier, so nothing is fetched that the backend would refuse.
 */
@Injectable({ providedIn: 'root' })
export class PlayerNameService {
  private readonly playerApi = inject(PlayerApi);
  private readonly permissions = inject(PermissionsService);

  private readonly names = signal<ReadonlyMap<string, string>>(new Map());
  private readonly loaded = signal(false);
  private requested = false;

  readonly available = computed(() => this.names().size > 0);

  /** Loads the squad once. Safe to call from any screen. */
  load(): void {
    if (this.requested || !this.permissions.can('player:read')) {
      return;
    }
    this.requested = true;

    this.playerApi
      .list({ limit: 200, archived: 'all', sort: 'full_name' })
      .pipe(
        catchError(() => {
          this.loaded.set(true);
          return of(null);
        }),
      )
      .subscribe((result) => {
        if (result) {
          const names = new Map<string, string>();
          for (const player of result.items) {
            names.set(player.id, player.full_name);
          }
          this.names.set(names);
        }
        this.loaded.set(true);
      });
  }

  /** The player's name, or null when it is not known. */
  nameFor(playerId: string): string | null {
    return this.names().get(playerId) ?? null;
  }
}
