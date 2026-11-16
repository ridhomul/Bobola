import { provideHttpClient } from '@angular/common/http';
import { HttpTestingController, provideHttpClientTesting } from '@angular/common/http/testing';
import { signal } from '@angular/core';
import { TestBed } from '@angular/core/testing';
import { provideRouter } from '@angular/router';
import { ClerkService } from '../../core/auth/clerk.service';
import { PerformancesPage } from './performances-page';
import { Performance, PerformanceSummary } from './performance.models';
import { PlayerNameService } from '../players/player-name.service';
import { FakePlayerNameService } from '../players/player-name.service.stub';

const mockPerformance: Performance = {
  id: '3b0e2f9a-3c4d-4e5f-8a9b-0c1d2e3f4a5b',
  player_id: '5b0e2f9a-3c4d-4e5f-8a9b-0c1d2e3f4a5b',
  match_id: '7b0e2f9a-3c4d-4e5f-8a9b-0c1d2e3f4a5b',
  match_date: '2026-11-01',
  minutes_played: 90,
  goals: 2,
  assists: 1,
  passes_completed: 45,
  passes_attempted: 50,
  key_passes: 3,
  tackles: 4,
  interceptions: 2,
  clearances: 1,
  shots: 5,
  shots_on_target: 3,
  yellow_cards: 1,
  red_cards: 0,
  created_at: '2026-11-02T10:00:00Z',
  updated_at: '2026-11-02T10:00:00Z',
};

const mockSummary: PerformanceSummary = {
  player_id: '5b0e2f9a-3c4d-4e5f-8a9b-0c1d2e3f4a5b',
  from: '2026-01-01',
  to: '2026-12-31',
  matches_played: 10,
  minutes_played: 890,
  goals: 7,
  assists: 4,
  passes_completed: 450,
  passes_attempted: 520,
  pass_accuracy_percentage: 86.54,
  key_passes: 22,
  tackles: 18,
  interceptions: 12,
  clearances: 5,
  shots: 35,
  shots_on_target: 20,
  shot_accuracy_percentage: 57.14,
  yellow_cards: 2,
  red_cards: 0,
};

describe('PerformancesPage', () => {
  let httpMock: HttpTestingController;

  beforeEach(() => {
    TestBed.configureTestingModule({
      imports: [PerformancesPage],
      providers: [
        provideHttpClient(),
        provideHttpClientTesting(),
        provideRouter([]),
        { provide: PlayerNameService, useClass: FakePlayerNameService },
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
    const fixture = TestBed.createComponent(PerformancesPage);
    fixture.detectChanges();

    expect(fixture.nativeElement.querySelector('app-loading-state')).toBeTruthy();

    const request = httpMock.expectOne((r) => r.url === '/api/v1/performances');
    request.flush({ items: [], total: 0, limit: 20, offset: 0 });
    fixture.detectChanges();

    expect(fixture.nativeElement.querySelector('app-empty-state')).toBeTruthy();
  });

  it('renders a performance record in the table', () => {
    const fixture = TestBed.createComponent(PerformancesPage);
    fixture.detectChanges();

    const request = httpMock.expectOne((r) => r.url === '/api/v1/performances');
    request.flush({ items: [mockPerformance], total: 1, limit: 20, offset: 0 });
    fixture.detectChanges();

    const text = fixture.nativeElement.textContent as string;
    expect(text).toContain('2026-11-01');
    expect(text).toContain("90'");
    expect(text).toContain('45/50');
    expect(text).toContain('Showing 1–1 of 1');
  });

  it('renders error state on API failure', () => {
    const fixture = TestBed.createComponent(PerformancesPage);
    fixture.detectChanges();

    const request = httpMock.expectOne((r) => r.url === '/api/v1/performances');
    request.flush(
      {
        error: {
          code: 'internal_error',
          message: 'Internal server error',
          request_id: 'req-err-1',
        },
      },
      { status: 500, statusText: 'Internal Server Error' },
    );
    fixture.detectChanges();

    const text = fixture.nativeElement.textContent as string;
    expect(text).toContain('Something went wrong');
    expect(text).toContain('req-err-1');
  });

  it('loads and renders summary statistics', () => {
    const fixture = TestBed.createComponent(PerformancesPage);
    fixture.detectChanges();

    const listReq = httpMock.expectOne((r) => r.url === '/api/v1/performances');
    listReq.flush({ items: [], total: 0, limit: 20, offset: 0 });
    fixture.detectChanges();

    // Switch to summary view
    fixture.componentInstance.setView('summary');
    fixture.detectChanges();

    fixture.componentInstance.summaryFilters.patchValue({
      player_id: '5b0e2f9a-3c4d-4e5f-8a9b-0c1d2e3f4a5b',
    });
    fixture.componentInstance.loadSummary();
    fixture.detectChanges();

    const summaryReq = httpMock.expectOne((r) => r.url === '/api/v1/performances/summary');
    summaryReq.flush(mockSummary);
    fixture.detectChanges();

    const text = fixture.nativeElement.textContent as string;
    expect(text).toContain('Player Performance Summary');
    expect(text).toContain('86.54%');
    expect(text).toContain('57.14%');
  });

  it('handles create performance validation errors from server', () => {
    const fixture = TestBed.createComponent(PerformancesPage);
    fixture.detectChanges();

    const listReq = httpMock.expectOne((r) => r.url === '/api/v1/performances');
    listReq.flush({ items: [], total: 0, limit: 20, offset: 0 });
    fixture.detectChanges();

    // Switch to form view
    fixture.componentInstance.setView('form');
    fixture.detectChanges();

    fixture.componentInstance.createForm.patchValue({
      player_id: '5b0e2f9a-3c4d-4e5f-8a9b-0c1d2e3f4a5b',
      match_id: '7b0e2f9a-3c4d-4e5f-8a9b-0c1d2e3f4a5b',
      minutes_played: 90,
      goals: 0,
      assists: 0,
      passes_completed: 10,
      passes_attempted: 5, // invalid on server
      key_passes: 0,
      tackles: 0,
      interceptions: 0,
      clearances: 0,
      shots: 0,
      shots_on_target: 0,
      yellow_cards: 0,
      red_cards: 0,
    });

    fixture.componentInstance.submitCreate();
    fixture.detectChanges();

    const postReq = httpMock.expectOne(
      (r) => r.url === '/api/v1/performances' && r.method === 'POST',
    );
    postReq.flush(
      {
        error: {
          code: 'validation_error',
          message: 'Request validation failed',
          request_id: 'req-val-1',
          details: [{ field: 'passes_completed', reason: 'exceeds_attempted' }],
        },
      },
      { status: 400, statusText: 'Bad Request' },
    );
    fixture.detectChanges();

    const text = fixture.nativeElement.textContent as string;
    expect(text).toContain('Completed passes cannot exceed attempted passes.');
  });
});
