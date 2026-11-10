import { Routes } from '@angular/router';
import { authGuard } from './core/auth/auth.guard';
import { Home } from './pages/home/home';
import { NotFound } from './pages/not-found/not-found';

export const routes: Routes = [
  {
    path: 'sign-in',
    loadComponent: () => import('./features/auth/sign-in-page').then((module) => module.SignInPage),
    title: 'Sign in · Football Club OS',
  },
  {
    path: '',
    canActivate: [authGuard],
    children: [
      {
        path: '',
        component: Home,
        title: 'Football Club OS',
      },
      {
        path: 'players',
        loadComponent: () =>
          import('./features/players/players-page').then((module) => module.PlayersPage),
        title: 'Players · Football Club OS',
      },
      {
        path: 'players/new',
        loadComponent: () =>
          import('./features/players/player-form-page').then((module) => module.PlayerFormPage),
        title: 'New player · Football Club OS',
      },
      {
        path: 'players/:id/edit',
        loadComponent: () =>
          import('./features/players/player-form-page').then((module) => module.PlayerFormPage),
        title: 'Edit player · Football Club OS',
      },
      {
        path: 'players/:id',
        loadComponent: () =>
          import('./features/players/player-detail-page').then((module) => module.PlayerDetailPage),
        title: 'Player · Football Club OS',
      },
      {
        path: 'matches',
        loadComponent: () =>
          import('./features/matches/matches-page').then((module) => module.MatchesPage),
        title: 'Matches · Football Club OS',
      },
      {
        path: 'matches/new',
        loadComponent: () =>
          import('./features/matches/match-form-page').then((module) => module.MatchFormPage),
        title: 'New match · Football Club OS',
      },
      {
        path: 'matches/:id/edit',
        loadComponent: () =>
          import('./features/matches/match-form-page').then((module) => module.MatchFormPage),
        title: 'Edit match · Football Club OS',
      },
      {
        path: 'matches/:id',
        loadComponent: () =>
          import('./features/matches/match-detail-page').then((module) => module.MatchDetailPage),
        title: 'Match · Football Club OS',
      },
      {
        path: 'performances',
        loadComponent: () =>
          import('./features/performances/performances-page').then(
            (module) => module.PerformancesPage,
          ),
        title: 'Performance · Football Club OS',
      },
      {
        path: 'medical',
        loadComponent: () =>
          import('./features/medical/medical-page').then((module) => module.MedicalPage),
        title: 'Medical · Football Club OS',
      },
      {
        path: 'contracts',
        loadComponent: () =>
          import('./features/contracts/contracts-page').then((module) => module.ContractsPage),
        title: 'Contracts · Football Club OS',
      },
      {
        path: '**',
        component: NotFound,
        title: 'Page not found · Football Club OS',
      },
    ],
  },
];
