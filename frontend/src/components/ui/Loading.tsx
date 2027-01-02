export function Loading({ text = "Đang tải dữ liệu…" }: { text?: string }) {
  return <div className="state-box"><span className="spinner" aria-hidden="true" /><p>{text}</p></div>;
}
export function ErrorState({ message, onRetry }: { message: string; onRetry?: () => void }) {
  return (
    <div className="state-box state-error">
      <p>Không tải được dữ liệu: {message}</p>
      {onRetry && <button className="btn btn-secondary btn-sm" onClick={onRetry}>Thử lại</button>}
    </div>
  );
}
