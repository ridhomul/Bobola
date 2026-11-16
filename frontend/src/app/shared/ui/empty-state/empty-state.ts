import { ChangeDetectionStrategy, Component, input } from '@angular/core';

@Component({
  selector: 'app-empty-state',
  template: `
    <div class="state">
      <h2>{{ title() }}</h2>
      <p>{{ message() }}</p>
      <ng-content />
    </div>
  `,
  styles: `
    .state {
      padding: 1.25rem;
      border: 1px dashed var(--control);
      border-radius: var(--radius-card);
      background: var(--surface);
    }

    h2 {
      margin-bottom: 0.25rem;
      font-size: 0.875rem;
      font-weight: 600;
    }

    p {
      max-width: 58ch;
      margin: 0;
      color: var(--muted);
      font-size: 0.8125rem;
    }
  `,
  changeDetection: ChangeDetectionStrategy.OnPush,
})
export class EmptyState {
  readonly title = input('Nothing here yet');
  readonly message = input('There are no records to show.');
}
