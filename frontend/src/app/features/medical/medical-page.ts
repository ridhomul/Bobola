import { ChangeDetectionStrategy, Component } from '@angular/core';
import { PagePlaceholder } from '../../shared/ui/page-placeholder/page-placeholder';

@Component({
  selector: 'app-medical-page',
  imports: [PagePlaceholder],
  template: `
    <app-page-placeholder
      eyebrow="Medical"
      title="Medical and fitness"
      description="Injury history, rehabilitation, recovery, and availability screens will live here."
    />
  `,
  changeDetection: ChangeDetectionStrategy.OnPush,
})
export class MedicalPage {}
