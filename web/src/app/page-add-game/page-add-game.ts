import { ChangeDetectorRef, Component, inject } from '@angular/core';
import { FormsModule } from '@angular/forms';
import { Topbar } from '../_template/topbar/topbar';
import {
  GameLookupService,
  LookupResult,
} from '../_services/game-lookup.service';

@Component({
  imports: [FormsModule, Topbar],
  selector: 'app-page-add-game',
  styleUrl: './page-add-game.scss',
  templateUrl: './page-add-game.html',
})
export class PageAddGame {
  private readonly gameLookup = inject(GameLookupService);
  private readonly cdr = inject(ChangeDetectorRef)

  searchedBarcode = '';

  barcode = '';
  result: LookupResult | null = null;
  loading = false;
  error = '';

  searchByBarcode(): void {
    const barcode = this.barcode.trim();

    if (!/^\d+$/.test(barcode)) {
      this.error = 'Bitte gib einen Barcode nur mit Ziffern ein.';
      this.result = null;
      return;
    }

    this.searchedBarcode = barcode;
    this.barcode = '';

    this.loading = true;
    this.error = '';
    this.result = null;

    this.gameLookup.lookupByBarcode(barcode).subscribe({
      next: (result) => {
        this.result = result;
        this.loading = false;
        this.cdr.markForCheck()
      },
      error: () => {
        this.error = 'Die Suche ist fehlgeschlagen. Prüfe, ob die Go-API läuft.';
        this.loading = false;
        this.cdr.markForCheck()
      },
    });
  }
}