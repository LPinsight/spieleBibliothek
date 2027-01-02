import { Injectable } from '@angular/core';
import { API_CONFIG } from '../_config/api.config';
import { HttpClient, HttpParams } from '@angular/common/http';
import { Observable } from 'rxjs';
import { GameLookupResult } from '../_interface/game-lookup';

@Injectable({
  providedIn: 'root',
})
export class ExternalGameSearchService {
  private readonly URL: string = API_CONFIG.databaseUrl;

  constructor(private readonly http: HttpClient) {}

  searchByBarcode(barcode: string): Observable<GameLookupResult> {
    const params = new HttpParams().set('barcode', barcode.trim());
    return this.http.get<GameLookupResult>(`${this.URL}neu/suche`, { params });
  }
}
