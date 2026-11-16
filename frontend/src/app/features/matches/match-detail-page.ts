import { ChangeDetectionStrategy, Component, OnInit, inject, signal } from '@angular/core';
import { ActivatedRoute, RouterLink } from '@angular/router';
import { finalize } from 'rxjs';
import { ApiError, isApiError } from '../../core/api/api-error';
import { PermissionsService } from '../../core/auth/permissions.service';
import { ErrorState } from '../../shared/ui/error-state/error-state';
import { LoadingState } from '../../shared/ui/loading-state/loading-state';
import { StatusBadge, StatusTone } from '../../shared/ui/status-badge/status-badge';
import { MatchApi } from './match-api';
import { Match, MatchStatus } from './match.models';
import { MISSING_VALUE } from '../../shared/ui/missing-value';

@Component({
  selector: 'app-match-detail-page',
  imports: [RouterLink, ErrorState, LoadingState, StatusBadge],
  templateUrl: './match-detail-page.html',
  changeDetection: ChangeDetectionStrategy.OnPush,
})
export class MatchDetailPage implements OnInit {
  readonly missingValue = MISSING_VALUE;
  private readonly route = inject(ActivatedRoute);
  private readonly matchApi = inject(MatchApi);
  readonly permissions = inject(PermissionsService);

  readonly loading = signal(false);
  readonly error = signal<ApiError | null>(null);
  readonly match = signal<Match | null>(null);

  private matchID = '';

  ngOnInit(): void {
    this.matchID = this.route.snapshot.paramMap.get('id') ?? '';
    this.load();
  }

  load(): void {
    this.loading.set(true);
    this.error.set(null);

    this.matchApi
      .get(this.matchID)
      .pipe(finalize(() => this.loading.set(false)))
      .subscribe({
        next: (match) => this.match.set(match),
        error: (error: unknown) => {
          this.match.set(null);
          this.error.set(
            isApiError(error)
              ? error
              : new ApiError(0, 'internal_error', 'Could not load the match.'),
          );
        },
      });
  }

  statusLabel(status: MatchStatus): string {
    return status.replaceAll('_', ' ');
  }

  statusTone(status: MatchStatus): StatusTone {
    switch (status) {
      case 'completed':
        return 'success';
      case 'live':
      case 'postponed':
        return 'warning';
      case 'cancelled':
        return 'danger';
      default:
        return 'neutral';
    }
  }

  score(match: Match): string {
    if (match.match_status !== 'completed') {
      return 'Not played';
    }
    return `${match.goals_for ?? 0}–${match.goals_against ?? 0}`;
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
}
