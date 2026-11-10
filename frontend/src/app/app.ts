import { Component, inject } from '@angular/core';
import { Router, RouterLink, RouterLinkActive, RouterOutlet } from '@angular/router';
import { ClerkService } from './core/auth/clerk.service';
import { Permission, PermissionsService } from './core/auth/permissions.service';

@Component({
  selector: 'app-root',
  imports: [RouterLink, RouterLinkActive, RouterOutlet],
  templateUrl: './app.html',
  styleUrl: './app.css',
})
export class App {
  readonly clerk = inject(ClerkService);
  readonly permissions = inject(PermissionsService);
  private readonly router = inject(Router);

  async signOut(): Promise<void> {
    await this.clerk.signOut();
    await this.router.navigateByUrl('/sign-in');
  }

  can(permission: Permission): boolean {
    return this.permissions.can(permission);
  }

  playerLink(): string {
    if (this.permissions.can('player:read')) {
      return '/players';
    }
    const playerId = this.clerk.playerId();
    return playerId ? `/players/${playerId}` : '/players';
  }
}
