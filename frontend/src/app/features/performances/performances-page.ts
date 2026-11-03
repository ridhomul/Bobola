import { ChangeDetectionStrategy, Component } from '@angular/core';
import { PagePlaceholder } from '../../shared/ui/page-placeholder/page-placeholder';

@Component({
  selector: 'app-performances-page',
  imports: [PagePlaceholder],
  template: `
    <app-page-placeholder
      eyebrow="Performance"
      title="Player performance"
      description="Performance records, filters, and summaries will live here."
    />
  `,
  changeDetection: ChangeDetectionStrategy.OnPush,
})
export class PerformancesPage {}
