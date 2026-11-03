import {
  ChangeDetectionStrategy,
  Component,
  OnInit,
  inject,
  signal,
} from '@angular/core';
import { ActivatedRoute, RouterLink } from '@angular/router';
import { finalize } from 'rxjs';
import { ApiError, isApiError } from '../../core/api/api-error';
import { ErrorState } from '../../shared/ui/error-state/error-state';
import { LoadingState } from '../../shared/ui/loading-state/loading-state';
import { StatusBadge, StatusTone } from '../../shared/ui/status-badge/status-badge';
import { PlayerApi } from './player-api';
import { ClubStatus, Player } from './player.models';

@Component({
  selector: 'app-player-detail-page',
  imports: [RouterLink, ErrorState, LoadingState, StatusBadge],
  templateUrl: './player-detail-page.html',
  styleUrl: './player-detail-page.css',
  changeDetection: ChangeDetectionStrategy.OnPush,
})
export class PlayerDetailPage implements OnInit {
  private readonly route = inject(ActivatedRoute);
  private readonly playerApi = inject(PlayerApi);

  readonly loading = signal(false);
  readonly error = signal<ApiError | null>(null);
  readonly player = signal<Player | null>(null);
  readonly confirmingArchive = signal(false);
  readonly archiving = signal(false);
  readonly archiveError = signal<ApiError | null>(null);

  private playerID = '';

  ngOnInit(): void {
    this.playerID = this.route.snapshot.paramMap.get('id') ?? '';
    this.load();
  }

  load(): void {
    this.loading.set(true);
    this.error.set(null);

    this.playerApi
      .get(this.playerID)
      .pipe(finalize(() => this.loading.set(false)))
      .subscribe({
        next: (player) => this.player.set(player),
        error: (error: unknown) => {
          this.player.set(null);
          this.error.set(
            isApiError(error)
              ? error
              : new ApiError(0, 'internal_error', 'Could not load the player.'),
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

  formatDate(value: string): string {
    return new Date(`${value}T00:00:00Z`).toLocaleDateString();
  }

  formatDateTime(value: string): string {
    return new Date(value).toLocaleString();
  }
}
