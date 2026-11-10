import { signal } from '@angular/core';
import { TestBed } from '@angular/core/testing';
import { provideRouter } from '@angular/router';
import { RouterTestingHarness } from '@angular/router/testing';
import { routes } from './app.routes';
import { ClerkService } from './core/auth/clerk.service';
import { PlayersPage } from './features/players/players-page';
import { Home } from './pages/home/home';
import { NotFound } from './pages/not-found/not-found';

class FakeClerkService {
  readonly signedIn = signal(true);
  readonly userLabel = signal('Test User');
  readonly error = signal<string | null>(null);
  readonly ready = signal(true);
  readonly role = signal<string | null>('admin');
  readonly playerId = signal<string | null>(null);
}

describe('routes', () => {
  beforeEach(() => {
    TestBed.configureTestingModule({
      providers: [provideRouter(routes), { provide: ClerkService, useClass: FakeClerkService }],
    });
  });

  it('renders the home page at the root path', async () => {
    const harness = await RouterTestingHarness.create();
    const component = await harness.navigateByUrl('/', Home);

    expect(component).toBeInstanceOf(Home);
  });

  it('renders the not-found page for an unknown path', async () => {
    const harness = await RouterTestingHarness.create();
    const component = await harness.navigateByUrl('/unknown', NotFound);

    expect(component).toBeInstanceOf(NotFound);
  });

  it('lazy-loads the players feature shell', async () => {
    const harness = await RouterTestingHarness.create();
    const component = await harness.navigateByUrl('/players', PlayersPage);

    expect(component).toBeInstanceOf(PlayersPage);
  });
});
