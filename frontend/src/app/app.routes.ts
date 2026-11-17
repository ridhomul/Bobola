import { Routes } from '@angular/router';
import { authGuard } from './core/auth/auth.guard';
import { Home } from './pages/home/home';
import { NotFound } from './pages/not-found/not-found';

export const routes: Routes = [
  {
    path: 'sign-in',
    loadComponent: () => import('./features/auth/sign-in-page').then((module) => module.SignInPage),
    title: 'Sign in · Bobola',
  },
  {
    path: '',
    canActivate: [authGuard],
    children: [
      {
        path: '',
        component: Home,
        title: 'Bobola',
      },
      {
        path: 'players',
        loadComponent: () =>
          import('./features/players/players-page').then((module) => module.PlayersPage),
        title: 'Players · Bobola',
      },
      {
        path: 'players/new',
        loadComponent: () =>
          import('./features/players/player-form-page').then((module) => module.PlayerFormPage),
        title: 'New player · Bobola',
      },
      {
        path: 'players/:id/edit',
        loadComponent: () =>
          import('./features/players/player-form-page').then((module) => module.PlayerFormPage),
        title: 'Edit player · Bobola',
      },
      {
        path: 'players/:id',
        loadComponent: () =>
          import('./features/players/player-detail-page').then((module) => module.PlayerDetailPage),
        title: 'Player · Bobola',
      },
      {
        path: 'matches',
        loadComponent: () =>
          import('./features/matches/matches-page').then((module) => module.MatchesPage),
        title: 'Matches · Bobola',
      },
      {
        path: 'matches/new',
        loadComponent: () =>
          import('./features/matches/match-form-page').then((module) => module.MatchFormPage),
        title: 'New match · Bobola',
      },
      {
        path: 'matches/:id/edit',
        loadComponent: () =>
          import('./features/matches/match-form-page').then((module) => module.MatchFormPage),
        title: 'Edit match · Bobola',
      },
      {
        path: 'matches/:id',
        loadComponent: () =>
          import('./features/matches/match-detail-page').then((module) => module.MatchDetailPage),
        title: 'Match · Bobola',
      },
      {
        path: 'performances',
        loadComponent: () =>
          import('./features/performances/performances-page').then(
            (module) => module.PerformancesPage,
          ),
        title: 'Performance · Bobola',
      },
      {
        path: 'medical',
        loadComponent: () =>
          import('./features/medical/medical-page').then((module) => module.MedicalPage),
        title: 'Medical · Bobola',
      },
      {
        path: 'contracts',
        loadComponent: () =>
          import('./features/contracts/contracts-page').then((module) => module.ContractsPage),
        title: 'Contracts · Bobola',
      },
      {
        path: '**',
        component: NotFound,
        title: 'Page not found · Bobola',
      },
    ],
  },
];
