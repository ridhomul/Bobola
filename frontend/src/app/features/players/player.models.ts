export type PlayerPosition =
  | 'goalkeeper'
  | 'defender'
  | 'midfielder'
  | 'forward';

export type DominantFoot = 'left' | 'right' | 'both';

export type ClubStatus =
  | 'active'
  | 'loaned_out'
  | 'suspended'
  | 'retired'
  | 'released';

export interface Player {
  readonly id: string;
  readonly full_name: string;
  readonly date_of_birth: string;
  readonly nationality: string;
  readonly position: PlayerPosition;
  readonly dominant_foot: DominantFoot;
  readonly height_cm: number | null;
  readonly weight_kg: number | null;
  readonly jersey_number: number | null;
  readonly current_club_status: ClubStatus;
  readonly archived_at: string | null;
  readonly profile_photo_url: string | null;
  readonly created_at: string;
  readonly updated_at: string;
}

export interface PlayerInput {
  readonly full_name: string;
  readonly date_of_birth: string;
  readonly nationality: string;
  readonly position: PlayerPosition;
  readonly dominant_foot: DominantFoot;
  readonly height_cm: number | null;
  readonly weight_kg: number | null;
  readonly jersey_number: number | null;
  readonly current_club_status: ClubStatus;
}

export interface PlayerList {
  readonly items: readonly Player[];
  readonly total: number;
  readonly limit: number;
  readonly offset: number;
}

export interface PlayerListQuery {
  readonly limit?: number;
  readonly offset?: number;
  readonly q?: string;
  readonly position?: string;
  readonly current_club_status?: string;
  readonly archived?: string;
  readonly sort?: string;
}
