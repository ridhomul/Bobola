import {
  ChangeDetectionStrategy,
  Component,
  HostListener,
  computed,
  inject,
  signal,
} from '@angular/core';
import { takeUntilDestroyed } from '@angular/core/rxjs-interop';
import { NavigationEnd, Router, RouterLink, RouterLinkActive, RouterOutlet } from '@angular/router';
import { filter } from 'rxjs';
import { ClerkService } from './core/auth/clerk.service';
import { PermissionsService } from './core/auth/permissions.service';
import { BrandMark } from './shared/ui/brand-mark/brand-mark';
import { NavIcon, NavIconName } from './shared/ui/nav-icon/nav-icon';

interface NavItem {
  readonly label: string;
  readonly path: string;
  readonly icon: NavIconName;
  readonly exact: boolean;
}

const ROLE_LABELS: Record<string, string> = {
  admin: 'Administrator',
  director: 'Director',
  coach: 'Head coach',
  scout: 'Scout',
  medical: 'Medical staff',
  player: 'Player',
};

@Component({
  selector: 'app-root',
  imports: [RouterLink, RouterLinkActive, RouterOutlet, NavIcon, BrandMark],
  templateUrl: './app.html',
  styleUrl: './app.css',
  changeDetection: ChangeDetectionStrategy.OnPush,
})
export class App {
  readonly clerk = inject(ClerkService);
  readonly permissions = inject(PermissionsService);
  private readonly router = inject(Router);

  readonly menuOpen = signal(false);
  readonly pageLabel = signal('Overview');
  readonly isAuthPage = signal(false);

  readonly navItems = computed<readonly NavItem[]>(() => {
    const items: NavItem[] = [{ label: 'Overview', path: '/', icon: 'overview', exact: true }];

    if (this.permissions.can('player:read')) {
      items.push({ label: 'Squad', path: '/players', icon: 'players', exact: false });
    } else if (this.permissions.can('player:own') && this.clerk.playerId()) {
      items.push({
        label: 'My profile',
        path: `/players/${this.clerk.playerId()}`,
        icon: 'profile',
        exact: true,
      });
    }

    if (this.permissions.can('match:read')) {
      items.push({ label: 'Matches', path: '/matches', icon: 'matches', exact: false });
    }

    const performanceRead = this.permissions.can('performance:read');
    if (performanceRead || this.permissions.can('performance:own')) {
      items.push({
        label: performanceRead ? 'Performance' : 'My performance',
        path: '/performances',
        icon: 'performance',
        exact: false,
      });
    }

    if (this.permissions.canReadMedical()) {
      const ownOnly =
        this.permissions.can('medical:own') &&
        !this.permissions.can('medical:read') &&
        !this.permissions.can('medical:summary');
      items.push({
        label: ownOnly ? 'My medical' : 'Medical',
        path: '/medical',
        icon: 'medical',
        exact: false,
      });
    }

    if (this.permissions.canReadContract()) {
      const ownOnly =
        this.permissions.can('contract:own') &&
        !this.permissions.can('contract:read') &&
        !this.permissions.can('contract:summary');
      items.push({
        label: ownOnly ? 'My contract' : 'Contracts',
        path: '/contracts',
        icon: 'contracts',
        exact: false,
      });
    }

    return items;
  });

  readonly roleLabel = computed(() => {
    const role = this.clerk.role();
    return role ? (ROLE_LABELS[role] ?? role) : 'Club account';
  });

  /**
   * The signed-in account as it should read in the sidebar. A person's name
   * is used when the directory holds one; otherwise the local part of the
   * address is used, so the sidebar never shows a full email address.
   */
  readonly accountName = computed(() => {
    const label = this.clerk.userLabel();
    if (!label) {
      return 'Club account';
    }
    if (label.includes('@')) {
      const local = label.split('@')[0] ?? '';
      return local || 'Club account';
    }
    return label;
  });

  readonly initials = computed(() => {
    const label = this.accountName();
    const words = label
      .split(/[\s._-]+/)
      .map((word) => word.trim())
      .filter(Boolean)
      .slice(0, 2);
    return words.map((word) => word[0]?.toUpperCase()).join('') || 'FC';
  });

  readonly today = new Intl.DateTimeFormat('en-GB', {
    weekday: 'short',
    day: 'numeric',
    month: 'short',
  }).format(new Date());

  constructor() {
    this.router.events
      .pipe(
        filter((event): event is NavigationEnd => event instanceof NavigationEnd),
        takeUntilDestroyed(),
      )
      .subscribe((event) => {
        this.closeMenu();
        this.pageLabel.set(this.labelForUrl(event.urlAfterRedirects));
        this.isAuthPage.set(event.urlAfterRedirects.startsWith('/sign-in'));
      });

    this.pageLabel.set(this.labelForUrl(this.router.url));
    this.isAuthPage.set(this.router.url.startsWith('/sign-in'));
  }

  toggleMenu(): void {
    this.menuOpen.update((open) => !open);
  }

  closeMenu(): void {
    this.menuOpen.set(false);
  }

  /**
   * On a phone the drawer covers the page, so Escape must close it the way it
   * closes any other overlay. Clearing an already-closed drawer is a no-op.
   */
  @HostListener('document:keydown.escape')
  closeMenuOnEscape(): void {
    this.menuOpen.set(false);
  }

  async signOut(): Promise<void> {
    this.closeMenu();
    await this.clerk.signOut();
    await this.router.navigateByUrl('/sign-in');
  }

  private labelForUrl(url: string): string {
    const path = url.split('?')[0] ?? '/';

    if (path === '/') {
      return 'Overview';
    }
    if (path === '/sign-in') {
      return 'Sign in';
    }
    if (path === '/players/new') {
      return 'New player';
    }
    if (/^\/players\/[^/]+\/edit$/.test(path)) {
      return 'Edit player';
    }
    if (path.startsWith('/players')) {
      return this.permissions.can('player:read') ? 'Squad' : 'My profile';
    }
    if (path === '/matches/new') {
      return 'New match';
    }
    if (/^\/matches\/[^/]+\/edit$/.test(path)) {
      return 'Edit match';
    }
    if (path.startsWith('/matches')) {
      return 'Matches';
    }
    if (path.startsWith('/performances')) {
      return this.permissions.can('performance:read') ? 'Performance' : 'My performance';
    }
    if (path.startsWith('/medical')) {
      const ownOnly =
        this.permissions.can('medical:own') &&
        !this.permissions.can('medical:read') &&
        !this.permissions.can('medical:summary');
      return ownOnly ? 'My medical' : 'Medical';
    }
    if (path.startsWith('/contracts')) {
      const ownOnly =
        this.permissions.can('contract:own') &&
        !this.permissions.can('contract:read') &&
        !this.permissions.can('contract:summary');
      return ownOnly ? 'My contract' : 'Contracts';
    }
    return 'Club desk';
  }
}
