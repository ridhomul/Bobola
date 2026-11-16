import { ChangeDetectionStrategy, Component, input } from '@angular/core';

@Component({
  selector: 'app-loading-state',
  template: `
    <div class="loading" role="status" aria-live="polite" [attr.aria-label]="message()">
      <span class="loading__bar loading__bar--title" aria-hidden="true"></span>
      <span class="loading__bar" aria-hidden="true"></span>
      <span class="loading__bar loading__bar--short" aria-hidden="true"></span>
      <span class="visually-hidden">{{ message() }}</span>
    </div>
  `,
  styles: `
    .loading {
      display: grid;
      gap: 0.625rem;
      padding: 1rem;
      border: 1px solid var(--border);
      border-radius: var(--radius-card);
      background: var(--surface);
    }

    .loading__bar {
      display: block;
      width: 100%;
      height: 0.75rem;
      border-radius: 0.25rem;
      background: var(--raised);
    }

    .loading__bar--title {
      width: 32%;
      height: 1rem;
    }

    .loading__bar--short {
      width: 62%;
    }

    .visually-hidden {
      position: absolute;
      width: 1px;
      height: 1px;
      padding: 0;
      margin: -1px;
      overflow: hidden;
      clip: rect(0, 0, 0, 0);
      white-space: nowrap;
      border: 0;
    }
  `,
  changeDetection: ChangeDetectionStrategy.OnPush,
})
export class LoadingState {
  readonly message = input('Loading…');
}
