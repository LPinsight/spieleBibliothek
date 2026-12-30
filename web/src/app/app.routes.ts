import { Routes } from '@angular/router';
import { PageLibrary } from './page-library/page-library';

export const routes: Routes = [
  { path: '',   component: PageLibrary},
  { path: '**', redirectTo: ''}
];
