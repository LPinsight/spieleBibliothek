import { Injectable } from '@angular/core';
import { HttpClient, HttpHeaders } from '@angular/common/http';
import { BehaviorSubject, combineLatest, map, Observable, switchMap, tap, of, from } from 'rxjs';
import Swal from 'sweetalert2';
import { API_CONFIG } from '../_config/api.config';

@Injectable({
  providedIn: 'root',
})
export class GameLibraryService {
  private readonly URL: string = API_CONFIG.databaseUrl;

  constructor(private http: HttpClient) {}
}
