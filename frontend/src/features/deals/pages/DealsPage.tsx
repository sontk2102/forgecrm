import { useState } from "react";
import { listDeals, setDealStage } from "../api";
import { DEAL_STAGES, type Deal } from "../types";
import { DealFormModal } from "../components/DealFormModal";
import { DealCard } from "../components/DealCard";
import { useAsyncData } from "../../../lib/useAsyncData";
import { PageHeader } from "../../../components/ui/PageHeader";
import { Button } from "../../../components/ui/Button";
import { EmptyState } from "../../../components/ui/EmptyState";
import { Loading, ErrorState } from "../../../components/ui/Loading";
import { useToast } from "../../../components/ui/Toast";
import { errorMessage } from "../../../lib/apiClient";
import { formatMoney } from "../../../lib/format";
import { STAGE_LABELS, label } from "../../../lib/labels";

export function DealsPage() {
  const toast = useToast();
  const [q, setQ] = useState(""); const [applied, setApplied] = useState("");
  const [editing, setEditing] = useState<Deal | null | undefined>(undefined);
  const { data, loading, error, reload } = useAsyncData(() => listDeals(applied), [applied]);
  const move = async (deal: Deal, stage: string) => {
    let lostReason: string | undefined;
    if (stage === "lost") {
      const reason = window.prompt("Lý do thua cơ hội này?", "");
      if (reason === null) return;
      lostReason = reason;
    }
    try {
      await setDealStage(deal.id, stage, lostReason);
      toast(`Đã chuyển sang giai đoạn ${label(STAGE_LABELS, stage)}`);
      await reload();
    } catch (err) { toast(errorMessage(err), "error"); }
  };
  const deals = data?.data ?? [];
  return (
    <>
      <PageHeader title="Cơ hội bán hàng" subtitle="Bảng Kanban theo 6 giai đoạn, tổng giá trị từng cột."
        action={<Button onClick={() => setEditing(null)}>+ Thêm cơ hội</Button>} />
      <form className="toolbar" onSubmit={(e) => { e.preventDefault(); setApplied(q.trim()); }}>
        <input className="input" placeholder="Tìm cơ hội theo tiêu đề…" value={q}
          onChange={(e) => setQ(e.target.value)} aria-label="Tìm cơ hội" />
        <Button variant="secondary" type="submit">Tìm</Button>
      </form>
      {loading && !data ? <Loading /> : error && !data ? <ErrorState message={error} onRetry={reload} />
        : deals.length === 0 ? (
          <EmptyState title="Chưa có cơ hội nào" hint="Tạo cơ hội mới hoặc chuyển đổi từ khách tiềm năng."
            action={<Button onClick={() => setEditing(null)}>Thêm cơ hội</Button>} />
        ) : (
          <div className="kanban">
            {DEAL_STAGES.map((stage) => {
              const column = deals.filter((d) => d.stage === stage);
              const total = column.reduce((sum, d) => sum + Number(d.value || 0), 0);
              return (
                <section className="kanban-col" key={stage} aria-label={label(STAGE_LABELS, stage)}>
                  <div className="kanban-head">
                    <strong>{label(STAGE_LABELS, stage)} ({column.length})</strong>
                  </div>
                  <span className="muted small">{formatMoney(total)}</span>
                  {column.length === 0 ? <p className="muted small">Trống</p> : column.map((deal) => (
                    <DealCard key={deal.id} deal={deal} onEdit={setEditing}
                      onMove={(d, s) => void move(d, s)} />
                  ))}
                </section>
              );
            })}
          </div>
        )}
      {editing !== undefined && (
        <DealFormModal deal={editing} onClose={() => setEditing(undefined)} onSaved={() => { void reload(); }} />
      )}
    </>
  );
}
