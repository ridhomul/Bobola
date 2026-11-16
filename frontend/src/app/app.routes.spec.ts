import { signal } from '@angular/core';
import { TestBed } from '@angular/core/testing';
import { provideRouter } from '@angular/router';
import { RouterTestingHarness } from '@angular/router/testing';
import { of } from 'rxjs';
import { routes } from './app.routes';
import { ClerkService } from './core/auth/clerk.service';
import { MatchApi } from './features/matches/match-api';
import { PlayerApi } from './features/players/player-api';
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

class FakeMatchApi {
  list(): ReturnType<MatchApi['list']> {
    return of({ items: [], total: 0, limit: 3, offset: 0 });
  }
}

class FakePlayerApi {
  list(): ReturnType<PlayerApi['list']> {
    return of({ items: [], total: 0, limit: 20, offset: 0 });
  }

  get(): ReturnType<PlayerApi['get']> {
    throw new Error('Not used in this test');
  }
}

describe('routes', () => {
  beforeEach(() => {
    TestBed.configureTestingModule({
      providers: [
        provideRouter(routes),
        { provide: ClerkService, useClass: FakeClerkService },
        { provide: MatchApi, useClass: FakeMatchApi },
        { provide: PlayerApi, useClass: FakePlayerApi },
      ],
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
