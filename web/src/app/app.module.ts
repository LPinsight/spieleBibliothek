import { NgModule } from '@angular/core';
import { BrowserModule, Title } from '@angular/platform-browser';
import { MatIconModule } from '@angular/material/icon';
import { BrowserAnimationsModule } from '@angular/platform-browser/animations';
import { RouterModule, Routes } from '@angular/router';

import { AppComponent } from './app.component';
import { TemplateHeaderComponent } from './_template/template-header/template-header.component';
import { ToastrModule } from '@relynn/ngx-toastr';
import { FormsModule, ReactiveFormsModule } from '@angular/forms';
import { provideHttpClient, withInterceptorsFromDi, withXhr } from '@angular/common/http';
import { PageHomeComponent } from './page-home/page-home.component';
import { TemplateSidebarComponent } from './_template/template-sidebar/template-sidebar.component';
import { TemplateSidebarNavComponent } from './_template/template-sidebar-nav/template-sidebar-nav.component';
import { PageSammlungComponent } from './page-sammlung/page-sammlung.component';
import { PageAddGameComponent } from './page-add-game/page-add-game.component';

const navigationRoutes: Routes = [
  // { path: 'settings', component: PageSettingsComponent },
  { path: 'sammlung', component: PageSammlungComponent, data: { title: 'Meine Spielesammlung' } },
  { path: 'sammlung/neu', component: PageAddGameComponent, data: { title: 'Spiel hinzufügen' } },
  { path: '', component: PageHomeComponent, pathMatch: 'full', data: { title: 'Übersicht' } },
  // {path: '**', redirectTo: '/'},
];

@NgModule({
  declarations: [
    AppComponent,
    PageHomeComponent,
    PageSammlungComponent,
    TemplateHeaderComponent,
    TemplateSidebarComponent,
    TemplateSidebarNavComponent,
    PageAddGameComponent,
  ],
  bootstrap: [AppComponent],
  imports: [
    BrowserModule,
    ReactiveFormsModule,
    MatIconModule,
    RouterModule.forRoot(navigationRoutes),
    BrowserAnimationsModule,
    ToastrModule.forRoot(),
    FormsModule,
  ],
  providers: [provideHttpClient(withXhr(), withInterceptorsFromDi())],
})
export class AppModule {}
