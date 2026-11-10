import { provideHttpClient } from '@angular/common/http';
import { HttpTestingController, provideHttpClientTesting } from '@angular/common/http/testing';
import { TestBed } from '@angular/core/testing';
import { ApiClient } from './api-client';
import { ApiError } from './api-error';

describe('ApiClient', () => {
  let client: ApiClient;
  let httpMock: HttpTestingController;

  beforeEach(() => {
    TestBed.configureTestingModule({
      providers: [provideHttpClient(), provideHttpClientTesting()],
    });

    client = TestBed.inject(ApiClient);
    httpMock = TestBed.inject(HttpTestingController);
  });

  afterEach(() => {
    httpMock.verify();
  });

  it('sends a GET with the base path and a request ID', () => {
    let result: unknown;
    client.get('/players', { limit: 50, q: undefined }).subscribe((value) => (result = value));

    const request = httpMock.expectOne(
      (candidate) =>
        candidate.url === '/api/v1/players' &&
        candidate.method === 'GET' &&
        candidate.params.get('limit') === '50' &&
        !candidate.params.has('q'),
    );

    expect(request.request.headers.get('X-Request-ID')).toBeTruthy();

    const body = { items: [], total: 0, limit: 50, offset: 0 };
    request.flush(body);

    expect(result).toEqual(body);
  });

  it('maps a server error envelope to ApiError', () => {
    let error: unknown;
    client.get('/players/123').subscribe({
      error: (value) => (error = value),
    });

    const request = httpMock.expectOne('/api/v1/players/123');
    request.flush(
      {
        error: {
          code: 'not_found',
          message: 'Player not found',
          request_id: 'request-2',
        },
      },
      { status: 404, statusText: 'Not Found' },
    );

    expect(error).toBeInstanceOf(ApiError);
    expect((error as ApiError).code).toBe('not_found');
    expect((error as ApiError).requestId).toBe('request-2');
  });

  it('maps a network failure to ApiError', () => {
    let error: unknown;
    client.get('/players').subscribe({
      error: (value) => (error = value),
    });

    const request = httpMock.expectOne('/api/v1/players');
    request.error(new ProgressEvent('error'));

    expect(error).toBeInstanceOf(ApiError);
    expect((error as ApiError).code).toBe('network_error');
  });

  it('loads an authenticated blob from the base path', () => {
    let result: Blob | undefined;
    client.getBlob('/players/123/photo').subscribe((value) => (result = value));

    const request = httpMock.expectOne('/api/v1/players/123/photo');
    expect(request.request.method).toBe('GET');
    expect(request.request.responseType).toBe('blob');

    const blob = new Blob(['synthetic'], { type: 'image/jpeg' });
    request.flush(blob);

    expect(result).toBe(blob);
  });
});
