import { Button } from "../../../components/ui/Button";
import { formatDate, formatMoney } from "../../../lib/format";
import { DEAL_STAGES, type Deal } from "../types";

interface Props {
  deal: Deal;
  onEdit: (d: Deal) => void;
  onMove: (d: Deal, stage: string) => void;
}
const OPEN_STAGES = DEAL_STAGES.slice(0, 4);
export function DealCard({ deal, onEdit, onMove }: Props) {
  const idx = OPEN_STAGES.indexOf(deal.stage);
  return (
    <article className="deal-card">
      <strong>{deal.title}</strong>
      <span className="muted small">{deal.company_name || deal.contact_name || "Chưa gắn khách hàng"}</span>
      <span>{formatMoney(deal.value)} · {deal.probability}%</span>
      <span className="muted small">
        {deal.owner_name || "—"}{deal.expected_close_date ? ` · chốt ${formatDate(deal.expected_close_date)}` : ""}
      </span>
      {deal.stage === "lost" && deal.lost_reason && <span className="muted small">Lý do thua: {deal.lost_reason}</span>}
      <div className="deal-actions">
        <Button variant="ghost" size="sm" onClick={() => onEdit(deal)}>Sửa</Button>
        {idx > 0 && <Button variant="secondary" size="sm" onClick={() => onMove(deal, OPEN_STAGES[idx - 1])}>← Lùi</Button>}
        {idx >= 0 && idx < OPEN_STAGES.length - 1 && (
          <Button variant="secondary" size="sm" onClick={() => onMove(deal, OPEN_STAGES[idx + 1])}>Tiến →</Button>
        )}
        {idx >= 0 && <Button size="sm" onClick={() => onMove(deal, "won")}>Thắng</Button>}
        {idx >= 0 && <Button variant="danger" size="sm" onClick={() => onMove(deal, "lost")}>Thua</Button>}
      </div>
    </article>
  );
}
