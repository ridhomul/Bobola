import { provideHttpClient } from '@angular/common/http';
import { HttpTestingController, provideHttpClientTesting } from '@angular/common/http/testing';
import { signal } from '@angular/core';
import { TestBed } from '@angular/core/testing';
import { provideRouter } from '@angular/router';
import { ClerkService } from '../../core/auth/clerk.service';
import { MedicalPage } from './medical-page';
import { MedicalRecord } from './medical.models';
import { PlayerNameService } from '../players/player-name.service';
import { FakePlayerNameService } from '../players/player-name.service.stub';

const mockRecord: MedicalRecord = {
  id: '4b0e2f9a-3c4d-4e5f-8a9b-0c1d2e3f4a5b',
  player_id: '5b0e2f9a-3c4d-4e5f-8a9b-0c1d2e3f4a5b',
  injury_type: 'Hamstring Strain',
  injury_date: '2026-11-01',
  diagnosis: 'Grade 1 strain to the right biceps femoris',
  rehabilitation_status: 'in_progress',
  recovery_status: 'recovering',
  availability_status: 'doubtful',
  medical_notes: 'Initial scan confirms minor fiber damage. Daily therapy initiated.',
  created_at: '2026-11-02T10:00:00Z',
  updated_at: '2026-11-02T10:00:00Z',
};

describe('MedicalPage', () => {
  let httpMock: HttpTestingController;

  beforeEach(() => {
    TestBed.configureTestingModule({
      imports: [MedicalPage],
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
    const fixture = TestBed.createComponent(MedicalPage);
    fixture.detectChanges();

    expect(fixture.nativeElement.querySelector('app-loading-state')).toBeTruthy();

    const request = httpMock.expectOne((r) => r.url === '/api/v1/medical');
    request.flush({ items: [], total: 0, limit: 20, offset: 0 });
    fixture.detectChanges();

    expect(fixture.nativeElement.querySelector('app-empty-state')).toBeTruthy();
  });

  it('renders a medical record in the table', () => {
    const fixture = TestBed.createComponent(MedicalPage);
    fixture.detectChanges();

    const request = httpMock.expectOne((r) => r.url === '/api/v1/medical');
    request.flush({ items: [mockRecord], total: 1, limit: 20, offset: 0 });
    fixture.detectChanges();

    const text = fixture.nativeElement.textContent as string;
    expect(text).toContain('Hamstring Strain');
    expect(text).toContain('2026-11-01');
    expect(text).toContain('doubtful');
    expect(text).toContain('Showing 1–1 of 1');
  });

  it('renders error state on API failure', () => {
    const fixture = TestBed.createComponent(MedicalPage);
    fixture.detectChanges();

    const request = httpMock.expectOne((r) => r.url === '/api/v1/medical');
    request.flush(
      {
        error: {
          code: 'internal_error',
          message: 'Internal server error',
          request_id: 'med-err-1',
        },
      },
      { status: 500, statusText: 'Internal Server Error' },
    );
    fixture.detectChanges();

    const text = fixture.nativeElement.textContent as string;
    expect(text).toContain('Something went wrong');
    expect(text).toContain('med-err-1');
  });

  it('views medical detail record and displays confidential clinical notes', () => {
    const fixture = TestBed.createComponent(MedicalPage);
    fixture.detectChanges();

    const request = httpMock.expectOne((r) => r.url === '/api/v1/medical');
    request.flush({ items: [mockRecord], total: 1, limit: 20, offset: 0 });
    fixture.detectChanges();

    // Trigger detail view
    fixture.componentInstance.viewDetail(mockRecord);
    const detailRequest = httpMock.expectOne((r) => r.url === '/api/v1/medical/' + mockRecord.id);
    detailRequest.flush(mockRecord);
    fixture.detectChanges();

    const text = fixture.nativeElement.textContent as string;
    expect(text).toContain('Medical Record Details');
    expect(text).toContain('Grade 1 strain to the right biceps femoris');
    expect(text).toContain('Daily therapy initiated');
  });

  it('handles server validation error when recording an injury', () => {
    const fixture = TestBed.createComponent(MedicalPage);
    fixture.detectChanges();

    const listReq = httpMock.expectOne((r) => r.url === '/api/v1/medical');
    listReq.flush({ items: [], total: 0, limit: 20, offset: 0 });
    fixture.detectChanges();

    fixture.componentInstance.startCreate();
    fixture.detectChanges();

    fixture.componentInstance.medicalForm.patchValue({
      player_id: '5b0e2f9a-3c4d-4e5f-8a9b-0c1d2e3f4a5b',
      injury_type: 'Ankle Sprain',
      injury_date: '2026-11-05',
      diagnosis: 'Severe lateral ligament tear',
      availability_status: 'unavailable',
      rehabilitation_status: 'in_progress',
      recovery_status: 'diagnosed',
      medical_notes: 'Immobilized with walking boot.',
    });

    fixture.componentInstance.submitForm();
    fixture.detectChanges();

    const postReq = httpMock.expectOne((r) => r.url === '/api/v1/medical' && r.method === 'POST');
    postReq.flush(
      {
        error: {
          code: 'validation_error',
          message: 'Validation failed',
          request_id: 'med-val-1',
          details: [{ field: 'player_id', reason: 'not_found' }],
        },
      },
      { status: 400, statusText: 'Bad Request' },
    );
    fixture.detectChanges();

    const text = fixture.nativeElement.textContent as string;
    expect(text).toContain('Referenced player not found.');
  });
});
