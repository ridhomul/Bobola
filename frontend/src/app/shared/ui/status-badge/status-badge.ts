import { ChangeDetectionStrategy, Component, input } from '@angular/core';

export type StatusTone = 'neutral' | 'success' | 'warning' | 'danger';

@Component({
  selector: 'app-status-badge',
  template: `<span class="badge" [class]="'badge badge--' + tone()">{{ label() }}</span>`,
  styles: `
    .badge {
      display: inline-flex;
      align-items: center;
      min-height: 1.25rem;
      padding: 0 0.5rem;
      border: 1px solid transparent;
      border-radius: var(--radius-chip);
      font-size: var(--fs-micro);
      font-weight: 500;
      line-height: 1.2;
      text-transform: capitalize;
      white-space: nowrap;
    }

    .badge--neutral {
      background: var(--pill-neutral-bg);
      color: var(--pill-neutral-ink);
    }

    .badge--success {
      background: var(--pill-positive-bg);
      color: var(--pill-positive-ink);
    }

    .badge--warning {
      border-color: #fde68a;
      background: var(--pill-warning-bg);
      color: var(--pill-warning-ink);
    }

    .badge--danger {
      background: var(--pill-negative-bg);
      color: var(--pill-negative-ink);
    }
  `,
  changeDetection: ChangeDetectionStrategy.OnPush,
})
export class StatusBadge {
  readonly label = input.required<string>();
  readonly tone = input<StatusTone>('neutral');
}
