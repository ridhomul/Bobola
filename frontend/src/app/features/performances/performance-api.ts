import { Injectable, inject } from '@angular/core';
import { Observable } from 'rxjs';
import { ApiClient } from '../../core/api/api-client';
import {
  Performance,
  PerformanceInput,
  PerformanceList,
  PerformanceListQuery,
  PerformanceSummary,
  PerformanceSummaryQuery,
} from './performance.models';

@Injectable({ providedIn: 'root' })
export class PerformanceApi {
  private readonly api = inject(ApiClient);

  list(query: PerformanceListQuery): Observable<PerformanceList> {
    return this.api.get<PerformanceList>('/performances', { ...query });
  }

  get(id: string): Observable<Performance> {
    return this.api.get<Performance>(`/performances/${id}`);
  }

  create(input: PerformanceInput): Observable<Performance> {
    return this.api.post<Performance>('/performances', input);
  }

  summary(query: PerformanceSummaryQuery): Observable<PerformanceSummary> {
    return this.api.get<PerformanceSummary>('/performances/summary', { ...query });
  }
}
