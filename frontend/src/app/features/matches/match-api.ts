import { Injectable, inject } from '@angular/core';
import { Observable } from 'rxjs';
import { ApiClient } from '../../core/api/api-client';
import {
  Match,
  MatchInput,
  MatchList,
  MatchListQuery,
} from './match.models';

@Injectable({ providedIn: 'root' })
export class MatchApi {
  private readonly api = inject(ApiClient);

  list(query: MatchListQuery): Observable<MatchList> {
    return this.api.get<MatchList>('/matches', { ...query });
  }

  get(id: string): Observable<Match> {
    return this.api.get<Match>(`/matches/${id}`);
  }

  create(input: MatchInput): Observable<Match> {
    return this.api.post<Match>('/matches', input);
  }

  update(id: string, input: MatchInput): Observable<Match> {
    return this.api.put<Match>(`/matches/${id}`, input);
  }
}
