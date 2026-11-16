import { signal } from '@angular/core';
import { TestBed } from '@angular/core/testing';
import { provideRouter } from '@angular/router';
import { of } from 'rxjs';
import { ClerkService } from '../../core/auth/clerk.service';
import { MatchApi } from '../../features/matches/match-api';
import { PlayerApi } from '../../features/players/player-api';
import { Home } from './home';

class FakeClerkService {
  readonly role = signal<string | null>('admin');
  readonly playerId = signal<string | null>(null);
  readonly signedIn = signal(true);
}

class FakeMatchApi {
  list(): ReturnType<MatchApi['list']> {
    return of({ items: [], total: 0, limit: 3, offset: 0 });
  }
}

class FakePlayerApi {
  list(): ReturnType<PlayerApi['list']> {
    return of({ items: [], total: 0, limit: 200, offset: 0 });
  }

  get(): ReturnType<PlayerApi['get']> {
    throw new Error('Not used in this test');
  }
}

describe('Home', () => {
  beforeEach(async () => {
    await TestBed.configureTestingModule({
      imports: [Home],
      providers: [
        provideRouter([]),
        { provide: ClerkService, useClass: FakeClerkService },
        { provide: MatchApi, useClass: FakeMatchApi },
        { provide: PlayerApi, useClass: FakePlayerApi },
      ],
    }).compileComponents();
  });

  it('renders the overview heading and the club summary line', async () => {
    const fixture = TestBed.createComponent(Home);
    await fixture.whenStable();

    const compiled = fixture.nativeElement as HTMLElement;

    expect(compiled.querySelector('h1')?.textContent).toContain('Overview');
    expect(compiled.textContent).toContain('No fixture scheduled');
  });
});
