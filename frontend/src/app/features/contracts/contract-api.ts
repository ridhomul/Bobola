import { Injectable, inject } from '@angular/core';
import { Observable } from 'rxjs';
import { ApiClient } from '../../core/api/api-client';
import {
  Contract,
  ContractInput,
  ContractList,
  ContractListQuery,
  ContractUpdateInput,
} from './contract.models';

@Injectable({ providedIn: 'root' })
export class ContractApi {
  private readonly api = inject(ApiClient);

  list(query: ContractListQuery): Observable<ContractList> {
    return this.api.get<ContractList>('/contracts', { ...query });
  }

  get(id: string): Observable<Contract> {
    return this.api.get<Contract>(`/contracts/${id}`);
  }

  create(input: ContractInput): Observable<Contract> {
    return this.api.post<Contract>('/contracts', input);
  }

  update(id: string, input: ContractUpdateInput): Observable<Contract> {
    return this.api.put<Contract>(`/contracts/${id}`, input);
  }
}
