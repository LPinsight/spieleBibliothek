import { Component } from '@angular/core';
import { Product } from '../_interface/game-lookup';
import { ExternalGameSearchService } from '../_service/externalGameSearch.service';

@Component({
  selector: 'app-page-add-game',
  styleUrl: './page-add-game.component.scss',
  templateUrl: './page-add-game.component.html',
  standalone: false,
})
export class PageAddGameComponent {
  barcode = '';
  products: Product[] = [];
  error = '';
  hasSearched = false;

  constructor(private readonly externalGameSearch: ExternalGameSearchService) {}

  searchByBarcode() {
    const barcode = this.barcode.trim();

    if (!/^\d+$/.test(barcode)) {
      this.error = 'Bitte gib einen gültigen Barcode aus Ziffern ein.';
      return;
    }

    this.error = '';
    this.products = [];
    this.hasSearched = false;

    this.externalGameSearch.searchByBarcode(barcode).subscribe({
      next: (result) => {
        this.products = result.products;
        this.barcode = '';
        this.hasSearched = true;
      },
      error: () => {
        this.error = 'Die Suche ist momentan nicht verfügbar.';
      },
    });
  }
}
