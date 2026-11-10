import { HttpInterceptorFn } from '@angular/common/http';
import { inject } from '@angular/core';
import { from, switchMap } from 'rxjs';
import { ClerkService } from './clerk.service';

/** Adds the Clerk bearer token to public API requests. */
export const authInterceptor: HttpInterceptorFn = (request, next) => {
  if (!request.url.startsWith('/api/v1') || request.headers.has('Authorization')) {
    return next(request);
  }

  const clerk = inject(ClerkService);
  return from(clerk.token()).pipe(
    switchMap((token) => {
      if (!token) {
        return next(request);
      }
      return next(
        request.clone({
          setHeaders: { Authorization: `Bearer ${token}` },
        }),
      );
    }),
  );
};
