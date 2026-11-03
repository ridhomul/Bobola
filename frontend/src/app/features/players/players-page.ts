import { ChangeDetectionStrategy, Component } from '@angular/core';
import { PagePlaceholder } from '../../shared/ui/page-placeholder/page-placeholder';

@Component({
  selector: 'app-players-page',
  imports: [PagePlaceholder],
  template: `
    <app-page-placeholder
      eyebrow="Players"
      title="Player management"
      description="Player profiles, search, status, and archive screens will live here."
    />
  `,
  changeDetection: ChangeDetectionStrategy.OnPush,
})
export class PlayersPage {}
