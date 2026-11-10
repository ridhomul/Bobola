import { provideHttpClient } from '@angular/common/http';
import { HttpTestingController, provideHttpClientTesting } from '@angular/common/http/testing';
import { signal } from '@angular/core';
import { TestBed } from '@angular/core/testing';
import { provideRouter } from '@angular/router';
import { ClerkService } from '../../core/auth/clerk.service';
import { PlayersPage } from './players-page';
import { Player } from './player.models';

const player: Player = {
  id: '5b0e2f9a-3c4d-4e5f-8a9b-0c1d2e3f4a5b',
  full_name: 'Synthetic Player',
  date_of_birth: '2000-01-15',
  nationality: 'ID',
  position: 'midfielder',
  dominant_foot: 'right',
  height_cm: 175,
  weight_kg: 70.5,
  jersey_number: 8,
  current_club_status: 'active',
  archived_at: null,
  profile_photo_url: null,
  created_at: '2026-11-03T10:00:00Z',
  updated_at: '2026-11-03T10:00:00Z',
};

describe('PlayersPage', () => {
  let httpMock: HttpTestingController;

  beforeEach(() => {
    TestBed.configureTestingModule({
      imports: [PlayersPage],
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
    const fixture = TestBed.createComponent(PlayersPage);
    fixture.detectChanges();

    expect(fixture.nativeElement.querySelector('app-loading-state')).toBeTruthy();

    const request = httpMock.expectOne((candidate) => candidate.url === '/api/v1/players');
    request.flush({ items: [], total: 0, limit: 20, offset: 0 });
    fixture.detectChanges();

    expect(fixture.nativeElement.querySelector('app-empty-state')).toBeTruthy();
  });

  it('renders a player row', () => {
    const fixture = TestBed.createComponent(PlayersPage);
    fixture.detectChanges();

    const request = httpMock.expectOne((candidate) => candidate.url === '/api/v1/players');
    request.flush({ items: [player], total: 1, limit: 20, offset: 0 });
    fixture.detectChanges();

    const text = fixture.nativeElement.textContent as string;
    expect(text).toContain('Synthetic Player');
    expect(text).toContain('active');
    expect(text).toContain('Showing 1–1 of 1');
  });

  it('renders the shared error state', () => {
    const fixture = TestBed.createComponent(PlayersPage);
    fixture.detectChanges();

    const request = httpMock.expectOne((candidate) => candidate.url === '/api/v1/players');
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
