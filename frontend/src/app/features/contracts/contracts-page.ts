import { ChangeDetectionStrategy, Component } from '@angular/core';
import { PagePlaceholder } from '../../shared/ui/page-placeholder/page-placeholder';

@Component({
  selector: 'app-contracts-page',
  imports: [PagePlaceholder],
  template: `
    <app-page-placeholder
      eyebrow="Contracts"
      title="Contract management"
      description="Contract terms, expiry, status, and history screens will live here."
    />
  `,
  changeDetection: ChangeDetectionStrategy.OnPush,
})
export class ContractsPage {}
