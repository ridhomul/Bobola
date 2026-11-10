import { inject } from '@angular/core';
import { CanActivateFn, Router } from '@angular/router';
import { ClerkService } from './clerk.service';

/** Redirects unauthenticated navigation to the sign-in page. */
export const authGuard: CanActivateFn = (_route, state) => {
  const clerk = inject(ClerkService);
  if (clerk.signedIn()) {
    return true;
  }

  const router = inject(Router);
  return router.createUrlTree(['/sign-in'], {
    queryParams: { redirect: state.url },
  });
};
