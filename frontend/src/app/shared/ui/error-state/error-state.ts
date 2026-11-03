import {
  ChangeDetectionStrategy,
  Component,
  computed,
  input,
  output,
} from '@angular/core';
import { ApiError } from '../../../core/api/api-error';

@Component({
  selector: 'app-error-state',
  template: `
    <div class="state" role="alert">
      <h2>{{ title() }}</h2>
      <p>{{ message() }}</p>

      @if (error()?.requestId; as requestId) {
        <p class="meta">Request ID: <code>{{ requestId }}</code></p>
      }

      @if (details().length > 0) {
        <ul>
          @for (detail of details(); track detail.field + ':' + detail.reason) {
            <li>
              <strong>{{ detail.field }}</strong
              >: {{ detail.reason }}
            </li>
          }
        </ul>
      }

      <button type="button" (click)="retry.emit()">Try again</button>
    </div>
  `,
  styles: `
    .state {
      padding: var(--space-4);
      border: 1px solid var(--color-border);
      border-left: 4px solid #b42318;
      border-radius: var(--radius-md);
      background: var(--color-surface);
    }

    h2 {
      margin-bottom: var(--space-2);
      font-size: 1.125rem;
    }

    p {
      margin-bottom: var(--space-2);
    }

    .meta {
      color: var(--color-muted);
      font-size: 0.875rem;
    }

    code {
      overflow-wrap: anywhere;
    }

    ul {
      margin: 0 0 var(--space-4);
      padding-left: var(--space-6);
    }

    button {
      padding: var(--space-2) var(--space-4);
      border: 0;
      border-radius: var(--radius-sm);
      background: var(--color-accent);
      color: #ffffff;
      font: inherit;
      font-weight: 600;
      cursor: pointer;
    }

    button:hover {
      background: var(--color-accent-strong);
    }
  `,
  changeDetection: ChangeDetectionStrategy.OnPush,
})
export class ErrorState {
  readonly error = input<ApiError | null>(null);
  readonly retry = output<void>();

  readonly title = computed(() => {
    switch (this.error()?.code) {
      case 'validation_error':
        return 'Check the request';
      case 'not_found':
        return 'Not found';
      case 'conflict':
        return 'Conflict';
      case 'dependency_unavailable':
        return 'Service unavailable';
      case 'unauthenticated':
        return 'Sign-in required';
      case 'forbidden':
        return 'Access denied';
      case 'network_error':
        return 'Connection problem';
      case 'timeout':
        return 'Request timed out';
      default:
        return 'Something went wrong';
    }
  });

  readonly message = computed(
    () => this.error()?.message ?? 'An unexpected error occurred.',
  );

  readonly details = computed(() => this.error()?.details ?? []);
}
