import { Drawer } from "../../../components/ui/Drawer";
import { Badge, toneFor } from "../../../components/ui/Badge";
import { Button } from "../../../components/ui/Button";
import { Loading } from "../../../components/ui/Loading";
import { useAsyncData } from "../../../lib/useAsyncData";
import { formatMoney, fullName } from "../../../lib/format";
import { STAGE_LABELS, label } from "../../../lib/labels";
import { getCompany } from "../api";
import type { Company } from "../types";

interface Props { company: Company; onClose: () => void; onEdit: (c: Company) => void }
export function CompanyDrawer({ company, onClose, onEdit }: Props) {
  const { data, loading, error } = useAsyncData(() => getCompany(company.id), [company.id]);
  const detail = data ?? company;
  return (
    <Drawer title={detail.name} subtitle={detail.industry || detail.city} onClose={onClose}>
      <dl className="detail-grid">
        <dt>Website</dt><dd>{detail.website || "—"}</dd>
        <dt>Email</dt><dd>{detail.email || "—"}</dd>
        <dt>Điện thoại</dt><dd>{detail.phone || "—"}</dd>
        <dt>Địa chỉ</dt><dd>{[detail.address, detail.city].filter(Boolean).join(", ") || "—"}</dd>
        <dt>Phụ trách</dt><dd>{detail.owner_name || "—"}</dd>
      </dl>
      <div><Button variant="secondary" size="sm" onClick={() => onEdit(detail)}>Sửa công ty</Button></div>
      {loading ? <Loading /> : error ? <p className="form-error">{error}</p> : (
        <>
          <section>
            <h3>Liên hệ thuộc công ty ({detail.contacts?.length ?? detail.contact_count})</h3>
            {(detail.contacts ?? []).length === 0 ? <p className="muted">Chưa có liên hệ.</p> : (
              <ul className="mini-list">
                {(detail.contacts ?? []).map((c) => (
                  <li key={c.id}><div><strong>{fullName(c.first_name, c.last_name)}</strong>
                    <div className="muted small">{c.title || ""}</div></div>
                    <span className="muted small">{c.email}</span></li>
                ))}
              </ul>
            )}
          </section>
          <section>
            <h3>Cơ hội bán hàng ({detail.deals?.length ?? detail.deal_count})</h3>
            {(detail.deals ?? []).length === 0 ? <p className="muted">Chưa có cơ hội.</p> : (
              <ul className="mini-list">
                {(detail.deals ?? []).map((d) => (
                  <li key={d.id}><div><strong>{d.title}</strong>
                    <div className="muted small">{formatMoney(d.value)}</div></div>
                    <Badge tone={toneFor(d.stage)}>{label(STAGE_LABELS, d.stage)}</Badge></li>
                ))}
              </ul>
            )}
          </section>
        </>
      )}
    </Drawer>
  );
}
