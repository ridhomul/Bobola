import { signal } from '@angular/core';
import { TestBed } from '@angular/core/testing';
import { provideRouter } from '@angular/router';
import { ClerkService } from '../../core/auth/clerk.service';
import { SignInPage } from './sign-in-page';

class FakeClerkService {
  readonly signedIn = signal(false);
  readonly error = signal<string | null>(null);
  readonly mountSignIn = vi.fn();
  readonly destroy = vi.fn();
}

describe('SignInPage', () => {
  function configure(clerk: FakeClerkService): void {
    TestBed.configureTestingModule({
      imports: [SignInPage],
      providers: [provideRouter([]), { provide: ClerkService, useValue: clerk }],
    });
  }

  it('mounts the Clerk sign-in component', () => {
    const clerk = new FakeClerkService();
    configure(clerk);

    const fixture = TestBed.createComponent(SignInPage);
    fixture.detectChanges();

    expect(clerk.mountSignIn).toHaveBeenCalledTimes(1);
  });

  it('shows the configuration error instead of mounting Clerk', () => {
    const clerk = new FakeClerkService();
    clerk.error.set('Authentication is not configured.');
    configure(clerk);

    const fixture = TestBed.createComponent(SignInPage);
    fixture.detectChanges();

    expect(fixture.nativeElement.textContent).toContain('Authentication is not configured.');
    expect(clerk.mountSignIn).not.toHaveBeenCalled();
  });
});
