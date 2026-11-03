export type MatchStatus =
  | 'scheduled'
  | 'live'
  | 'completed'
  | 'postponed'
  | 'cancelled';

export type HomeAway = 'home' | 'away';

export interface Match {
  readonly id: string;
  readonly opponent: string;
  readonly competition: string;
  readonly match_date: string;
  readonly venue: string | null;
  readonly home_away: HomeAway;
  readonly match_status: MatchStatus;
  readonly goals_for: number | null;
  readonly goals_against: number | null;
  readonly created_at: string;
  readonly updated_at: string;
}

export interface MatchInput {
  readonly opponent: string;
  readonly competition: string;
  readonly match_date: string;
  readonly venue: string | null;
  readonly home_away: HomeAway;
  readonly match_status: MatchStatus;
  readonly goals_for: number | null;
  readonly goals_against: number | null;
}

export interface MatchList {
  readonly items: readonly Match[];
  readonly total: number;
  readonly limit: number;
  readonly offset: number;
}

export interface MatchListQuery {
  readonly limit?: number;
  readonly offset?: number;
  readonly q?: string;
  readonly match_status?: string;
  readonly home_away?: string;
  readonly from?: string;
  readonly to?: string;
  readonly sort?: string;
}
