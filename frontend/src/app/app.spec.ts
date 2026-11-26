import { signal } from '@angular/core';
import { TestBed } from '@angular/core/testing';
import { provideRouter } from '@angular/router';
import { App } from './app';
import { routes } from './app.routes';
import { ClerkService } from './core/auth/clerk.service';

class FakeClerkService {
  readonly signedIn = signal(true);
  readonly userLabel = signal('Test User');
  readonly error = signal<string | null>(null);
  readonly ready = signal(true);
  readonly role = signal<string | null>('admin');
  readonly playerId = signal<string | null>(null);

  signOut(): Promise<void> {
    return Promise.resolve();
  }
}

describe('App', () => {
  beforeEach(async () => {
    await TestBed.configureTestingModule({
      imports: [App],
      providers: [provideRouter(routes), { provide: ClerkService, useClass: FakeClerkService }],
    }).compileComponents();
  });

  it('creates the app', () => {
    const fixture = TestBed.createComponent(App);

    expect(fixture.componentInstance).toBeTruthy();
  });

  it('renders the shell landmarks and skip link', async () => {
    const fixture = TestBed.createComponent(App);
    await fixture.whenStable();

    const compiled = fixture.nativeElement as HTMLElement;

    expect(compiled.querySelector('header')).toBeTruthy();
    expect(compiled.querySelector('main#main-content')).toBeTruthy();
    expect(compiled.querySelector('footer')).toBeTruthy();
    expect(compiled.querySelectorAll('.nav-list a').length).toBe(6);
    expect(compiled.querySelector('.skip-link')?.getAttribute('href')).toBe('#main-content');
  });

  it('closes the phone drawer with Escape', async () => {
    const fixture = TestBed.createComponent(App);
    await fixture.whenStable();

    const app = fixture.componentInstance;
    app.toggleMenu();
    expect(app.menuOpen()).toBe(true);

    document.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape', bubbles: true }));

    expect(app.menuOpen()).toBe(false);
  });

  it('shows a player account only the areas it can use', async () => {
    const clerk = TestBed.inject(ClerkService) as unknown as FakeClerkService;
    clerk.role.set('player');
    clerk.playerId.set('player-1');

    const fixture = TestBed.createComponent(App);
    await fixture.whenStable();

    const compiled = fixture.nativeElement as HTMLElement;
    const labels = Array.from(compiled.querySelectorAll('.nav-list a')).map((link) =>
      link.textContent?.trim(),
    );

    expect(labels).toEqual([
      'Overview',
      'My profile',
      'Matches',
      'My performance',
      'My medical',
      'My contract',
    ]);
  });
});
