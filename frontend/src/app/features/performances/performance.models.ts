export interface Performance {
  id: string;
  player_id: string;
  match_id: string;
  match_date?: string | null;
  minutes_played: number;
  goals: number;
  assists: number;
  passes_completed: number;
  passes_attempted: number;
  key_passes: number;
  tackles: number;
  interceptions: number;
  clearances: number;
  shots: number;
  shots_on_target: number;
  yellow_cards: number;
  red_cards: number;
  created_at: string;
  updated_at: string;
}

export interface PerformanceInput {
  player_id: string;
  match_id: string;
  minutes_played: number;
  goals: number;
  assists: number;
  passes_completed: number;
  passes_attempted: number;
  key_passes: number;
  tackles: number;
  interceptions: number;
  clearances: number;
  shots: number;
  shots_on_target: number;
  yellow_cards: number;
  red_cards: number;
}

export interface PerformanceList {
  items: Performance[];
  total: number;
  limit: number;
  offset: number;
}

export interface PerformanceListQuery {
  limit?: number;
  offset?: number;
  player_id?: string;
  match_id?: string;
  from?: string;
  to?: string;
  sort?: string;
}

export interface PerformanceSummary {
  player_id: string;
  from?: string | null;
  to?: string | null;
  matches_played: number;
  minutes_played: number;
  goals: number;
  assists: number;
  passes_completed: number;
  passes_attempted: number;
  pass_accuracy_percentage: number;
  key_passes: number;
  tackles: number;
  interceptions: number;
  clearances: number;
  shots: number;
  shots_on_target: number;
  shot_accuracy_percentage: number;
  yellow_cards: number;
  red_cards: number;
}

export interface PerformanceSummaryQuery {
  player_id: string;
  from?: string;
  to?: string;
}
