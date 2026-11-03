import { Routes } from '@angular/router';
import { Home } from './pages/home/home';
import { NotFound } from './pages/not-found/not-found';

export const routes: Routes = [
  {
    path: '',
    component: Home,
    title: 'Football Club OS',
  },
  {
    path: '**',
    component: NotFound,
    title: 'Page not found · Football Club OS',
  },
];
