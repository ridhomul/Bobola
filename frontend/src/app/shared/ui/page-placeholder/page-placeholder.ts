import { ChangeDetectionStrategy, Component, input } from '@angular/core';

@Component({
  selector: 'app-page-placeholder',
  template: `
    <section class="page" aria-labelledby="page-title">
      <h1 id="page-title">{{ title() }}</h1>
      <p class="lede">{{ description() }}</p>

      <div class="panel" role="status">
        <div class="panel__body">
          <h2>Module shell</h2>
          <p>The route, layout, and shared states are ready for this area.</p>
        </div>
      </div>
    </section>
  `,
  styles: `
    .page {
      max-width: 48rem;
    }

    .panel__body p {
      margin: var(--space-1) 0 0;
      color: var(--muted);
      font-size: var(--fs-small);
    }
  `,
  changeDetection: ChangeDetectionStrategy.OnPush,
})
export class PagePlaceholder {
  readonly title = input.required<string>();
  readonly description = input.required<string>();
}
