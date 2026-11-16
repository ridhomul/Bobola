import { ChangeDetectionStrategy, Component, OnInit, inject, signal } from '@angular/core';
import { FormControl, FormGroup, ReactiveFormsModule, Validators } from '@angular/forms';
import { finalize } from 'rxjs';
import { ApiError, isApiError } from '../../core/api/api-error';
import { PermissionsService } from '../../core/auth/permissions.service';
import { EmptyState } from '../../shared/ui/empty-state/empty-state';
import { ErrorState } from '../../shared/ui/error-state/error-state';
import { LoadingState } from '../../shared/ui/loading-state/loading-state';
import { PerformanceApi } from './performance-api';
import {
  Performance,
  PerformanceInput,
  PerformanceList,
  PerformanceSummary,
} from './performance.models';
import { MISSING_VALUE } from '../../shared/ui/missing-value';
import { PlayerNameService } from '../players/player-name.service';

type ViewMode = 'records' | 'summary' | 'form';

@Component({
  selector: 'app-performances-page',
  imports: [ReactiveFormsModule, EmptyState, ErrorState, LoadingState],
  templateUrl: './performances-page.html',
  changeDetection: ChangeDetectionStrategy.OnPush,
})
export class PerformancesPage implements OnInit {
  readonly missingValue = MISSING_VALUE;
  private readonly performanceApi = inject(PerformanceApi);
  readonly permissions = inject(PermissionsService);
  private readonly playerNames = inject(PlayerNameService);

  readonly viewMode = signal<ViewMode>('records');
  readonly loading = signal(false);
  readonly saving = signal(false);
  readonly error = signal<ApiError | null>(null);
  readonly formError = signal<ApiError | null>(null);
  readonly serverErrors = signal<Record<string, string>>({});

  // List state
  readonly listResult = signal<PerformanceList | null>(null);
  readonly offset = signal(0);
  readonly limit = 20;

  // Selected detail
  readonly selectedPerformance = signal<Performance | null>(null);

  // Summary state
  readonly summaryLoading = signal(false);
  readonly summaryError = signal<ApiError | null>(null);
  readonly summaryResult = signal<PerformanceSummary | null>(null);

  // Filter form
  readonly filters = new FormGroup({
    player_id: new FormControl('', { nonNullable: true }),
    match_id: new FormControl('', { nonNullable: true }),
    from: new FormControl('', { nonNullable: true }),
    to: new FormControl('', { nonNullable: true }),
    sort: new FormControl('-match_date', { nonNullable: true }),
  });

  // Summary filter form
  readonly summaryFilters = new FormGroup({
    player_id: new FormControl('', {
      nonNullable: true,
      validators: [Validators.required],
    }),
    from: new FormControl('', { nonNullable: true }),
    to: new FormControl('', { nonNullable: true }),
  });

  // Create form
  readonly createForm = new FormGroup({
    player_id: new FormControl('', {
      nonNullable: true,
      validators: [Validators.required],
    }),
    match_id: new FormControl('', {
      nonNullable: true,
      validators: [Validators.required],
    }),
    minutes_played: new FormControl<number>(90, {
      nonNullable: true,
      validators: [Validators.required, Validators.min(0), Validators.max(130)],
    }),
    goals: new FormControl<number>(0, {
      nonNullable: true,
      validators: [Validators.required, Validators.min(0)],
    }),
    assists: new FormControl<number>(0, {
      nonNullable: true,
      validators: [Validators.required, Validators.min(0)],
    }),
    passes_completed: new FormControl<number>(0, {
      nonNullable: true,
      validators: [Validators.required, Validators.min(0)],
    }),
    passes_attempted: new FormControl<number>(0, {
      nonNullable: true,
      validators: [Validators.required, Validators.min(0)],
    }),
    key_passes: new FormControl<number>(0, {
      nonNullable: true,
      validators: [Validators.required, Validators.min(0)],
    }),
    tackles: new FormControl<number>(0, {
      nonNullable: true,
      validators: [Validators.required, Validators.min(0)],
    }),
    interceptions: new FormControl<number>(0, {
      nonNullable: true,
      validators: [Validators.required, Validators.min(0)],
    }),
    clearances: new FormControl<number>(0, {
      nonNullable: true,
      validators: [Validators.required, Validators.min(0)],
    }),
    shots: new FormControl<number>(0, {
      nonNullable: true,
      validators: [Validators.required, Validators.min(0)],
    }),
    shots_on_target: new FormControl<number>(0, {
      nonNullable: true,
      validators: [Validators.required, Validators.min(0)],
    }),
    yellow_cards: new FormControl<number>(0, {
      nonNullable: true,
      validators: [Validators.required, Validators.min(0), Validators.max(2)],
    }),
    red_cards: new FormControl<number>(0, {
      nonNullable: true,
      validators: [Validators.required, Validators.min(0), Validators.max(1)],
    }),
  });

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

    this.performanceApi
      .list({
        limit: this.limit,
        offset: this.offset(),
        player_id: f.player_id.trim() || undefined,
        match_id: f.match_id.trim() || undefined,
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
              : new ApiError(0, 'internal_error', 'Could not load performance records.'),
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
      match_id: '',
      from: '',
      to: '',
      sort: '-match_date',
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

  viewDetail(p: Performance): void {
    this.selectedPerformance.set(p);
  }

  closeDetail(): void {
    this.selectedPerformance.set(null);
  }

  loadSummary(): void {
    const f = this.summaryFilters.getRawValue();
    if (!f.player_id.trim()) {
      return;
    }

    this.summaryLoading.set(true);
    this.summaryError.set(null);

    this.performanceApi
      .summary({
        player_id: f.player_id.trim(),
        from: f.from || undefined,
        to: f.to || undefined,
      })
      .pipe(finalize(() => this.summaryLoading.set(false)))
      .subscribe({
        next: (res) => this.summaryResult.set(res),
        error: (err: unknown) => {
          this.summaryResult.set(null);
          this.summaryError.set(
            isApiError(err)
              ? err
              : new ApiError(0, 'internal_error', 'Could not load player summary.'),
          );
        },
      });
  }

  submitCreate(): void {
    this.createForm.markAllAsTouched();
    this.serverErrors.set({});
    this.formError.set(null);

    if (this.createForm.invalid) {
      return;
    }

    const val = this.createForm.getRawValue();
    const input: PerformanceInput = {
      player_id: val.player_id.trim(),
      match_id: val.match_id.trim(),
      minutes_played: val.minutes_played,
      goals: val.goals,
      assists: val.assists,
      passes_completed: val.passes_completed,
      passes_attempted: val.passes_attempted,
      key_passes: val.key_passes,
      tackles: val.tackles,
      interceptions: val.interceptions,
      clearances: val.clearances,
      shots: val.shots,
      shots_on_target: val.shots_on_target,
      yellow_cards: val.yellow_cards,
      red_cards: val.red_cards,
    };

    this.saving.set(true);
    this.performanceApi
      .create(input)
      .pipe(finalize(() => this.saving.set(false)))
      .subscribe({
        next: (created) => {
          this.setView('records');
          this.loadList();
          this.selectedPerformance.set(created);
        },
        error: (err: unknown) => {
          if (isApiError(err) && err.code === 'validation_error') {
            const fieldMap: Record<string, string> = {};
            for (const d of err.details) {
              fieldMap[d.field] = d.reason;
            }
            this.serverErrors.set(fieldMap);
            return;
          }

          this.formError.set(
            isApiError(err)
              ? err
              : new ApiError(0, 'internal_error', 'Could not record performance.'),
          );
        },
      });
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
          return 'Referenced entity not found.';
        case 'archived':
          return 'Cannot record performance for an archived entity.';
        case 'exceeds_attempted':
          return 'Completed passes cannot exceed attempted passes.';
        case 'exceeds_shots':
          return 'Shots on target cannot exceed total shots.';
        case 'required_on_second_yellow':
          return 'A player receiving 2 yellow cards must have 1 red card.';
        case 'out_of_range':
          return 'Value is out of allowed range.';
        default:
          return `Invalid value (${err}).`;
      }
    }

    const control = this.createForm.get(field);
    if (control && control.touched && control.errors) {
      if (control.errors['required']) return 'This field is required.';
      if (control.errors['min']) return 'Value cannot be negative.';
      if (control.errors['max']) return 'Value exceeds allowed limit.';
    }
    return null;
  }
}
