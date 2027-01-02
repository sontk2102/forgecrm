import { api } from "../../lib/apiClient";
import type { SearchResults } from "./types";
export function globalSearch(q: string): Promise<SearchResults> {
  return api.get<SearchResults>("/search", { q });
}
