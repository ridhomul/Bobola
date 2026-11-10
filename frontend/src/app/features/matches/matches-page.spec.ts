import { provideHttpClient } from '@angular/common/http';
import { HttpTestingController, provideHttpClientTesting } from '@angular/common/http/testing';
import { signal } from '@angular/core';
import { TestBed } from '@angular/core/testing';
import { provideRouter } from '@angular/router';
import { ClerkService } from '../../core/auth/clerk.service';
import { MatchesPage } from './matches-page';
import { Match } from './match.models';

const match: Match = {
  id: '7c1d3e5f-2a4b-4c6d-8e0f-1a3b5c7d9e2f',
  opponent: 'Synthetic Opponent',
  competition: 'Synthetic League',
  match_date: '2026-10-01',
  venue: 'Synthetic Stadium',
  home_away: 'home',
  match_status: 'completed',
  goals_for: 2,
  goals_against: 1,
  created_at: '2026-11-03T10:00:00Z',
  updated_at: '2026-11-03T10:00:00Z',
};

describe('MatchesPage', () => {
  let httpMock: HttpTestingController;

  beforeEach(() => {
    TestBed.configureTestingModule({
      imports: [MatchesPage],
      providers: [
        provideHttpClient(),
        provideHttpClientTesting(),
        provideRouter([]),
        {
          provide: ClerkService,
          useValue: { role: signal('admin'), playerId: signal(null) },
        },
      ],
    });
    httpMock = TestBed.inject(HttpTestingController);
  });

  afterEach(() => {
    httpMock.verify();
  });

  it('shows loading, then an empty state', () => {
    const fixture = TestBed.createComponent(MatchesPage);
    fixture.detectChanges();

    expect(fixture.nativeElement.querySelector('app-loading-state')).toBeTruthy();

    const request = httpMock.expectOne((candidate) => candidate.url === '/api/v1/matches');
    request.flush({ items: [], total: 0, limit: 20, offset: 0 });
    fixture.detectChanges();

    expect(fixture.nativeElement.querySelector('app-empty-state')).toBeTruthy();
  });

  it('renders a match row with its score', () => {
    const fixture = TestBed.createComponent(MatchesPage);
    fixture.detectChanges();

    const request = httpMock.expectOne((candidate) => candidate.url === '/api/v1/matches');
    request.flush({ items: [match], total: 1, limit: 20, offset: 0 });
    fixture.detectChanges();

    const text = fixture.nativeElement.textContent as string;
    expect(text).toContain('Synthetic Opponent');
    expect(text).toContain('2–1');
    expect(text).toContain('Showing 1–1 of 1');
  });

  it('renders the shared error state', () => {
    const fixture = TestBed.createComponent(MatchesPage);
    fixture.detectChanges();

    const request = httpMock.expectOne((candidate) => candidate.url === '/api/v1/matches');
    request.flush(
      {
        error: {
          code: 'internal_error',
          message: 'Internal server error',
          request_id: 'request-1',
        },
      },
      { status: 500, statusText: 'Internal Server Error' },
    );
    fixture.detectChanges();

    const text = fixture.nativeElement.textContent as string;
    expect(text).toContain('Something went wrong');
    expect(text).toContain('request-1');
  });
});
