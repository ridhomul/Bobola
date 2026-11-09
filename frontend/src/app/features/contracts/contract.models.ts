export type ContractStatus = 'draft' | 'active' | 'expired' | 'terminated';
export type SalaryPeriod = 'weekly' | 'monthly' | 'annual';
export type RenewalOptionType =
  | 'none'
  | 'club_option'
  | 'player_option'
  | 'mutual_option';

export interface Salary {
  amount: string;
  currency: string;
  period: SalaryPeriod;
}

export interface Renewal {
  option_type: RenewalOptionType;
  extension_months?: number | null;
  notification_deadline?: string | null;
  terms?: string | null;
}

export interface Contract {
  id: string;
  player_id: string;
  start_date: string;
  end_date: string;
  salary: Salary;
  contract_status: ContractStatus;
  renewal: Renewal;
  created_at: string;
  updated_at: string;
}

export interface ContractInput {
  player_id: string;
  start_date: string;
  end_date: string;
  salary: Salary;
  contract_status: ContractStatus;
  renewal?: Renewal;
}

export interface ContractUpdateInput {
  start_date: string;
  end_date: string;
  salary: Salary;
  contract_status: ContractStatus;
  renewal?: Renewal;
}

export interface ContractList {
  items: Contract[];
  total: number;
  limit: number;
  offset: number;
}

export interface ContractListQuery {
  limit?: number;
  offset?: number;
  player_id?: string;
  contract_status?: ContractStatus;
  from?: string;
  to?: string;
  sort?: string;
}
