import { Routes } from '@angular/router';
import { PageLibrary } from './page-library/page-library';
import { PageAddGame } from './page-add-game/page-add-game';

export const routes: Routes = [
  { path: 'spiele/neu',   component: PageAddGame},
  { path: '',             component: PageLibrary, pathMatch: 'full'},
  { path: '**',           redirectTo: ''}
];
