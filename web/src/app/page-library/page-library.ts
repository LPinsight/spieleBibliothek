import { Component, ChangeDetectionStrategy } from '@angular/core';
import { Topbar } from '../_template/topbar/topbar';
import { RouterLink } from '@angular/router';

@Component({
  selector: 'app-page-library',
  imports: [Topbar, RouterLink],
  templateUrl: './page-library.html',
  changeDetection: ChangeDetectionStrategy.Eager,
  styleUrl: './page-library.scss',
})
export class PageLibrary {

}
