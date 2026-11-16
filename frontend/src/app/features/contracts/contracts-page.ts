import { ChangeDetectionStrategy, Component, OnInit, inject, signal } from '@angular/core';
import { FormControl, FormGroup, ReactiveFormsModule, Validators } from '@angular/forms';
import { finalize } from 'rxjs';
import { ApiError, isApiError } from '../../core/api/api-error';
import { PermissionsService } from '../../core/auth/permissions.service';
import { EmptyState } from '../../shared/ui/empty-state/empty-state';
import { ErrorState } from '../../shared/ui/error-state/error-state';
import { LoadingState } from '../../shared/ui/loading-state/loading-state';
import { StatusBadge, StatusTone } from '../../shared/ui/status-badge/status-badge';
import { ContractApi } from './contract-api';
import {
  Contract,
  ContractInput,
  ContractList,
  ContractStatus,
  ContractUpdateInput,
  RenewalOptionType,
  SalaryPeriod,
} from './contract.models';
import { PlayerNameService } from '../players/player-name.service';

type ViewMode = 'list' | 'form';

@Component({
  selector: 'app-contracts-page',
  imports: [ReactiveFormsModule, EmptyState, ErrorState, LoadingState, StatusBadge],
  templateUrl: './contracts-page.html',
  changeDetection: ChangeDetectionStrategy.OnPush,
})
export class ContractsPage implements OnInit {
  private readonly contractApi = inject(ContractApi);
  readonly permissions = inject(PermissionsService);
  private readonly playerNames = inject(PlayerNameService);

  canReadFull(): boolean {
    return this.permissions.canReadContractFull();
  }

  readonly viewMode = signal<ViewMode>('list');
  readonly loading = signal(false);
  readonly saving = signal(false);
  readonly error = signal<ApiError | null>(null);
  readonly formError = signal<ApiError | null>(null);
  readonly serverErrors = signal<Record<string, string>>({});

  // List state
  readonly listResult = signal<ContractList | null>(null);
  readonly offset = signal(0);
  readonly limit = 20;

  // Selected detail
  readonly selectedContract = signal<Contract | null>(null);
  readonly editingId = signal<string | null>(null);

  // Filters
  readonly filters = new FormGroup({
    player_id: new FormControl('', { nonNullable: true }),
    contract_status: new FormControl<ContractStatus | ''>('', { nonNullable: true }),
    from: new FormControl('', { nonNullable: true }),
    to: new FormControl('', { nonNullable: true }),
    sort: new FormControl('-start_date', { nonNullable: true }),
  });

  // Form
  readonly contractForm = new FormGroup({
    player_id: new FormControl('', {
      nonNullable: true,
      validators: [Validators.required],
    }),
    start_date: new FormControl('', {
      nonNullable: true,
      validators: [Validators.required],
    }),
    end_date: new FormControl('', {
      nonNullable: true,
      validators: [Validators.required],
    }),
    salary_amount: new FormControl('', {
      nonNullable: true,
      validators: [Validators.required, Validators.pattern(/^\d+(\.\d{1,2})?$/)],
    }),
    salary_currency: new FormControl('EUR', {
      nonNullable: true,
      validators: [Validators.required, Validators.pattern(/^[A-Za-z]{3}$/)],
    }),
    salary_period: new FormControl<SalaryPeriod>('annual', {
      nonNullable: true,
      validators: [Validators.required],
    }),
    contract_status: new FormControl<ContractStatus>('active', {
      nonNullable: true,
      validators: [Validators.required],
    }),
    renewal_option_type: new FormControl<RenewalOptionType>('none', {
      nonNullable: true,
      validators: [Validators.required],
    }),
    renewal_extension_months: new FormControl<number | null>(null, {
      validators: [Validators.min(1), Validators.max(60)],
    }),
    renewal_notification_deadline: new FormControl<string>(''),
    renewal_terms: new FormControl<string>('', {
      validators: [Validators.maxLength(1000)],
    }),
  });

  get isEdit(): boolean {
    return this.editingId() !== null;
  }

  ngOnInit(): void {
    this.playerNames.load();
    this.loadList();
  }

  setView(mode: ViewMode): void {
    this.viewMode.set(mode);
    this.error.set(null);
    this.formError.set(null);
    this.serverErrors.set({});
  }

  loadList(): void {
    const f = this.filters.getRawValue();
    this.loading.set(true);
    this.error.set(null);

    this.contractApi
      .list({
        limit: this.limit,
        offset: this.offset(),
        player_id: f.player_id.trim() || undefined,
        contract_status: f.contract_status || undefined,
        from: f.from || undefined,
        to: f.to || undefined,
        sort: f.sort || undefined,
      })
      .pipe(finalize(() => this.loading.set(false)))
      .subscribe({
        next: (res) => this.listResult.set(res),
        error: (err: unknown) => {
          this.listResult.set(null);
          this.error.set(
            isApiError(err) ? err : new ApiError(0, 'internal_error', 'Could not load contracts.'),
          );
        },
      });
  }

  applyFilters(): void {
    this.offset.set(0);
    this.loadList();
  }

  resetFilters(): void {
    this.filters.reset({
      player_id: '',
      contract_status: '',
      from: '',
      to: '',
      sort: '-start_date',
    });
    this.offset.set(0);
    this.loadList();
  }

  previousPage(): void {
    this.offset.update((v) => Math.max(0, v - this.limit));
    this.loadList();
  }

  nextPage(): void {
    this.offset.update((v) => v + this.limit);
    this.loadList();
  }

  pageEnd(): number {
    const res = this.listResult();
    return res ? Math.min(this.offset() + res.items.length, res.total) : 0;
  }

  viewDetail(c: Contract): void {
    this.selectedContract.set(c);
    this.contractApi.get(c.id).subscribe({
      next: (full) => this.selectedContract.set(full),
      error: () => {
        // Keep the list data; the list request is already audited.
      },
    });
  }

  closeDetail(): void {
    this.selectedContract.set(null);
  }

  startCreate(): void {
    this.editingId.set(null);
    this.contractForm.reset({
      player_id: '',
      start_date: new Date().toISOString().slice(0, 10),
      end_date: '',
      salary_amount: '100000.00',
      salary_currency: 'EUR',
      salary_period: 'annual',
      contract_status: 'active',
      renewal_option_type: 'none',
      renewal_extension_months: null,
      renewal_notification_deadline: '',
      renewal_terms: '',
    });
    this.setView('form');
  }

  editContract(c: Contract): void {
    this.editingId.set(c.id);
    this.contractForm.patchValue({
      player_id: c.player_id,
      start_date: c.start_date,
      end_date: c.end_date,
      salary_amount: c.salary?.amount ?? '',
      salary_currency: c.salary?.currency ?? '',
      salary_period: c.salary?.period ?? 'monthly',
      contract_status: c.contract_status,
      renewal_option_type: c.renewal?.option_type ?? 'none',
      renewal_extension_months: c.renewal?.extension_months ?? null,
      renewal_notification_deadline: c.renewal?.notification_deadline ?? '',
      renewal_terms: c.renewal?.terms ?? '',
    });
    this.setView('form');
  }

  submitForm(): void {
    this.contractForm.markAllAsTouched();
    this.serverErrors.set({});
    this.formError.set(null);

    if (this.contractForm.invalid) {
      return;
    }

    const val = this.contractForm.getRawValue();
    const id = this.editingId();
    this.saving.set(true);

    const renewalPayload = {
      option_type: val.renewal_option_type,
      extension_months: val.renewal_extension_months,
      notification_deadline: val.renewal_notification_deadline || null,
      terms: val.renewal_terms?.trim() || null,
    };

    if (id) {
      const updatePayload: ContractUpdateInput = {
        start_date: val.start_date,
        end_date: val.end_date,
        salary: {
          amount: val.salary_amount.trim(),
          currency: val.salary_currency.trim().toUpperCase(),
          period: val.salary_period,
        },
        contract_status: val.contract_status,
        renewal: renewalPayload,
      };

      this.contractApi
        .update(id, updatePayload)
        .pipe(finalize(() => this.saving.set(false)))
        .subscribe({
          next: (updated) => {
            this.setView('list');
            this.selectedContract.set(updated);
            this.loadList();
          },
          error: (err: unknown) => this.handleFormError(err),
        });
    } else {
      const createPayload: ContractInput = {
        player_id: val.player_id.trim(),
        start_date: val.start_date,
        end_date: val.end_date,
        salary: {
          amount: val.salary_amount.trim(),
          currency: val.salary_currency.trim().toUpperCase(),
          period: val.salary_period,
        },
        contract_status: val.contract_status,
        renewal: renewalPayload,
      };

      this.contractApi
        .create(createPayload)
        .pipe(finalize(() => this.saving.set(false)))
        .subscribe({
          next: (created) => {
            this.setView('list');
            this.selectedContract.set(created);
            this.loadList();
          },
          error: (err: unknown) => this.handleFormError(err),
        });
    }
  }

  private handleFormError(err: unknown): void {
    if (isApiError(err)) {
      if (err.code === 'validation_error') {
        const fieldMap: Record<string, string> = {};
        for (const d of err.details) {
          fieldMap[d.field] = d.reason;
        }
        this.serverErrors.set(fieldMap);
        return;
      }
      if (err.code === 'conflict' || err.code === 'invalid_transition') {
        this.formError.set(err);
        return;
      }
    }

    this.formError.set(
      isApiError(err) ? err : new ApiError(0, 'internal_error', 'Could not save contract.'),
    );
  }

  statusTone(st: ContractStatus): StatusTone {
    switch (st) {
      case 'active':
        return 'success';
      case 'draft':
        return 'warning';
      case 'expired':
        return 'neutral';
      case 'terminated':
        return 'danger';
      default:
        return 'neutral';
    }
  }

  formatOptionType(opt: RenewalOptionType): string {
    switch (opt) {
      case 'club_option':
        return 'Club Option';
      case 'player_option':
        return 'Player Option';
      case 'mutual_option':
        return 'Mutual Option';
      default:
        return 'None';
    }
  }

  shortId(value: string): string {
    return `${value.slice(0, 8)}…${value.slice(-4)}`;
  }

  playerName(playerId: string): string {
    return this.playerNames.nameFor(playerId) ?? this.shortId(playerId);
  }

  errorMessage(field: string): string | null {
    const err = this.serverErrors()[field];
    if (err) {
      switch (err) {
        case 'not_found':
          return 'Referenced player not found.';
        case 'archived':
          return 'Cannot create contract for an archived player.';
        case 'must_be_after_start_date':
          return 'End date must be strictly after start date.';
        case 'too_many_decimals':
          return 'Salary cannot have more than 2 decimal places.';
        case 'player_already_has_active_contract':
          return 'This player already has an active contract.';
        case 'invalid_transition':
          return 'This contract status transition is not permitted.';
        default:
          return `Invalid value (${err}).`;
      }
    }

    const control = this.contractForm.get(field);
    if (control && control.touched && control.errors) {
      if (control.errors['required']) return 'This field is required.';
      if (control.errors['pattern']) return 'Invalid format.';
      if (control.errors['min']) return 'Value cannot be below minimum limit.';
      if (control.errors['max']) return 'Value exceeds allowed limit.';
    }
    return null;
  }
}
