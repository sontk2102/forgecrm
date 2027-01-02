import { Button } from "./Button";
interface Props { page: number; pageSize: number; total: number; onChange: (page: number) => void }
export function Pagination({ page, pageSize, total, onChange }: Props) {
  const pages = Math.max(1, Math.ceil(total / pageSize));
  if (total === 0) return null;
  return (
    <div className="pagination">
      <span className="muted">Trang {page}/{pages} · {total} bản ghi</span>
      <div className="row-gap">
        <Button variant="secondary" size="sm" disabled={page <= 1} onClick={() => onChange(page - 1)}>Trước</Button>
        <Button variant="secondary" size="sm" disabled={page >= pages} onClick={() => onChange(page + 1)}>Sau</Button>
      </div>
    </div>
  );
}
