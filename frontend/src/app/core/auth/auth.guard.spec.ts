import { signal } from '@angular/core';
import { TestBed } from '@angular/core/testing';
import { ActivatedRouteSnapshot, Router, RouterStateSnapshot } from '@angular/router';
import { provideRouter } from '@angular/router';
import { authGuard } from './auth.guard';
import { ClerkService } from './clerk.service';

class FakeClerkService {
  readonly signedIn = signal(false);
}

describe('authGuard', () => {
  beforeEach(() => {
    TestBed.configureTestingModule({
      providers: [provideRouter([]), { provide: ClerkService, useClass: FakeClerkService }],
    });
  });

  it('allows a signed-in user', () => {
    const clerk = TestBed.inject(ClerkService);
    clerk.signedIn.set(true);

    const result = TestBed.runInInjectionContext(() =>
      authGuard(
        {} as ActivatedRouteSnapshot,
        {
          url: '/players',
        } as RouterStateSnapshot,
      ),
    );

    expect(result).toBe(true);
  });

  it('redirects an anonymous user to sign-in with the target URL', () => {
    const result = TestBed.runInInjectionContext(() =>
      authGuard(
        {} as ActivatedRouteSnapshot,
        {
          url: '/players?status=active',
        } as RouterStateSnapshot,
      ),
    );

    const router = TestBed.inject(Router);
    expect(router.serializeUrl(result as ReturnType<Router['createUrlTree']>)).toBe(
      '/sign-in?redirect=%2Fplayers%3Fstatus%3Dactive',
    );
  });
});
