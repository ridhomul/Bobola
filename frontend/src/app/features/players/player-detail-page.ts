import {
  ChangeDetectionStrategy,
  Component,
  OnDestroy,
  OnInit,
  inject,
  signal,
} from '@angular/core';
import { ActivatedRoute, RouterLink } from '@angular/router';
import { finalize } from 'rxjs';
import { ApiError, isApiError } from '../../core/api/api-error';
import { PermissionsService } from '../../core/auth/permissions.service';
import { ErrorState } from '../../shared/ui/error-state/error-state';
import { LoadingState } from '../../shared/ui/loading-state/loading-state';
import { StatusBadge, StatusTone } from '../../shared/ui/status-badge/status-badge';
import { PlayerApi } from './player-api';
import { ClubStatus, Player } from './player.models';
import { MISSING_VALUE } from '../../shared/ui/missing-value';

@Component({
  selector: 'app-player-detail-page',
  imports: [RouterLink, ErrorState, LoadingState, StatusBadge],
  templateUrl: './player-detail-page.html',
  styleUrl: './player-detail-page.css',
  changeDetection: ChangeDetectionStrategy.OnPush,
})
export class PlayerDetailPage implements OnInit, OnDestroy {
  readonly missingValue = MISSING_VALUE;
  private readonly route = inject(ActivatedRoute);
  private readonly playerApi = inject(PlayerApi);
  readonly permissions = inject(PermissionsService);

  readonly loading = signal(false);
  readonly error = signal<ApiError | null>(null);
  readonly player = signal<Player | null>(null);
  readonly confirmingArchive = signal(false);
  readonly archiving = signal(false);
  readonly archiveError = signal<ApiError | null>(null);
  readonly uploading = signal(false);
  readonly photoError = signal<string | null>(null);
  readonly photoUrl = signal<string | null>(null);

  private playerID = '';
  private photoObjectUrl: string | null = null;

  ngOnInit(): void {
    this.playerID = this.route.snapshot.paramMap.get('id') ?? '';
    this.load();
  }

  ngOnDestroy(): void {
    this.releasePhoto();
  }

  load(): void {
    this.loading.set(true);
    this.error.set(null);

    this.playerApi
      .get(this.playerID)
      .pipe(finalize(() => this.loading.set(false)))
      .subscribe({
        next: (player) => {
          this.player.set(player);
          this.loadPhoto(player);
        },
        error: (error: unknown) => {
          this.player.set(null);
          this.releasePhoto();
          this.error.set(
            isApiError(error)
              ? error
              : new ApiError(0, 'internal_error', 'Could not load the player.'),
          );
        },
      });
  }

  onPhotoSelected(event: Event): void {
    const input = event.target as HTMLInputElement;
    const file = input.files?.[0] ?? null;
    input.value = '';

    if (!file) {
      return;
    }
    if (file.type !== 'image/jpeg' && file.type !== 'image/png') {
      this.photoError.set('Choose a JPEG or PNG image.');
      return;
    }
    if (file.size > 5 * 1024 * 1024) {
      this.photoError.set('The image must be 5 MiB or smaller.');
      return;
    }

    this.uploading.set(true);
    this.photoError.set(null);

    this.playerApi
      .uploadPhoto(this.playerID, file)
      .pipe(finalize(() => this.uploading.set(false)))
      .subscribe({
        next: (player) => {
          this.player.set(player);
          this.loadPhoto(player);
        },
        error: (error: unknown) => {
          this.photoError.set(
            isApiError(error) ? error.message : 'Could not upload the profile photo.',
          );
        },
      });
  }

  removePhoto(): void {
    this.uploading.set(true);
    this.photoError.set(null);

    this.playerApi
      .deletePhoto(this.playerID)
      .pipe(finalize(() => this.uploading.set(false)))
      .subscribe({
        next: () => {
          this.releasePhoto();
          this.load();
        },
        error: (error: unknown) => {
          this.photoError.set(
            isApiError(error) ? error.message : 'Could not remove the profile photo.',
          );
        },
      });
  }

  archive(): void {
    this.archiving.set(true);
    this.archiveError.set(null);

    this.playerApi
      .archive(this.playerID)
      .pipe(finalize(() => this.archiving.set(false)))
      .subscribe({
        next: () => {
          this.confirmingArchive.set(false);
          this.load();
        },
        error: (error: unknown) => {
          this.archiveError.set(
            isApiError(error)
              ? error
              : new ApiError(0, 'internal_error', 'Could not archive the player.'),
          );
        },
      });
  }

  statusLabel(status: ClubStatus): string {
    return status.replaceAll('_', ' ');
  }

  statusTone(status: ClubStatus): StatusTone {
    switch (status) {
      case 'active':
        return 'success';
      case 'loaned_out':
        return 'warning';
      case 'suspended':
        return 'danger';
      default:
        return 'neutral';
    }
  }

  initials(name: string): string {
    return name
      .split(/\s+/)
      .filter(Boolean)
      .slice(0, 2)
      .map((part) => part[0]?.toUpperCase())
      .join('');
  }

  formatDate(value: string): string {
    return new Intl.DateTimeFormat('en-GB', {
      day: 'numeric',
      month: 'long',
      year: 'numeric',
      timeZone: 'UTC',
    }).format(new Date(`${value}T00:00:00Z`));
  }

  formatDateTime(value: string): string {
    return new Intl.DateTimeFormat('en-GB', {
      dateStyle: 'medium',
      timeStyle: 'short',
    }).format(new Date(value));
  }

  private loadPhoto(player: Player): void {
    this.releasePhoto();
    if (!player.profile_photo_url) {
      return;
    }

    this.playerApi.getPhoto(player.id).subscribe({
      next: (blob) => {
        this.photoObjectUrl = URL.createObjectURL(blob);
        this.photoUrl.set(this.photoObjectUrl);
      },
      error: () => {
        this.photoUrl.set(null);
      },
    });
  }

  private releasePhoto(): void {
    if (this.photoObjectUrl) {
      URL.revokeObjectURL(this.photoObjectUrl);
      this.photoObjectUrl = null;
    }
    this.photoUrl.set(null);
  }
}
