import { TestBed } from '@angular/core/testing';
import { provideRouter } from '@angular/router';
import { RouterTestingHarness } from '@angular/router/testing';
import { routes } from './app.routes';
import { PlayersPage } from './features/players/players-page';
import { Home } from './pages/home/home';
import { NotFound } from './pages/not-found/not-found';

describe('routes', () => {
  beforeEach(() => {
    TestBed.configureTestingModule({
      providers: [provideRouter(routes)],
    });
  });

  it('renders the home page at the root path', async () => {
    const harness = await RouterTestingHarness.create();
    const component = await harness.navigateByUrl('/', Home);

    expect(component).toBeInstanceOf(Home);
  });

  it('renders the not-found page for an unknown path', async () => {
    const harness = await RouterTestingHarness.create();
    const component = await harness.navigateByUrl('/unknown', NotFound);

    expect(component).toBeInstanceOf(NotFound);
  });

  it('lazy-loads the players feature shell', async () => {
    const harness = await RouterTestingHarness.create();
    const component = await harness.navigateByUrl('/players', PlayersPage);

    expect(component).toBeInstanceOf(PlayersPage);
  });
});
