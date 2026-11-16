import { ChangeDetectionStrategy, Component, input } from '@angular/core';

export type NavIconName =
  | 'overview'
  | 'players'
  | 'matches'
  | 'performance'
  | 'medical'
  | 'contracts'
  | 'profile'
  | 'menu'
  | 'close'
  | 'signout';

/** Small outline icon set used by the application shell and page controls. */
@Component({
  selector: 'app-nav-icon',
  template: `
    <svg
      viewBox="0 0 20 20"
      width="16"
      height="16"
      fill="none"
      stroke="currentColor"
      stroke-width="1.5"
      stroke-linecap="round"
      stroke-linejoin="round"
      aria-hidden="true"
      focusable="false"
    >
      @switch (name()) {
        @case ('overview') {
          <rect x="2.75" y="2.75" width="5.5" height="5.5" rx="1" />
          <rect x="11.75" y="2.75" width="5.5" height="5.5" rx="1" />
          <rect x="2.75" y="11.75" width="5.5" height="5.5" rx="1" />
          <rect x="11.75" y="11.75" width="5.5" height="5.5" rx="1" />
        }
        @case ('players') {
          <circle cx="7.25" cy="6.5" r="2.5" />
          <path d="M2.75 16.5c0-2.5 2-4.5 4.5-4.5s4.5 2 4.5 4.5" />
          <path d="M13 4.25a2.5 2.5 0 0 1 0 4.5M14 12.25c1.9.35 3.25 2 3.25 4.25" />
        }
        @case ('matches') {
          <rect x="2.75" y="3.75" width="14.5" height="13" rx="2" />
          <path d="M2.75 7.5h14.5M6.5 2.5v2.5M13.5 2.5v2.5M6.5 11h2M11.5 11h2M6.5 14h2" />
        }
        @case ('performance') {
          <path d="M3.25 16.25V10M8 16.25V4.5M12.75 16.25V8M17.5 16.25V6.75" />
        }
        @case ('medical') {
          <path d="M10 3.25v13.5M3.25 10h13.5" />
        }
        @case ('contracts') {
          <path d="M5.25 2.75h6.5l3 3v11.5h-9.5z" />
          <path d="M11.75 2.75v3h3M7.75 9.25h4.5M7.75 12.25h4.5M7.75 15.25h2.5" />
        }
        @case ('profile') {
          <circle cx="10" cy="6.5" r="3" />
          <path d="M3.75 17c0-3.1 2.8-5.5 6.25-5.5s6.25 2.4 6.25 5.5" />
        }
        @case ('menu') {
          <path d="M3 5.5h14M3 10h14M3 14.5h14" />
        }
        @case ('close') {
          <path d="M4.5 4.5l11 11M15.5 4.5l-11 11" />
        }
        @case ('signout') {
          <path d="M8 3.25H4.25v13.5H8M12.25 6.5 15.75 10l-3.5 3.5M15.75 10h-8" />
        }
      }
    </svg>
  `,
  changeDetection: ChangeDetectionStrategy.OnPush,
})
export class NavIcon {
  readonly name = input.required<NavIconName>();
}
