import { ChangeDetectionStrategy, Component, OnInit, inject, signal } from '@angular/core';
import { FormControl, FormGroup, ReactiveFormsModule } from '@angular/forms';
import { RouterLink } from '@angular/router';
import { finalize } from 'rxjs';
import { ApiError, isApiError } from '../../core/api/api-error';
import { PermissionsService } from '../../core/auth/permissions.service';
import { EmptyState } from '../../shared/ui/empty-state/empty-state';
import { ErrorState } from '../../shared/ui/error-state/error-state';
import { LoadingState } from '../../shared/ui/loading-state/loading-state';
import { StatusBadge, StatusTone } from '../../shared/ui/status-badge/status-badge';
import { PlayerApi } from './player-api';
import { ClubStatus, PlayerList } from './player.models';
import { MISSING_VALUE } from '../../shared/ui/missing-value';

@Component({
  selector: 'app-players-page',
  imports: [ReactiveFormsModule, RouterLink, EmptyState, ErrorState, LoadingState, StatusBadge],
  templateUrl: './players-page.html',
  changeDetection: ChangeDetectionStrategy.OnPush,
})
export class PlayersPage implements OnInit {
  readonly missingValue = MISSING_VALUE;
  private readonly playerApi = inject(PlayerApi);
  readonly permissions = inject(PermissionsService);

  readonly loading = signal(false);
  readonly error = signal<ApiError | null>(null);
  readonly result = signal<PlayerList | null>(null);
  readonly offset = signal(0);
  readonly limit = 20;

  readonly filters = new FormGroup({
    q: new FormControl('', { nonNullable: true }),
    position: new FormControl('', { nonNullable: true }),
    current_club_status: new FormControl('', { nonNullable: true }),
    archived: new FormControl('false', { nonNullable: true }),
  });

  ngOnInit(): void {
    this.load();
  }

  load(): void {
    const filters = this.filters.getRawValue();
    this.loading.set(true);
    this.error.set(null);

    this.playerApi
      .list({
        limit: this.limit,
        offset: this.offset(),
        q: filters.q.trim() || undefined,
        position: filters.position || undefined,
        current_club_status: filters.current_club_status || undefined,
        archived: filters.archived,
        sort: 'full_name',
      })
      .pipe(finalize(() => this.loading.set(false)))
      .subscribe({
        next: (result) => this.result.set(result),
        error: (error: unknown) => {
          this.result.set(null);
          this.error.set(
            isApiError(error)
              ? error
              : new ApiError(0, 'internal_error', 'Could not load players.'),
          );
        },
      });
  }

  applyFilters(): void {
    this.offset.set(0);
    this.load();
  }

  resetFilters(): void {
    this.filters.reset({
      q: '',
      position: '',
      current_club_status: '',
      archived: 'false',
    });
    this.offset.set(0);
    this.load();
  }

  previousPage(): void {
    this.offset.update((value) => Math.max(0, value - this.limit));
    this.load();
  }

  nextPage(): void {
    this.offset.update((value) => value + this.limit);
    this.load();
  }

  pageEnd(): number {
    const result = this.result();
    return result ? Math.min(this.offset() + result.items.length, result.total) : 0;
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
}
