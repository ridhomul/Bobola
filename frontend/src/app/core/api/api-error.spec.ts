import { HttpErrorResponse } from '@angular/common/http';
import { TimeoutError } from 'rxjs';
import { ApiError, mapHttpError } from './api-error';

describe('mapHttpError', () => {
  it('maps the ADR-0009 error envelope', () => {
    const response = new HttpErrorResponse({
      status: 400,
      error: {
        error: {
          code: 'validation_error',
          message: 'Request validation failed',
          request_id: 'request-1',
          details: [{ field: 'limit', reason: 'out_of_range' }],
        },
      },
    });

    const result = mapHttpError(response);

    expect(result).toBeInstanceOf(ApiError);
    expect(result.status).toBe(400);
    expect(result.code).toBe('validation_error');
    expect(result.message).toBe('Request validation failed');
    expect(result.requestId).toBe('request-1');
    expect(result.details).toEqual([
      { field: 'limit', reason: 'out_of_range' },
    ]);
  });

  it('falls back to a status-based code without an envelope', () => {
    const result = mapHttpError(
      new HttpErrorResponse({ status: 503, error: 'unavailable' }),
    );

    expect(result.code).toBe('dependency_unavailable');
    expect(result.message).toContain('required service');
  });

  it('maps a timeout', () => {
    const result = mapHttpError(new TimeoutError());

    expect(result.code).toBe('timeout');
    expect(result.status).toBe(0);
  });

  it('maps an unknown failure to a network error', () => {
    const result = mapHttpError(new Error('boom'));

    expect(result.code).toBe('network_error');
    expect(result.status).toBe(0);
  });
});
