import { ChangeDetectionStrategy, Component, OnInit, computed, inject, signal } from '@angular/core';
import { RouterLink } from '@angular/router';
import { Observable, catchError, finalize, forkJoin, map, of } from 'rxjs';
import { ApiError, isApiError } from '../../core/api/api-error';
import { ClerkService } from '../../core/auth/clerk.service';
import { PermissionsService } from '../../core/auth/permissions.service';
import { Match } from '../../features/matches/match.models';
import { MatchApi } from '../../features/matches/match-api';
import { Player } from '../../features/players/player.models';
import { PlayerApi } from '../../features/players/player-api';
import { MISSING_VALUE } from '../../shared/ui/missing-value';

interface PositionCount {
  readonly label: string;
  readonly count: number;
}

interface SquadSummary {
  readonly total: number;
  readonly positions: readonly PositionCount[];
}

interface FormResult {
  readonly letter: 'W' | 'D' | 'L';
  readonly label: string;
  readonly score: string;
  readonly opponent: string;
}

const POSITION_LABELS: Readonly<Record<string, string>> = {
  goalkeeper: 'Goalkeepers',
  defender: 'Defenders',
  midfielder: 'Midfielders',
  forward: 'Forwards',
};

@Component({
  selector: 'app-home',
  imports: [RouterLink],
  templateUrl: './home.html',
  styleUrl: './home.css',
  changeDetection: ChangeDetectionStrategy.OnPush,
})
export class Home implements OnInit {
  readonly missingValue = MISSING_VALUE;
  private readonly matchApi = inject(MatchApi);
  private readonly playerApi = inject(PlayerApi);
  readonly clerk = inject(ClerkService);
  readonly permissions = inject(PermissionsService);

  readonly loading = signal(true);
  readonly upcoming = signal<readonly Match[]>([]);
  readonly completed = signal<readonly Match[]>([]);
  readonly squad = signal<SquadSummary | null>(null);
  readonly profile = signal<Player | null>(null);
  readonly upcomingError = signal<ApiError | null>(null);
  readonly recentError = signal<ApiError | null>(null);
  readonly squadError = signal<ApiError | null>(null);
  readonly profileError = signal<ApiError | null>(null);

  readonly nextMatch = computed(() => this.upcoming()[0] ?? null);
  readonly form = computed<readonly FormResult[]>(() => this.completed().slice(0, 5).map(toFormResult));
  readonly recentResults = computed(() => this.completed().slice(0, 3));

  readonly summaryLine = computed(() => {
    const date = this.longDate();
    if (this.loading()) {
      return date;
    }
    const next = this.nextMatch();
    if (!next) {
      return `${date} · No fixture scheduled`;
    }
    return `${date} · Next fixture ${this.relativeDays(next.match_date).toLowerCase()}`;
  });

  /** Won, drawn, and lost across every completed match on record. */
  readonly record = computed(() => {
    let won = 0;
    let drawn = 0;
    let lost = 0;
    let goalsFor = 0;
    let goalsAgainst = 0;

    for (const match of this.completed()) {
      const scored = match.goals_for ?? 0;
      const conceded = match.goals_against ?? 0;
      goalsFor += scored;
      goalsAgainst += conceded;
      if (scored > conceded) {
        won++;
      } else if (scored === conceded) {
        drawn++;
      } else {
        lost++;
      }
    }

    return {
      won,
      drawn,
      lost,
      played: this.completed().length,
      goalsFor,
      goalsAgainst,
    };
  });

  readonly profilePath = computed(() => {
    const id = this.clerk.playerId();
    return id ? `/players/${id}` : '/';
  });

  ngOnInit(): void {
    this.load();
  }

  load(): void {
    const today = isoDate(new Date());
    const canReadSquad = this.permissions.can('player:read');
    const canReadOwn = this.permissions.can('player:own');
    const playerId = this.clerk.playerId();

    this.loading.set(true);
    this.upcomingError.set(null);
    this.recentError.set(null);
    this.squadError.set(null);
    this.profileError.set(null);

    const upcoming$: Observable<readonly Match[]> = this.matchApi
      .list({ limit: 3, sort: 'match_date', from: today })
      .pipe(
        map((result) => result.items),
        catchError((error: unknown) => {
          this.upcomingError.set(asApiError(error, 'Could not load fixtures.'));
          return of([]);
        }),
      );

    const completed$: Observable<readonly Match[]> = this.matchApi
      .list({
        limit: 200,
        sort: '-match_date',
        to: today,
        match_status: 'completed',
      })
      .pipe(
        map((result) => result.items),
        catchError((error: unknown) => {
          this.recentError.set(asApiError(error, 'Could not load results.'));
          return of([]);
        }),
      );

    const squad$: Observable<SquadSummary | null> = canReadSquad
      ? this.playerApi.list({ limit: 200, archived: 'false', sort: 'full_name' }).pipe(
          map(toSquadSummary),
          catchError((error: unknown) => {
            this.squadError.set(asApiError(error, 'Could not load the squad.'));
            return of(null);
          }),
        )
      : of(null);

    const profile$: Observable<Player | null> =
      !canReadSquad && canReadOwn && playerId
        ? this.playerApi.get(playerId).pipe(
            catchError((error: unknown) => {
              this.profileError.set(asApiError(error, 'Could not load your player profile.'));
              return of(null);
            }),
          )
        : of(null);

    forkJoin({ upcoming$, completed$, squad$, profile$ })
      .pipe(finalize(() => this.loading.set(false)))
      .subscribe((data) => {
        this.upcoming.set(data.upcoming$);
        this.completed.set(data.completed$);
        this.squad.set(data.squad$);
        this.profile.set(data.profile$);
      });
  }

  relativeDays(value: string): string {
    const days = Math.round(
      (Date.parse(`${value}T00:00:00Z`) - Date.parse(`${isoDate(new Date())}T00:00:00Z`)) /
        86_400_000,
    );
    if (days === 0) {
      return 'Today';
    }
    if (days === 1) {
      return 'Tomorrow';
    }
    if (days > 1) {
      return `In ${days} days`;
    }
    if (days === -1) {
      return 'Yesterday';
    }
    return `${Math.abs(days)} days ago`;
  }

  matchDate(value: string): string {
    return new Intl.DateTimeFormat('en-GB', {
      day: 'numeric',
      month: 'short',
      year: 'numeric',
      timeZone: 'UTC',
    }).format(new Date(`${value}T00:00:00Z`));
  }

  shortDate(value: string): string {
    return new Intl.DateTimeFormat('en-GB', {
      day: 'numeric',
      month: 'short',
      timeZone: 'UTC',
    }).format(new Date(`${value}T00:00:00Z`));
  }

  dayNumber(value: string): string {
    return new Intl.DateTimeFormat('en-GB', { day: 'numeric', timeZone: 'UTC' }).format(
      new Date(`${value}T00:00:00Z`),
    );
  }

  monthLabel(value: string): string {
    return new Intl.DateTimeFormat('en-GB', { month: 'short', timeZone: 'UTC' }).format(
      new Date(`${value}T00:00:00Z`),
    );
  }

  score(match: Match): string {
    if (match.match_status !== 'completed') {
      return MISSING_VALUE;
    }
    return `${match.goals_for ?? 0}–${match.goals_against ?? 0}`;
  }

  homeAway(match: Match): string {
    return match.home_away === 'home' ? 'Home' : 'Away';
  }

  statusLabel(status: string): string {
    return status.replaceAll('_', ' ');
  }

  private longDate(): string {
    return new Intl.DateTimeFormat('en-GB', {
      weekday: 'long',
      day: 'numeric',
      month: 'long',
      year: 'numeric',
    }).format(new Date());
  }
}

function isoDate(date: Date): string {
  return date.toISOString().slice(0, 10);
}

function toSquadSummary(result: { items: readonly Player[]; total: number }): SquadSummary {
  const counts = new Map<string, number>();
  for (const player of result.items) {
    counts.set(player.position, (counts.get(player.position) ?? 0) + 1);
  }

  return {
    total: result.total,
    positions: Object.entries(POSITION_LABELS).map(([position, label]) => ({
      label,
      count: counts.get(position) ?? 0,
    })),
  };
}

function toFormResult(match: Match): FormResult {
  const goalsFor = match.goals_for ?? 0;
  const goalsAgainst = match.goals_against ?? 0;
  const letter = goalsFor > goalsAgainst ? 'W' : goalsFor === goalsAgainst ? 'D' : 'L';

  return {
    letter,
    label: letter === 'W' ? 'Win' : letter === 'D' ? 'Draw' : 'Loss',
    score: `${goalsFor}–${goalsAgainst}`,
    opponent: match.opponent,
  };
}

function asApiError(error: unknown, message: string): ApiError {
  return isApiError(error) ? error : new ApiError(0, 'internal_error', message);
}
