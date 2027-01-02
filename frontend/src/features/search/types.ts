export interface SearchItem { id: string; label: string; sublabel?: string }
export interface SearchResults {
  contacts: SearchItem[]; companies: SearchItem[]; leads: SearchItem[];
  deals: SearchItem[]; tickets: SearchItem[];
}
