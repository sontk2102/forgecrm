import { globalSearch } from "../api";
import { useAsyncData } from "../../../lib/useAsyncData";
import { PageHeader } from "../../../components/ui/PageHeader";
import { EmptyState } from "../../../components/ui/EmptyState";
import { Loading, ErrorState } from "../../../components/ui/Loading";
import { navigate } from "../../../app/router";

const GROUPS = [
  { key: "contacts", title: "Liên hệ", path: "/contacts" },
  { key: "companies", title: "Công ty", path: "/companies" },
  { key: "leads", title: "Khách tiềm năng", path: "/leads" },
  { key: "deals", title: "Cơ hội bán hàng", path: "/deals" },
  { key: "tickets", title: "Phiếu hỗ trợ", path: "/tickets" },
] as const;
export function SearchPage({ keyword }: { keyword: string }) {
  const { data, loading, error, reload } = useAsyncData(
    () => globalSearch(keyword), [keyword]);
  const total = data ? GROUPS.reduce((sum, g) => sum + (data[g.key]?.length ?? 0), 0) : 0;
  return (
    <>
      <PageHeader title="Kết quả tìm kiếm" subtitle={`Từ khóa: “${keyword}”`} />
      {!keyword ? <EmptyState title="Hãy nhập từ khóa ở ô tìm kiếm phía trên" />
        : loading && !data ? <Loading />
        : error && !data ? <ErrorState message={error} onRetry={reload} />
        : total === 0 ? <EmptyState title="Không tìm thấy kết quả nào" hint="Thử từ khóa ngắn hơn hoặc kiểm tra chính tả." />
        : GROUPS.map((group) => {
            const items = data?.[group.key] ?? [];
            if (items.length === 0) return null;
            return (
              <section className="search-group" key={group.key}>
                <h3>{group.title} ({items.length})</h3>
                {items.map((item) => (
                  <button key={item.id} className="search-item" onClick={() => navigate(group.path)}>
                    <span><strong>{item.label}</strong>
                      {item.sublabel && <span className="muted small" style={{ display: "block" }}>{item.sublabel}</span>}
                    </span>
                    <span className="muted">Mở {group.title.toLowerCase()} →</span>
                  </button>
                ))}
              </section>
            );
          })}
    </>
  );
}
