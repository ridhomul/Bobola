import { Injectable, inject } from '@angular/core';
import { Observable } from 'rxjs';
import { ApiClient } from '../../core/api/api-client';
import {
  MedicalInput,
  MedicalList,
  MedicalListQuery,
  MedicalRecord,
  MedicalUpdateInput,
} from './medical.models';

@Injectable({ providedIn: 'root' })
export class MedicalApi {
  private readonly api = inject(ApiClient);

  list(query: MedicalListQuery): Observable<MedicalList> {
    return this.api.get<MedicalList>('/medical', { ...query });
  }

  get(id: string): Observable<MedicalRecord> {
    return this.api.get<MedicalRecord>(`/medical/${id}`);
  }

  create(input: MedicalInput): Observable<MedicalRecord> {
    return this.api.post<MedicalRecord>('/medical', input);
  }

  update(id: string, input: MedicalUpdateInput): Observable<MedicalRecord> {
    return this.api.put<MedicalRecord>(`/medical/${id}`, input);
  }
}
