export interface Activity {
  id: string; type: string; subject: string; body?: string;
  related_type: string; related_id?: string; related_label?: string;
  owner_id?: string; owner_name?: string;
  due_at?: string | null; completed_at?: string | null;
  status: string; created_at: string;
}
export interface ActivityInput {
  type: string; subject: string; body?: string;
  related_type: string; related_id?: string; due_at?: string;
}
