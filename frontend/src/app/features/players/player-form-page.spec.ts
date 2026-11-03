import { provideHttpClient } from '@angular/common/http';
import {
  HttpTestingController,
  provideHttpClientTesting,
} from '@angular/common/http/testing';
import { TestBed } from '@angular/core/testing';
import { ActivatedRoute, Router, provideRouter } from '@angular/router';
import { vi } from 'vitest';
import { PlayerFormPage } from './player-form-page';

describe('PlayerFormPage', () => {
  let httpMock: HttpTestingController;

  beforeEach(() => {
    TestBed.configureTestingModule({
      imports: [PlayerFormPage],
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

  it('maps server validation details to fields', () => {
    const fixture = TestBed.createComponent(PlayerFormPage);
    fixture.detectChanges();

    const component = fixture.componentInstance;
    component.form.setValue({
      full_name: 'Synthetic Player',
      date_of_birth: '2000-01-15',
      nationality: 'ID',
      position: 'midfielder',
      dominant_foot: 'right',
      height_cm: 175,
      weight_kg: 70.5,
      jersey_number: 8,
      current_club_status: 'active',
    });
    component.submit();

    const request = httpMock.expectOne(
      (candidate) =>
        candidate.url === '/api/v1/players' && candidate.method === 'POST',
    );
    request.flush(
      {
        error: {
          code: 'validation_error',
          message: 'Request validation failed',
          request_id: 'request-1',
          details: [{ field: 'jersey_number', reason: 'duplicate' }],
        },
      },
      { status: 400, statusText: 'Bad Request' },
    );

    expect(component.serverErrors()).toEqual({ jersey_number: 'duplicate' });
  });

  it('renders a general error for a non-validation failure', () => {
    const fixture = TestBed.createComponent(PlayerFormPage);
    fixture.detectChanges();

    const component = fixture.componentInstance;
    component.form.setValue({
      full_name: 'Synthetic Player',
      date_of_birth: '2000-01-15',
      nationality: 'ID',
      position: 'midfielder',
      dominant_foot: 'right',
      height_cm: null,
      weight_kg: null,
      jersey_number: null,
      current_club_status: 'active',
    });
    component.submit();

    const request = httpMock.expectOne(
      (candidate) =>
        candidate.url === '/api/v1/players' && candidate.method === 'POST',
    );
    request.flush(
      {
        error: {
          code: 'internal_error',
          message: 'Internal server error',
          request_id: 'request-2',
        },
      },
      { status: 500, statusText: 'Internal Server Error' },
    );

    expect(component.generalError()?.code).toBe('internal_error');
  });
});
