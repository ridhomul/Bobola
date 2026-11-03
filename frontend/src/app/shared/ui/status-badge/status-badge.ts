import { ChangeDetectionStrategy, Component, input } from '@angular/core';

export type StatusTone = 'neutral' | 'success' | 'warning' | 'danger';

@Component({
  selector: 'app-status-badge',
  template: `<span class="badge" [class]="'badge badge--' + tone()">{{
    label()
  }}</span>`,
  styles: `
    .badge {
      display: inline-block;
      padding: 0.125rem var(--space-2);
      border: 1px solid transparent;
      border-radius: 999px;
      font-size: 0.75rem;
      font-weight: 700;
      letter-spacing: 0.02em;
      text-transform: capitalize;
      white-space: nowrap;
    }

    .badge--neutral {
      border-color: var(--color-border);
      background: var(--color-bg);
      color: var(--color-muted);
    }

    .badge--success {
      border-color: #a7d7b8;
      background: #e8f5ec;
      color: #14532d;
    }

    .badge--warning {
      border-color: #e7c98b;
      background: #fff7e6;
      color: #7a4b00;
    }

    .badge--danger {
      border-color: #e3b2ac;
      background: #fdecea;
      color: #8a1c14;
    }
  `,
  changeDetection: ChangeDetectionStrategy.OnPush,
})
export class StatusBadge {
  readonly label = input.required<string>();
  readonly tone = input<StatusTone>('neutral');
}
