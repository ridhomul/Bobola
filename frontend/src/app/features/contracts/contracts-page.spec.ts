import { provideHttpClient } from '@angular/common/http';
import { HttpTestingController, provideHttpClientTesting } from '@angular/common/http/testing';
import { signal } from '@angular/core';
import { TestBed } from '@angular/core/testing';
import { provideRouter } from '@angular/router';
import { ClerkService } from '../../core/auth/clerk.service';
import { ContractsPage } from './contracts-page';
import { Contract } from './contract.models';
import { PlayerNameService } from '../players/player-name.service';
import { FakePlayerNameService } from '../players/player-name.service.stub';

const mockContract: Contract = {
  id: '8b0e2f9a-3c4d-4e5f-8a9b-0c1d2e3f4a5b',
  player_id: '5b0e2f9a-3c4d-4e5f-8a9b-0c1d2e3f4a5b',
  start_date: '2026-07-01',
  end_date: '2029-06-30',
  salary: {
    amount: '180000.00',
    currency: 'EUR',
    period: 'annual',
  },
  contract_status: 'active',
  renewal: {
    option_type: 'club_option',
    extension_months: 12,
    notification_deadline: '2029-05-31',
    terms: 'Club holds option for 1 additional year with 10% salary bump.',
  },
  created_at: '2026-07-01T10:00:00Z',
  updated_at: '2026-07-01T10:00:00Z',
};

describe('ContractsPage', () => {
  let httpMock: HttpTestingController;

  beforeEach(() => {
    TestBed.configureTestingModule({
      imports: [ContractsPage],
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
    const fixture = TestBed.createComponent(ContractsPage);
    fixture.detectChanges();

    expect(fixture.nativeElement.querySelector('app-loading-state')).toBeTruthy();

    const request = httpMock.expectOne((r) => r.url === '/api/v1/contracts');
    request.flush({ items: [], total: 0, limit: 20, offset: 0 });
    fixture.detectChanges();

    expect(fixture.nativeElement.querySelector('app-empty-state')).toBeTruthy();
  });

  it('renders a contract record in the table', () => {
    const fixture = TestBed.createComponent(ContractsPage);
    fixture.detectChanges();

    const request = httpMock.expectOne((r) => r.url === '/api/v1/contracts');
    request.flush({ items: [mockContract], total: 1, limit: 20, offset: 0 });
    fixture.detectChanges();

    const text = fixture.nativeElement.textContent as string;
    expect(text).toContain('180000.00 EUR');
    expect(text).toContain('annual');
    expect(text).toContain('active');
    expect(text).toContain('Club Option');
    expect(text).toContain('Showing 1–1 of 1');
  });

  it('renders error state on API failure', () => {
    const fixture = TestBed.createComponent(ContractsPage);
    fixture.detectChanges();

    const request = httpMock.expectOne((r) => r.url === '/api/v1/contracts');
    request.flush(
      {
        error: {
          code: 'internal_error',
          message: 'Internal server error',
          request_id: 'ct-err-1',
        },
      },
      { status: 500, statusText: 'Internal Server Error' },
    );
    fixture.detectChanges();

    const text = fixture.nativeElement.textContent as string;
    expect(text).toContain('Something went wrong');
    expect(text).toContain('ct-err-1');
  });

  it('views contract detail record and displays renewal clauses', () => {
    const fixture = TestBed.createComponent(ContractsPage);
    fixture.detectChanges();

    const request = httpMock.expectOne((r) => r.url === '/api/v1/contracts');
    request.flush({ items: [mockContract], total: 1, limit: 20, offset: 0 });
    fixture.detectChanges();

    fixture.componentInstance.viewDetail(mockContract);
    const detailRequest = httpMock.expectOne(
      (r) => r.url === '/api/v1/contracts/' + mockContract.id,
    );
    detailRequest.flush(mockContract);
    fixture.detectChanges();

    const text = fixture.nativeElement.textContent as string;
    expect(text).toContain('Contract Details');
    expect(text).toContain('12 months');
    expect(text).toContain('Club holds option for 1 additional year with 10% salary bump.');
  });

  it('handles server validation error when creating a contract', () => {
    const fixture = TestBed.createComponent(ContractsPage);
    fixture.detectChanges();

    const listReq = httpMock.expectOne((r) => r.url === '/api/v1/contracts');
    listReq.flush({ items: [], total: 0, limit: 20, offset: 0 });
    fixture.detectChanges();

    fixture.componentInstance.startCreate();
    fixture.detectChanges();

    fixture.componentInstance.contractForm.patchValue({
      player_id: '5b0e2f9a-3c4d-4e5f-8a9b-0c1d2e3f4a5b',
      start_date: '2026-07-01',
      end_date: '2025-06-30', // invalid date range
      salary_amount: '120000.00',
      salary_currency: 'EUR',
      salary_period: 'annual',
      contract_status: 'active',
      renewal_option_type: 'none',
    });

    fixture.componentInstance.submitForm();
    fixture.detectChanges();

    const postReq = httpMock.expectOne((r) => r.url === '/api/v1/contracts' && r.method === 'POST');
    postReq.flush(
      {
        error: {
          code: 'validation_error',
          message: 'Validation failed',
          request_id: 'ct-val-1',
          details: [{ field: 'end_date', reason: 'must_be_after_start_date' }],
        },
      },
      { status: 400, statusText: 'Bad Request' },
    );
    fixture.detectChanges();

    const text = fixture.nativeElement.textContent as string;
    expect(text).toContain('End date must be strictly after start date.');
  });

  it('handles invalid status transition error (409 conflict)', () => {
    const fixture = TestBed.createComponent(ContractsPage);
    fixture.detectChanges();

    const listReq = httpMock.expectOne((r) => r.url === '/api/v1/contracts');
    listReq.flush({ items: [mockContract], total: 1, limit: 20, offset: 0 });
    fixture.detectChanges();

    fixture.componentInstance.editContract(mockContract);
    fixture.detectChanges();

    fixture.componentInstance.contractForm.patchValue({
      contract_status: 'draft', // invalid transition from active to draft
    });

    fixture.componentInstance.submitForm();
    fixture.detectChanges();

    const putReq = httpMock.expectOne(
      (r) => r.url === `/api/v1/contracts/${mockContract.id}` && r.method === 'PUT',
    );
    putReq.flush(
      {
        error: {
          code: 'invalid_transition',
          message: 'Cannot transition contract status from active to draft',
          request_id: 'ct-trans-1',
        },
      },
      { status: 409, statusText: 'Conflict' },
    );
    fixture.detectChanges();

    const text = fixture.nativeElement.textContent as string;
    expect(text).toContain('Cannot transition contract status from active to draft');
  });
});
