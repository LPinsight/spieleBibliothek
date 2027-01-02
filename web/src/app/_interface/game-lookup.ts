export interface GameLookupResult {
  products: Product[];
}

export interface Product {
  upc: string;
  ean: string;
  title: string;
  description: string;
  brand: string;
  category: string;
  images: string[];
}
