import { HttpErrorResponse } from '@angular/common/http';
import { TimeoutError } from 'rxjs';

/** A field-level validation detail from the API error envelope. */
export interface ApiErrorDetail {
  readonly field: string;
  readonly reason: string;
}

interface ApiErrorPayload {
  readonly code?: unknown;
  readonly message?: unknown;
  readonly request_id?: unknown;
  readonly details?: unknown;
}

interface ApiErrorEnvelope {
  readonly error?: ApiErrorPayload;
}

/**
 * A normalized API failure. Server errors use the ADR-0009 codes; client-side
 * failures use `network_error` or `timeout`.
 *
 * `unauthenticated` and `forbidden` are mapped now so the shared error state
 * can render them, but the sign-in and authorization flows arrive in M3.
 */
export class ApiError extends Error {
  constructor(
    readonly status: number,
    readonly code: string,
    message: string,
    readonly requestId?: string,
    readonly details: readonly ApiErrorDetail[] = [],
  ) {
    super(message);
    this.name = 'ApiError';
  }
}

/** Type guard for a normalized API failure. */
export function isApiError(error: unknown): error is ApiError {
  return error instanceof ApiError;
}

/** Maps an Angular, RxJS, or unknown failure to an ApiError. */
export function mapHttpError(error: unknown): ApiError {
  if (error instanceof TimeoutError) {
    return new ApiError(
      0,
      'timeout',
      'The request took too long. Check your connection and try again.',
    );
  }

  if (error instanceof HttpErrorResponse) {
    if (error.status === 0) {
      return new ApiError(
        0,
        'network_error',
        'The server could not be reached. Check your connection and try again.',
      );
    }

    if (error.status === 408) {
      return new ApiError(
        0,
        'timeout',
        'The request took too long. Check your connection and try again.',
      );
    }

    const payload = extractPayload(error.error);
    const code =
      typeof payload?.code === 'string'
        ? payload.code
        : codeForStatus(error.status);
    const message =
      typeof payload?.message === 'string'
        ? payload.message
        : defaultMessage(error.status);
    const requestId =
      typeof payload?.request_id === 'string'
        ? payload.request_id
        : (error.headers?.get('X-Request-ID') ?? undefined);

    return new ApiError(
      error.status,
      code,
      message,
      requestId,
      extractDetails(payload?.details),
    );
  }

  return new ApiError(
    0,
    'network_error',
    'The server could not be reached. Check your connection and try again.',
  );
}

function extractPayload(body: unknown): ApiErrorPayload | undefined {
  if (!body || typeof body !== 'object') {
    return undefined;
  }

  const envelope = body as ApiErrorEnvelope;
  return envelope.error && typeof envelope.error === 'object'
    ? envelope.error
    : undefined;
}

function extractDetails(value: unknown): ApiErrorDetail[] {
  if (!Array.isArray(value)) {
    return [];
  }

  const details: ApiErrorDetail[] = [];
  for (const item of value) {
    if (!item || typeof item !== 'object') {
      continue;
    }

    const detail = item as { field?: unknown; reason?: unknown };
    if (typeof detail.field === 'string' && typeof detail.reason === 'string') {
      details.push({ field: detail.field, reason: detail.reason });
    }
  }
  return details;
}

function codeForStatus(status: number): string {
  switch (status) {
    case 400:
      return 'validation_error';
    case 401:
      return 'unauthenticated';
    case 403:
      return 'forbidden';
    case 404:
      return 'not_found';
    case 409:
      return 'conflict';
    case 503:
      return 'dependency_unavailable';
    default:
      return 'internal_error';
  }
}

function defaultMessage(status: number): string {
  switch (status) {
    case 400:
      return 'The request was not valid.';
    case 401:
      return 'Sign in to continue.';
    case 403:
      return 'You do not have permission to do that.';
    case 404:
      return 'The requested item was not found.';
    case 409:
      return 'The request conflicts with the current state.';
    case 503:
      return 'A required service is unavailable. Try again shortly.';
    default:
      return 'Something went wrong. Try again.';
  }
}
