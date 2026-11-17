import { ChangeDetectionStrategy, Component, input } from '@angular/core';

/**
 * The Bobola mark: a football drawn from one pentagon, its five seams, and a
 * single circle. It is monochrome so it can sit in the accent on the frame, or
 * in white on a dark field, without a second asset.
 */
@Component({
  selector: 'app-brand-mark',
  template: `
    <svg
      viewBox="0 0 24 24"
      fill="none"
      aria-hidden="true"
      focusable="false"
      [attr.width]="size()"
      [attr.height]="size()"
    >
      <circle cx="12" cy="12" r="9.1" stroke="currentColor" stroke-width="1.5" />
      <path
        d="M12 7.8 15.99 10.7 14.47 15.4 9.53 15.4 8.01 10.7Z"
        stroke="currentColor"
        stroke-width="1.3"
        stroke-linejoin="round"
      />
      <path
        d="M12 7.8V2.9M15.99 10.7l4.66-1.52M14.47 15.4l2.88 3.96M9.53 15.4l-2.88 3.96M8.01 10.7 3.35 9.18"
        stroke="currentColor"
        stroke-width="1.2"
        stroke-linecap="round"
      />
    </svg>
  `,
  styles: `
    :host {
      display: inline-flex;
    }

    svg {
      display: block;
    }
  `,
  changeDetection: ChangeDetectionStrategy.OnPush,
})
export class BrandMark {
  readonly size = input(28);
}
