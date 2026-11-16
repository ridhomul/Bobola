import { ChangeDetectionStrategy, Component, computed, input, output } from '@angular/core';
import { ApiError } from '../../../core/api/api-error';

@Component({
  selector: 'app-error-state',
  template: `
    <div class="state" role="alert">
      <div class="state__body">
        <h2>{{ title() }}</h2>
        <p>{{ message() }}</p>

        @if (error()?.requestId; as requestId) {
          <p class="meta">Request ID: <code>{{ requestId }}</code></p>
        }

        @if (details().length > 0) {
          <ul>
            @for (detail of details(); track detail.field + ':' + detail.reason) {
              <li><strong>{{ detail.field }}</strong>: {{ detail.reason }}</li>
            }
          </ul>
        }
      </div>

      <button type="button" class="button button--quiet" (click)="retry.emit()">Try again</button>
    </div>
  `,
  styles: `
    .state {
      display: flex;
      align-items: flex-start;
      justify-content: space-between;
      gap: 1rem;
      padding: 0.875rem 1rem;
      border: 1px solid var(--border);
      border-radius: var(--radius-card);
      background: var(--surface);
    }

    .state__body {
      min-width: 0;
    }

    h2 {
      margin-bottom: 0.125rem;
      font-size: 0.875rem;
      font-weight: 600;
    }

    p {
      margin-bottom: 0;
      color: var(--muted);
      font-size: 0.8125rem;
    }

    .meta {
      margin-top: 0.25rem;
      color: var(--faint);
      font-size: 0.75rem;
    }

    code {
      overflow-wrap: anywhere;
      font-family: var(--font-mono);
      font-size: var(--fs-micro);
    }

    ul {
      margin: 0.375rem 0 0;
      padding-left: 1rem;
      color: var(--muted);
      font-size: 0.75rem;
    }

    button {
      flex: 0 0 auto;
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

  readonly message = computed(() => this.error()?.message ?? 'An unexpected error occurred.');

  readonly details = computed(() => this.error()?.details ?? []);
}
