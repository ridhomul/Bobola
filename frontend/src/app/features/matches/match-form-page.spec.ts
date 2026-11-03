import { provideHttpClient } from '@angular/common/http';
import {
  HttpTestingController,
  provideHttpClientTesting,
} from '@angular/common/http/testing';
import { TestBed } from '@angular/core/testing';
import { ActivatedRoute, Router, provideRouter } from '@angular/router';
import { vi } from 'vitest';
import { MatchFormPage } from './match-form-page';

describe('MatchFormPage', () => {
  let httpMock: HttpTestingController;

  beforeEach(() => {
    TestBed.configureTestingModule({
      imports: [MatchFormPage],
      providers: [
        provideHttpClient(),
        provideHttpClientTesting(),
        provideRouter([]),
        {
          provide: ActivatedRoute,
          useValue: { snapshot: { paramMap: { get: () => null } } },
        },
      ],
    });
    httpMock = TestBed.inject(HttpTestingController);
    vi.spyOn(TestBed.inject(Router), 'navigate').mockResolvedValue(true);
  });

  afterEach(() => {
    httpMock.verify();
  });

  function fillMatch(status: 'scheduled' | 'completed'): MatchFormPage {
    const fixture = TestBed.createComponent(MatchFormPage);
    fixture.detectChanges();

    const component = fixture.componentInstance;
    component.form.setValue({
      opponent: 'Synthetic Opponent',
      competition: 'Synthetic Cup',
      match_date: '2026-10-01',
      venue: '',
      home_away: 'home',
      match_status: status,
      goals_for: null,
      goals_against: null,
    });
    component.submit();
    return component;
  }

  it('maps server validation details to fields', () => {
    const component = fillMatch('completed');

    const request = httpMock.expectOne(
      (candidate) =>
        candidate.url === '/api/v1/matches' && candidate.method === 'POST',
    );
    request.flush(
      {
        error: {
          code: 'validation_error',
          message: 'Request validation failed',
          request_id: 'request-1',
          details: [
            { field: 'goals_for', reason: 'required' },
            { field: 'goals_against', reason: 'required' },
          ],
        },
      },
      { status: 400, statusText: 'Bad Request' },
    );

    expect(component.serverErrors()).toEqual({
      goals_for: 'required',
      goals_against: 'required',
    });
  });

  it('emits a POST when the form is valid', () => {
    fillMatch('scheduled');

    const request = httpMock.expectOne(
      (candidate) =>
        candidate.url === '/api/v1/matches' && candidate.method === 'POST',
    );
    expect(request.request.body).toMatchObject({
      opponent: 'Synthetic Opponent',
      match_status: 'scheduled',
      goals_for: null,
      goals_against: null,
    });
    request.flush(
      {
        id: '7c1d3e5f-2a4b-4c6d-8e0f-1a3b5c7d9e2f',
        opponent: 'Synthetic Opponent',
        competition: 'Synthetic Cup',
        match_date: '2026-10-01',
        venue: null,
        home_away: 'home',
        match_status: 'scheduled',
        goals_for: null,
        goals_against: null,
        created_at: '2026-11-03T10:00:00Z',
        updated_at: '2026-11-03T10:00:00Z',
      },
      { status: 201, statusText: 'Created' },
    );
  });
});
