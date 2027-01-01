import { HttpParams } from '@angular/common/http';
import { Injectable, inject } from '@angular/core';
import { Observable } from 'rxjs';
import { ApiClientService } from './api-client.service';

export interface LookupProduct {
  upc: string;
  ean: string;
  title: string;
  description: string;
  brand: string;
  category: string;
  images: string[];
}

export interface LookupResult {
  products: LookupProduct[];
}

@Injectable({
  providedIn: 'root',
})
export class GameLookupService {
  private readonly api = inject(ApiClientService);

  lookupByBarcode(barcode: string): Observable<LookupResult> {
    const params = new HttpParams().set('barcode', barcode);

    return this.api.get<LookupResult>('/neu/suche', params);
  }
}