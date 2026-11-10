import { HttpClient, HttpParams } from '@angular/common/http';
import { Injectable, inject } from '@angular/core';
import { Observable, catchError, throwError, timeout } from 'rxjs';
import { mapHttpError } from './api-error';

const API_BASE_URL = '/api/v1';
const REQUEST_TIMEOUT_MS = 10_000;

type QueryValue = string | number | boolean | undefined;
type QueryParams = Record<string, QueryValue>;
type HttpMethod = 'GET' | 'POST' | 'PUT' | 'DELETE';

/** Typed HTTP access to the public API. */
@Injectable({ providedIn: 'root' })
export class ApiClient {
  private readonly http = inject(HttpClient);

  get<T>(path: string, params?: QueryParams): Observable<T> {
    return this.request<T>('GET', path, undefined, params);
  }

  post<T>(path: string, body: unknown): Observable<T> {
    return this.request<T>('POST', path, body);
  }

  put<T>(path: string, body: unknown): Observable<T> {
    return this.request<T>('PUT', path, body);
  }

  delete<T>(path: string): Observable<T> {
    return this.request<T>('DELETE', path);
  }

  getBlob(path: string): Observable<Blob> {
    return this.http
      .get(`${API_BASE_URL}${path}`, {
        responseType: 'blob',
        headers: {
          'X-Request-ID': createRequestId(),
        },
      })
      .pipe(
        timeout(REQUEST_TIMEOUT_MS),
        catchError((error: unknown) => throwError(() => mapHttpError(error))),
      );
  }

  putForm<T>(path: string, body: FormData): Observable<T> {
    return this.http
      .request<T>('PUT', `${API_BASE_URL}${path}`, {
        body,
        headers: {
          'X-Request-ID': createRequestId(),
        },
      })
      .pipe(
        timeout(REQUEST_TIMEOUT_MS),
        catchError((error: unknown) => throwError(() => mapHttpError(error))),
      );
  }

  private request<T>(
    method: HttpMethod,
    path: string,
    body?: unknown,
    params?: QueryParams,
  ): Observable<T> {
    return this.http
      .request<T>(method, `${API_BASE_URL}${path}`, {
        body,
        params: toHttpParams(params),
        headers: {
          'X-Request-ID': createRequestId(),
        },
      })
      .pipe(
        timeout(REQUEST_TIMEOUT_MS),
        catchError((error: unknown) => throwError(() => mapHttpError(error))),
      );
  }
}

function toHttpParams(params?: QueryParams): HttpParams | undefined {
  if (!params) {
    return undefined;
  }

  let httpParams = new HttpParams();
  for (const [key, value] of Object.entries(params)) {
    if (value !== undefined) {
      httpParams = httpParams.set(key, String(value));
    }
  }
  return httpParams;
}

function createRequestId(): string {
  if (typeof crypto !== 'undefined' && 'randomUUID' in crypto) {
    return crypto.randomUUID();
  }
  return `${Date.now()}-${Math.random().toString(16).slice(2)}`;
}
