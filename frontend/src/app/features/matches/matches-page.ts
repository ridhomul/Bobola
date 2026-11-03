import { ChangeDetectionStrategy, Component } from '@angular/core';
import { PagePlaceholder } from '../../shared/ui/page-placeholder/page-placeholder';

@Component({
  selector: 'app-matches-page',
  imports: [PagePlaceholder],
  template: `
    <app-page-placeholder
      eyebrow="Matches"
      title="Match management"
      description="Fixture history, results, and match status screens will live here."
    />
  `,
  changeDetection: ChangeDetectionStrategy.OnPush,
})
export class MatchesPage {}
