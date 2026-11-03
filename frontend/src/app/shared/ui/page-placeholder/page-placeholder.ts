import { ChangeDetectionStrategy, Component, input } from '@angular/core';

@Component({
  selector: 'app-page-placeholder',
  template: `
    <section class="page" aria-labelledby="page-title">
      <p class="eyebrow">{{ eyebrow() }}</p>
      <h1 id="page-title">{{ title() }}</h1>
      <p class="lede">{{ description() }}</p>

      <div class="status-panel" role="status">
        <h2>Module shell</h2>
        <p>
          The route, layout, and shared states are ready. The CRUD screens are
          the next slice.
        </p>
      </div>
    </section>
  `,
  styles: `
    .page {
      max-width: 48rem;
    }

    .eyebrow {
      margin-bottom: var(--space-3);
      color: var(--color-muted);
      font-size: 0.75rem;
      font-weight: 700;
      letter-spacing: 0.08em;
      text-transform: uppercase;
    }

    h1 {
      margin-bottom: var(--space-4);
      font-size: clamp(2rem, 5vw, 3rem);
      letter-spacing: -0.02em;
      line-height: 1.1;
    }

    .lede {
      max-width: 60ch;
      color: var(--color-muted);
      font-size: 1.125rem;
    }

    .status-panel {
      margin-top: var(--space-6);
      padding: var(--space-4);
      border: 1px solid var(--color-border);
      border-left: 4px solid var(--color-accent);
      border-radius: var(--radius-md);
      background: var(--color-surface);
    }

    .status-panel h2 {
      margin-bottom: var(--space-2);
      font-size: 1rem;
    }

    .status-panel p {
      max-width: 60ch;
      margin-bottom: 0;
      color: var(--color-muted);
    }
  `,
  changeDetection: ChangeDetectionStrategy.OnPush,
})
export class PagePlaceholder {
  readonly eyebrow = input.required<string>();
  readonly title = input.required<string>();
  readonly description = input.required<string>();
}
