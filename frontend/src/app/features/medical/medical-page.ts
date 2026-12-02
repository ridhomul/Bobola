import { ChangeDetectionStrategy, Component, OnInit, inject, signal } from '@angular/core';
import { FormControl, FormGroup, ReactiveFormsModule, Validators } from '@angular/forms';
import { finalize } from 'rxjs';
import { ApiError, isApiError } from '../../core/api/api-error';
import { PermissionsService } from '../../core/auth/permissions.service';
import { EmptyState } from '../../shared/ui/empty-state/empty-state';
import { ErrorState } from '../../shared/ui/error-state/error-state';
import { LoadingState } from '../../shared/ui/loading-state/loading-state';
import { StatusBadge, StatusTone } from '../../shared/ui/status-badge/status-badge';
import { MedicalApi } from './medical-api';
import {
  AvailabilityStatus,
  MedicalInput,
  MedicalList,
  MedicalRecord,
  MedicalUpdateInput,
  RecoveryStatus,
  RehabilitationStatus,
} from './medical.models';
import { MISSING_VALUE } from '../../shared/ui/missing-value';
import { PlayerNameService } from '../players/player-name.service';

type ViewMode = 'list' | 'form';

@Component({
  selector: 'app-medical-page',
  imports: [ReactiveFormsModule, EmptyState, ErrorState, LoadingState, StatusBadge],
  templateUrl: './medical-page.html',
  changeDetection: ChangeDetectionStrategy.OnPush,
})
export class MedicalPage implements OnInit {
  readonly missingValue = MISSING_VALUE;
  private readonly medicalApi = inject(MedicalApi);
  readonly permissions = inject(PermissionsService);
  private readonly playerNames = inject(PlayerNameService);

  canReadFull(): boolean {
    return this.permissions.canReadMedicalFull();
  }

  readonly viewMode = signal<ViewMode>('list');
  readonly loading = signal(false);
  readonly saving = signal(false);
  readonly error = signal<ApiError | null>(null);
  readonly formError = signal<ApiError | null>(null);
  readonly serverErrors = signal<Record<string, string>>({});

  // List state
  readonly listResult = signal<MedicalList | null>(null);
  readonly offset = signal(0);
  readonly limit = 20;

  // Selected detail
  readonly selectedRecord = signal<MedicalRecord | null>(null);
  readonly editingId = signal<string | null>(null);

  // Filters
  readonly filters = new FormGroup({
    player_id: new FormControl('', { nonNullable: true }),
    availability_status: new FormControl<AvailabilityStatus | ''>('', { nonNullable: true }),
    rehabilitation_status: new FormControl<RehabilitationStatus | ''>('', { nonNullable: true }),
    recovery_status: new FormControl<RecoveryStatus | ''>('', { nonNullable: true }),
    from: new FormControl('', { nonNullable: true }),
    to: new FormControl('', { nonNullable: true }),
    sort: new FormControl('-injury_date', { nonNullable: true }),
  });

  // Form
  readonly medicalForm = new FormGroup({
    player_id: new FormControl('', {
      nonNullable: true,
      validators: [Validators.required],
    }),
    injury_type: new FormControl('', {
      nonNullable: true,
      validators: [Validators.required, Validators.maxLength(100)],
    }),
    injury_date: new FormControl('', {
      nonNullable: true,
      validators: [Validators.required],
    }),
    diagnosis: new FormControl('', {
      nonNullable: true,
      validators: [Validators.required, Validators.maxLength(500)],
    }),
    rehabilitation_status: new FormControl<RehabilitationStatus>('not_started', {
      nonNullable: true,
      validators: [Validators.required],
    }),
    recovery_status: new FormControl<RecoveryStatus>('diagnosed', {
      nonNullable: true,
      validators: [Validators.required],
    }),
    availability_status: new FormControl<AvailabilityStatus>('unavailable', {
      nonNullable: true,
      validators: [Validators.required],
    }),
    medical_notes: new FormControl<string>('', {
      nonNullable: true,
      validators: [Validators.maxLength(2000)],
    }),
  });

  get isEdit(): boolean {
    return this.editingId() !== null;
  }

  ngOnInit(): void {
    this.playerNames.load();
    this.loadList();
  }

  setView(mode: ViewMode): void {
    this.viewMode.set(mode);
    this.error.set(null);
    this.formError.set(null);
    this.serverErrors.set({});
  }

  loadList(): void {
    const f = this.filters.getRawValue();
    this.loading.set(true);
    this.error.set(null);

    this.medicalApi
      .list({
        limit: this.limit,
        offset: this.offset(),
        player_id: f.player_id.trim() || undefined,
        availability_status: f.availability_status || undefined,
        rehabilitation_status: f.rehabilitation_status || undefined,
        recovery_status: f.recovery_status || undefined,
        from: f.from || undefined,
        to: f.to || undefined,
        sort: f.sort || undefined,
      })
      .pipe(finalize(() => this.loading.set(false)))
      .subscribe({
        next: (res) => this.listResult.set(res),
        error: (err: unknown) => {
          this.listResult.set(null);
          this.error.set(
            isApiError(err)
              ? err
              : new ApiError(0, 'internal_error', 'Could not load medical records.'),
          );
        },
      });
  }

  applyFilters(): void {
    this.offset.set(0);
    this.loadList();
  }

  resetFilters(): void {
    this.filters.reset({
      player_id: '',
      availability_status: '',
      rehabilitation_status: '',
      recovery_status: '',
      from: '',
      to: '',
      sort: '-injury_date',
    });
    this.offset.set(0);
    this.loadList();
  }

  previousPage(): void {
    this.offset.update((v) => Math.max(0, v - this.limit));
    this.loadList();
  }

  nextPage(): void {
    this.offset.update((v) => v + this.limit);
    this.loadList();
  }

  pageEnd(): number {
    const res = this.listResult();
    return res ? Math.min(this.offset() + res.items.length, res.total) : 0;
  }

  viewDetail(rec: MedicalRecord): void {
    this.selectedRecord.set(rec);
    this.medicalApi.get(rec.id).subscribe({
      next: (full) => this.selectedRecord.set(full),
      error: () => {
        // Keep the list data; the list request is already audited.
      },
    });
  }

  closeDetail(): void {
    this.selectedRecord.set(null);
  }

  startCreate(): void {
    this.editingId.set(null);
    this.medicalForm.reset({
      player_id: '',
      injury_type: '',
      injury_date: new Date().toISOString().slice(0, 10),
      diagnosis: '',
      rehabilitation_status: 'not_started',
      recovery_status: 'diagnosed',
      availability_status: 'unavailable',
      medical_notes: '',
    });
    this.setView('form');
  }

  editRecord(rec: MedicalRecord): void {
    this.editingId.set(rec.id);
    this.medicalForm.patchValue({
      player_id: rec.player_id,
      injury_type: rec.injury_type ?? '',
      injury_date: rec.injury_date ?? '',
      diagnosis: rec.diagnosis ?? '',
      rehabilitation_status: rec.rehabilitation_status ?? 'not_started',
      recovery_status: rec.recovery_status ?? 'diagnosed',
      availability_status: rec.availability_status,
      medical_notes: rec.medical_notes ?? '',
    });
    this.setView('form');
  }

  submitForm(): void {
    this.medicalForm.markAllAsTouched();
    this.serverErrors.set({});
    this.formError.set(null);

    if (this.medicalForm.invalid) {
      return;
    }

    const val = this.medicalForm.getRawValue();
    const id = this.editingId();
    this.saving.set(true);

    if (id) {
      const updatePayload: MedicalUpdateInput = {
        injury_type: val.injury_type.trim(),
        injury_date: val.injury_date,
        diagnosis: val.diagnosis.trim(),
        rehabilitation_status: val.rehabilitation_status,
        recovery_status: val.recovery_status,
        availability_status: val.availability_status,
        medical_notes: val.medical_notes.trim() || null,
      };

      this.medicalApi
        .update(id, updatePayload)
        .pipe(finalize(() => this.saving.set(false)))
        .subscribe({
          next: (updated) => {
            this.setView('list');
            this.selectedRecord.set(updated);
            this.loadList();
          },
          error: (err: unknown) => this.handleFormError(err),
        });
    } else {
      const createPayload: MedicalInput = {
        player_id: val.player_id.trim(),
        injury_type: val.injury_type.trim(),
        injury_date: val.injury_date,
        diagnosis: val.diagnosis.trim(),
        rehabilitation_status: val.rehabilitation_status,
        recovery_status: val.recovery_status,
        availability_status: val.availability_status,
        medical_notes: val.medical_notes.trim() || null,
      };

      this.medicalApi
        .create(createPayload)
        .pipe(finalize(() => this.saving.set(false)))
        .subscribe({
          next: (created) => {
            this.setView('list');
            this.selectedRecord.set(created);
            this.loadList();
          },
          error: (err: unknown) => this.handleFormError(err),
        });
    }
  }

  private handleFormError(err: unknown): void {
    if (isApiError(err) && err.code === 'validation_error') {
      const fieldMap: Record<string, string> = {};
      for (const d of err.details) {
        fieldMap[d.field] = d.reason;
      }
      this.serverErrors.set(fieldMap);
      return;
    }

    this.formError.set(
      isApiError(err) ? err : new ApiError(0, 'internal_error', 'Could not save medical record.'),
    );
  }

  availabilityTone(st: AvailabilityStatus): StatusTone {
    switch (st) {
      case 'available':
        return 'success';
      case 'doubtful':
        return 'warning';
      case 'unavailable':
        return 'danger';
      default:
        return 'neutral';
    }
  }

  rehabTone(st: RehabilitationStatus): StatusTone {
    switch (st) {
      case 'completed':
        return 'success';
      case 'in_progress':
        return 'warning';
      default:
        return 'neutral';
    }
  }

  recoveryTone(st: RecoveryStatus): StatusTone {
    switch (st) {
      case 'fully_recovered':
        return 'success';
      case 'recovering':
        return 'warning';
      case 'diagnosed':
      case 'under_treatment':
        return 'danger';
      default:
        return 'neutral';
    }
  }

  formatStatus(st: string): string {
    return st.replaceAll('_', ' ');
  }

  shortId(value: string): string {
    return `${value.slice(0, 8)}…${value.slice(-4)}`;
  }

  playerName(playerId: string): string {
    return this.playerNames.nameFor(playerId) ?? this.shortId(playerId);
  }

  errorMessage(field: string): string | null {
    const err = this.serverErrors()[field];
    if (err) {
      switch (err) {
        case 'not_found':
          return 'Referenced player not found.';
        case 'archived':
          return 'Cannot record medical history for an archived player.';
        case 'future_date':
          return 'Injury date cannot be in the future.';
        case 'out_of_range':
          return 'Length or value is out of allowed range.';
        default:
          return `Invalid value (${err}).`;
      }
    }

    const control = this.medicalForm.get(field);
    if (control && control.touched && control.errors) {
      if (control.errors['required']) return 'This field is required.';
      if (control.errors['maxlength']) return 'Exceeds maximum allowed length.';
    }
    return null;
  }
}
