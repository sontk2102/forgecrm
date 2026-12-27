export interface ImportJob {
  id: string; status: string; filename?: string;
  total_rows: number; success_rows: number;
  duplicate_rows: number; error_rows: number; created_at: string;
  rows?: ImportRow[];
}
export interface ImportRow {
  row_number: number; status: string; message?: string;
}
