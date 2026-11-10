import { Injectable, inject } from '@angular/core';
import { Observable } from 'rxjs';
import { ApiClient } from '../../core/api/api-client';
import { Player, PlayerInput, PlayerList, PlayerListQuery } from './player.models';

@Injectable({ providedIn: 'root' })
export class PlayerApi {
  private readonly api = inject(ApiClient);

  list(query: PlayerListQuery): Observable<PlayerList> {
    return this.api.get<PlayerList>('/players', { ...query });
  }

  get(id: string): Observable<Player> {
    return this.api.get<Player>(`/players/${id}`);
  }

  create(input: PlayerInput): Observable<Player> {
    return this.api.post<Player>('/players', input);
  }

  update(id: string, input: PlayerInput): Observable<Player> {
    return this.api.put<Player>(`/players/${id}`, input);
  }

  archive(id: string): Observable<void> {
    return this.api.post<void>(`/players/${id}/archive`, null);
  }

  uploadPhoto(id: string, file: File): Observable<Player> {
    const form = new FormData();
    form.append('file', file);
    return this.api.putForm<Player>(`/players/${id}/photo`, form);
  }

  deletePhoto(id: string): Observable<void> {
    return this.api.delete<void>(`/players/${id}/photo`);
  }

  getPhoto(id: string): Observable<Blob> {
    return this.api.getBlob(`/players/${id}/photo?v=${Date.now()}`);
  }
}
