import { Component, inject } from '@angular/core';
import { Router, RouterLink, RouterLinkActive, RouterOutlet } from '@angular/router';
import { ClerkService } from './core/auth/clerk.service';

@Component({
  selector: 'app-root',
  imports: [RouterLink, RouterLinkActive, RouterOutlet],
  templateUrl: './app.html',
  styleUrl: './app.css',
})
export class App {
  readonly clerk = inject(ClerkService);
  private readonly router = inject(Router);

  async signOut(): Promise<void> {
    await this.clerk.signOut();
    await this.router.navigateByUrl('/sign-in');
  }
}
