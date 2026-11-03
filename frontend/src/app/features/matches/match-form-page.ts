import {
  ChangeDetectionStrategy,
  Component,
  OnInit,
  inject,
  signal,
} from '@angular/core';
import { takeUntilDestroyed } from '@angular/core/rxjs-interop';
import {
  FormControl,
  FormGroup,
  ReactiveFormsModule,
  Validators,
} from '@angular/forms';
import { ActivatedRoute, Router, RouterLink } from '@angular/router';
import { finalize } from 'rxjs';
import { ApiError, isApiError } from '../../core/api/api-error';
import { ErrorState } from '../../shared/ui/error-state/error-state';
import { LoadingState } from '../../shared/ui/loading-state/loading-state';
import { MatchApi } from './match-api';
import { HomeAway, MatchInput, MatchStatus } from './match.models';

@Component({
  selector: 'app-match-form-page',
  imports: [ReactiveFormsModule, RouterLink, ErrorState, LoadingState],
  templateUrl: './match-form-page.html',
  styleUrl: './match-form-page.css',
  changeDetection: ChangeDetectionStrategy.OnPush,
})
export class MatchFormPage implements OnInit {
  private readonly route = inject(ActivatedRoute);
  private readonly router = inject(Router);
  private readonly matchApi = inject(MatchApi);

  readonly loading = signal(false);
  readonly saving = signal(false);
  readonly generalError = signal<ApiError | null>(null);
  readonly serverErrors = signal<Record<string, string>>({});
  readonly matchID = signal<string | null>(null);
  readonly today = new Date().toISOString().slice(0, 10);

  readonly form = new FormGroup({
    opponent: new FormControl('', {
      nonNullable: true,
      validators: [Validators.required, Validators.maxLength(120)],
    }),
    competition: new FormControl('', {
      nonNullable: true,
      validators: [Validators.required, Validators.maxLength(120)],
    }),
    match_date: new FormControl('', {
      nonNullable: true,
      validators: [Validators.required],
    }),
    venue: new FormControl('', { nonNullable: true }),
    home_away: new FormControl<HomeAway | ''>('', {
      nonNullable: true,
      validators: [Validators.required],
    }),
    match_status: new FormControl<MatchStatus>('scheduled', {
      nonNullable: true,
      validators: [Validators.required],
    }),
    goals_for: new FormControl<number | null>(null),
    goals_against: new FormControl<number | null>(null),
  });

  constructor() {
    this.form.controls.match_status.valueChanges
      .pipe(takeUntilDestroyed())
      .subscribe((status) => {
        if (status !== 'completed') {
          this.form.controls.goals_for.setValue(null, { emitEvent: false });
          this.form.controls.goals_against.setValue(null, { emitEvent: false });
        }
      });
  }

  get isEdit(): boolean {
    return this.matchID() !== null;
  }

  get showScore(): boolean {
    return this.form.controls.match_status.value === 'completed';
  }

  ngOnInit(): void {
    const id = this.route.snapshot.paramMap.get('id');
    if (!id) {
      return;
    }

    this.matchID.set(id);
    this.loading.set(true);

    this.matchApi
      .get(id)
      .pipe(finalize(() => this.loading.set(false)))
      .subscribe({
        next: (match) => {
          this.form.patchValue({
            opponent: match.opponent,
            competition: match.competition,
            match_date: match.match_date,
            venue: match.venue ?? '',
            home_away: match.home_away,
            match_status: match.match_status,
            goals_for: match.goals_for,
            goals_against: match.goals_against,
          });
        },
        error: (error: unknown) => {
          this.generalError.set(
            isApiError(error)
              ? error
              : new ApiError(0, 'internal_error', 'Could not load the match.'),
          );
        },
      });
  }

  submit(): void {
    this.form.markAllAsTouched();
    this.serverErrors.set({});
    this.generalError.set(null);

    if (this.form.invalid) {
      return;
    }

    const value = this.form.getRawValue();
    const completed = value.match_status === 'completed';
    const input: MatchInput = {
      opponent: value.opponent.trim(),
      competition: value.competition.trim(),
      match_date: value.match_date,
      venue: value.venue.trim() || null,
      home_away: value.home_away as HomeAway,
      match_status: value.match_status,
      goals_for: completed ? value.goals_for : null,
      goals_against: completed ? value.goals_against : null,
    };

    this.saving.set(true);
    const id = this.matchID();
    const request$ = id
      ? this.matchApi.update(id, input)
      : this.matchApi.create(input);

    request$.pipe(finalize(() => this.saving.set(false))).subscribe({
      next: (match) => {
        void this.router.navigate(['/matches', match.id]);
      },
      error: (error: unknown) => {
        if (isApiError(error) && error.code === 'validation_error') {
          const errors: Record<string, string> = {};
          for (const detail of error.details) {
            errors[detail.field] = detail.reason;
          }
          this.serverErrors.set(errors);
          return;
        }

        this.generalError.set(
          isApiError(error)
            ? error
            : new ApiError(0, 'internal_error', 'Could not save the match.'),
        );
      },
    });
  }

  errorMessage(reason: string | undefined): string {
    switch (reason) {
      case 'required':
        return 'This field is required.';
      case 'invalid_format':
        return 'Use the expected format.';
      case 'out_of_range':
        return 'This value is outside the allowed range.';
      case 'future_date':
        return 'A completed match cannot be in the future.';
      case 'invalid_value':
        return 'Choose an approved value.';
      case 'invalid_state':
        return 'Remove the score until the match is completed.';
      case 'invalid_transition':
        return 'That status change is not allowed.';
      default:
        return 'This field is invalid.';
    }
  }
}
