import {
  ChangeDetectionStrategy,
  Component,
  OnInit,
  inject,
  signal,
} from '@angular/core';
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
import { PlayerApi } from './player-api';
import {
  ClubStatus,
  DominantFoot,
  PlayerInput,
  PlayerPosition,
} from './player.models';

@Component({
  selector: 'app-player-form-page',
  imports: [
    ReactiveFormsModule,
    RouterLink,
    ErrorState,
    LoadingState,
  ],
  templateUrl: './player-form-page.html',
  styleUrl: './player-form-page.css',
  changeDetection: ChangeDetectionStrategy.OnPush,
})
export class PlayerFormPage implements OnInit {
  private readonly route = inject(ActivatedRoute);
  private readonly router = inject(Router);
  private readonly playerApi = inject(PlayerApi);

  readonly loading = signal(false);
  readonly saving = signal(false);
  readonly generalError = signal<ApiError | null>(null);
  readonly serverErrors = signal<Record<string, string>>({});
  readonly playerID = signal<string | null>(null);
  readonly today = new Date().toISOString().slice(0, 10);

  readonly form = new FormGroup({
    full_name: new FormControl('', {
      nonNullable: true,
      validators: [Validators.required, Validators.maxLength(200)],
    }),
    date_of_birth: new FormControl('', {
      nonNullable: true,
      validators: [Validators.required],
    }),
    nationality: new FormControl('', {
      nonNullable: true,
      validators: [
        Validators.required,
        Validators.pattern(/^[A-Za-z]{2}$/),
      ],
    }),
    position: new FormControl<PlayerPosition | ''>('', {
      nonNullable: true,
      validators: [Validators.required],
    }),
    dominant_foot: new FormControl<DominantFoot | ''>('', {
      nonNullable: true,
      validators: [Validators.required],
    }),
    height_cm: new FormControl<number | null>(null),
    weight_kg: new FormControl<number | null>(null),
    jersey_number: new FormControl<number | null>(null),
    current_club_status: new FormControl<ClubStatus>('active', {
      nonNullable: true,
    }),
  });

  get isEdit(): boolean {
    return this.playerID() !== null;
  }

  ngOnInit(): void {
    const id = this.route.snapshot.paramMap.get('id');
    if (!id) {
      return;
    }

    this.playerID.set(id);
    this.loading.set(true);

    this.playerApi
      .get(id)
      .pipe(finalize(() => this.loading.set(false)))
      .subscribe({
        next: (player) => {
          this.form.patchValue({
            full_name: player.full_name,
            date_of_birth: player.date_of_birth,
            nationality: player.nationality,
            position: player.position,
            dominant_foot: player.dominant_foot,
            height_cm: player.height_cm,
            weight_kg: player.weight_kg,
            jersey_number: player.jersey_number,
            current_club_status: player.current_club_status,
          });
        },
        error: (error: unknown) => {
          this.generalError.set(
            isApiError(error)
              ? error
              : new ApiError(0, 'internal_error', 'Could not load the player.'),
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
    const input: PlayerInput = {
      full_name: value.full_name.trim(),
      date_of_birth: value.date_of_birth,
      nationality: value.nationality.trim().toUpperCase(),
      position: value.position as PlayerPosition,
      dominant_foot: value.dominant_foot as DominantFoot,
      height_cm: value.height_cm,
      weight_kg: value.weight_kg,
      jersey_number: value.jersey_number,
      current_club_status: value.current_club_status,
    };

    this.saving.set(true);
    const id = this.playerID();
    const request$ = id
      ? this.playerApi.update(id, input)
      : this.playerApi.create(input);

    request$.pipe(finalize(() => this.saving.set(false))).subscribe({
      next: (player) => {
        void this.router.navigate(['/players', player.id]);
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
            : new ApiError(0, 'internal_error', 'Could not save the player.'),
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
        return 'The date cannot be in the future.';
      case 'invalid_value':
        return 'Choose an approved value.';
      case 'duplicate':
        return 'This value is already in use.';
      default:
        return 'This field is invalid.';
    }
  }
}
