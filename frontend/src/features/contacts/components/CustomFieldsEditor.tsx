import { Button } from "../../../components/ui/Button";
import { TextInput } from "../../../components/ui/FormField";
export interface KvPair { key: string; value: string }
interface Props { pairs: KvPair[]; onChange: (pairs: KvPair[]) => void }
export function CustomFieldsEditor({ pairs, onChange }: Props) {
  const update = (i: number, patch: Partial<KvPair>) =>
    onChange(pairs.map((p, idx) => (idx === i ? { ...p, ...patch } : p)));
  return (
    <div>
      <span className="field-label">Trường tùy chỉnh (custom fields)</span>
      <div style={{ marginTop: 8 }}>
        {pairs.map((p, i) => (
          <div className="kv-row" key={i}>
            <TextInput placeholder="Tên trường, vd: nganh_nghe" value={p.key}
              onChange={(e) => update(i, { key: e.target.value })} aria-label="Tên trường tùy chỉnh" />
            <TextInput placeholder="Giá trị" value={p.value}
              onChange={(e) => update(i, { value: e.target.value })} aria-label="Giá trị trường tùy chỉnh" />
            <Button variant="ghost" size="sm" onClick={() => onChange(pairs.filter((_, idx) => idx !== i))}>Xóa</Button>
          </div>
        ))}
        <Button variant="secondary" size="sm" onClick={() => onChange([...pairs, { key: "", value: "" }])}>
          + Thêm trường
        </Button>
      </div>
    </div>
  );
}
export function pairsToObject(pairs: KvPair[]): Record<string, string> {
  const out: Record<string, string> = {};
  for (const p of pairs) if (p.key.trim()) out[p.key.trim()] = p.value;
  return out;
}
export function objectToPairs(obj?: Record<string, unknown>): KvPair[] {
  return Object.entries(obj ?? {}).map(([key, value]) => ({ key, value: String(value ?? "") }));
}
