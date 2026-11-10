export type RehabilitationStatus = 'not_required' | 'not_started' | 'in_progress' | 'completed';

export type RecoveryStatus = 'diagnosed' | 'under_treatment' | 'recovering' | 'fully_recovered';

export type AvailabilityStatus = 'available' | 'doubtful' | 'unavailable';

export interface MedicalRecord {
  id: string;
  player_id: string;
  injury_type?: string;
  injury_date?: string;
  diagnosis?: string;
  rehabilitation_status?: RehabilitationStatus;
  recovery_status: RecoveryStatus;
  availability_status: AvailabilityStatus;
  medical_notes?: string | null;
  created_at?: string;
  updated_at: string;
}

export interface MedicalInput {
  player_id: string;
  injury_type: string;
  injury_date: string;
  diagnosis: string;
  rehabilitation_status: RehabilitationStatus;
  recovery_status: RecoveryStatus;
  availability_status: AvailabilityStatus;
  medical_notes?: string | null;
}

export interface MedicalUpdateInput {
  injury_type: string;
  injury_date: string;
  diagnosis: string;
  rehabilitation_status: RehabilitationStatus;
  recovery_status: RecoveryStatus;
  availability_status: AvailabilityStatus;
  medical_notes?: string | null;
}

export interface MedicalList {
  items: MedicalRecord[];
  total: number;
  limit: number;
  offset: number;
}

export interface MedicalListQuery {
  limit?: number;
  offset?: number;
  player_id?: string;
  availability_status?: AvailabilityStatus;
  rehabilitation_status?: RehabilitationStatus;
  recovery_status?: RecoveryStatus;
  from?: string;
  to?: string;
  sort?: string;
}
