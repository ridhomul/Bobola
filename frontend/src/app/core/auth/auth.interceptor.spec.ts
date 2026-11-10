import { HttpClient, provideHttpClient, withInterceptors } from '@angular/common/http';
import { HttpTestingController, provideHttpClientTesting } from '@angular/common/http/testing';
import { TestBed } from '@angular/core/testing';
import { authInterceptor } from './auth.interceptor';
import { ClerkService } from './clerk.service';

class FakeClerkService {
  tokenValue: string | null = 'token-123';

  token(): Promise<string | null> {
    return Promise.resolve(this.tokenValue);
  }
}

async function flushAsync(): Promise<void> {
  await new Promise((resolve) => setTimeout(resolve, 0));
}

describe('authInterceptor', () => {
  let http: HttpClient;
  let httpMock: HttpTestingController;
  let clerk: FakeClerkService;

  beforeEach(() => {
    TestBed.configureTestingModule({
      providers: [
        provideHttpClient(withInterceptors([authInterceptor])),
        provideHttpClientTesting(),
        { provide: ClerkService, useClass: FakeClerkService },
      ],
    });

    http = TestBed.inject(HttpClient);
    httpMock = TestBed.inject(HttpTestingController);
    clerk = TestBed.inject(ClerkService) as unknown as FakeClerkService;
  });

  afterEach(() => {
    httpMock.verify();
    TestBed.resetTestingModule();
  });

  it('adds the bearer token to API requests', async () => {
    http.get('/api/v1/players').subscribe();
    await flushAsync();

    const request = httpMock.expectOne('/api/v1/players');
    expect(request.request.headers.get('Authorization')).toBe('Bearer token-123');
    request.flush({});
  });

  it('does not add the header when there is no session token', async () => {
    clerk.tokenValue = null;
    http.get('/api/v1/players').subscribe();
    await flushAsync();

    const request = httpMock.expectOne('/api/v1/players');
    expect(request.request.headers.has('Authorization')).toBe(false);
    request.flush({});
  });

  it('does not add the header to non-API requests', async () => {
    http.get('/config.json').subscribe();
    await flushAsync();

    const request = httpMock.expectOne('/config.json');
    expect(request.request.headers.has('Authorization')).toBe(false);
    request.flush({});
  });
});
