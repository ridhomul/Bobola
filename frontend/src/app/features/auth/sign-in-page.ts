import {
  AfterViewInit,
  ChangeDetectionStrategy,
  Component,
  ElementRef,
  OnDestroy,
  ViewChild,
  effect,
  inject,
} from '@angular/core';
import { ActivatedRoute } from '@angular/router';
import { ClerkService } from '../../core/auth/clerk.service';
import { BrandMark } from '../../shared/ui/brand-mark/brand-mark';

@Component({
  selector: 'app-sign-in-page',
  imports: [BrandMark],
  templateUrl: './sign-in-page.html',
  styleUrl: './sign-in-page.css',
  changeDetection: ChangeDetectionStrategy.OnPush,
})
export class SignInPage implements AfterViewInit, OnDestroy {
  private readonly clerk = inject(ClerkService);
  private readonly route = inject(ActivatedRoute);

  @ViewChild('clerkSignIn') private signInRef?: ElementRef<HTMLDivElement>;

  readonly error = this.clerk.error;
  readonly signedIn = this.clerk.signedIn;

  constructor() {
    effect(() => {
      if (this.signedIn()) {
        const target = this.route.snapshot.queryParamMap.get('redirect');
        window.location.assign(target && target.startsWith('/') ? target : '/');
      }
    });
  }

  ngAfterViewInit(): void {
    if (this.signedIn() || this.error()) {
      return;
    }
    const node = this.signInRef?.nativeElement;
    if (node) {
      this.clerk.mountSignIn(node);
    }
  }

  ngOnDestroy(): void {
    this.clerk.destroy();
  }
}
