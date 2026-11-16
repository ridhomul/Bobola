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
import { MatchApi } from './match-api';
import { Match, MatchList, MatchStatus } from './match.models';
import { MISSING_VALUE } from '../../shared/ui/missing-value';

@Component({
  selector: 'app-matches-page',
  imports: [ReactiveFormsModule, RouterLink, EmptyState, ErrorState, LoadingState, StatusBadge],
  templateUrl: './matches-page.html',
  changeDetection: ChangeDetectionStrategy.OnPush,
})
export class MatchesPage implements OnInit {
  readonly missingValue = MISSING_VALUE;
  private readonly matchApi = inject(MatchApi);
  readonly permissions = inject(PermissionsService);

  readonly loading = signal(false);
  readonly error = signal<ApiError | null>(null);
  readonly result = signal<MatchList | null>(null);
  readonly offset = signal(0);
  readonly limit = 20;

  readonly filters = new FormGroup({
    q: new FormControl('', { nonNullable: true }),
    match_status: new FormControl('', { nonNullable: true }),
    home_away: new FormControl('', { nonNullable: true }),
    from: new FormControl('', { nonNullable: true }),
    to: new FormControl('', { nonNullable: true }),
  });

  ngOnInit(): void {
    this.load();
  }

  load(): void {
    const filters = this.filters.getRawValue();
    this.loading.set(true);
    this.error.set(null);

    this.matchApi
      .list({
        limit: this.limit,
        offset: this.offset(),
        q: filters.q.trim() || undefined,
        match_status: filters.match_status || undefined,
        home_away: filters.home_away || undefined,
        from: filters.from || undefined,
        to: filters.to || undefined,
        sort: '-match_date',
      })
      .pipe(finalize(() => this.loading.set(false)))
      .subscribe({
        next: (result) => this.result.set(result),
        error: (error: unknown) => {
          this.result.set(null);
          this.error.set(
            isApiError(error)
              ? error
              : new ApiError(0, 'internal_error', 'Could not load matches.'),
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
      match_status: '',
      home_away: '',
      from: '',
      to: '',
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

  scoreLabel(match: Match): string {
    if (match.match_status !== 'completed') {
      return MISSING_VALUE;
    }
    return `${match.goals_for ?? 0}–${match.goals_against ?? 0}`;
  }

  formatDate(value: string): string {
    return value;
  }
}
