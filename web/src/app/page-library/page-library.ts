import { Component, ChangeDetectionStrategy } from '@angular/core';
import { Topbar } from '../_template/topbar/topbar';

@Component({
  selector: 'app-page-library',
  imports: [Topbar],
  templateUrl: './page-library.html',
  changeDetection: ChangeDetectionStrategy.Eager,
  styleUrl: './page-library.scss',
})
export class PageLibrary {

}
