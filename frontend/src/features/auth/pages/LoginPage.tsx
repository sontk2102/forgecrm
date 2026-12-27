import { useState, type FormEvent } from "react";
import { useAuth } from "../../../app/AuthProvider";
import { errorMessage } from "../../../lib/apiClient";
import { Field, TextInput } from "../../../components/ui/FormField";

const DEMO = [
  { label: "Admin", email: "admin@forgecrm.vn" },
  { label: "Quản lý", email: "manager@forgecrm.vn" },
  { label: "Kinh doanh 1", email: "sales1@forgecrm.vn" },
  { label: "Kinh doanh 2", email: "sales2@forgecrm.vn" },
  { label: "Hỗ trợ", email: "support@forgecrm.vn" },
  { label: "Admin Lotus", email: "admin@lotus.vn" },
];
export function LoginPage() {
  const { login } = useAuth();
  const [email, setEmail] = useState("admin@forgecrm.vn");
  const [password, setPassword] = useState("Forge@123");
  const [error, setError] = useState<string | null>(null);
  const [saving, setSaving] = useState(false);
  const submit = async (e: FormEvent) => {
    e.preventDefault(); setSaving(true); setError(null);
    try { await login(email.trim(), password); }
    catch (err) { setError(errorMessage(err)); }
    finally { setSaving(false); }
  };
  return (
    <div className="login-page">
      <div className="login-card">
        <div className="login-brand">
          <span className="brand-mark">F</span>
          <div><h1>ForgeCRM</h1><p className="muted">Đăng nhập để quản lý khách hàng, cơ hội và hỗ trợ.</p></div>
        </div>
        <form className="login-form" onSubmit={submit}>
          <Field label="Email">
            <TextInput type="email" required value={email} onChange={(e) => setEmail(e.target.value)} autoComplete="email" />
          </Field>
          <Field label="Mật khẩu">
            <TextInput type="password" required value={password} onChange={(e) => setPassword(e.target.value)} autoComplete="current-password" />
          </Field>
          {error && <p className="form-error" role="alert">{error}</p>}
          <button className="btn btn-primary" type="submit" disabled={saving}>
            {saving ? "Đang đăng nhập…" : "Đăng nhập"}
          </button>
        </form>
        <div className="demo-box">
          <p className="muted small">Tài khoản demo (mật khẩu Forge@123) — bấm để điền sẵn:</p>
          <div className="demo-grid">
            {DEMO.map((d) => (
              <button key={d.email} className="btn btn-secondary btn-sm" type="button"
                onClick={() => { setEmail(d.email); setPassword("Forge@123"); setError(null); }}>
                {d.label}
              </button>
            ))}
          </div>
          <p className="muted small" style={{ marginTop: 10 }}>
            Admin Lotus thuộc tenant Lotus Retail để kiểm chứng cách ly dữ liệu giữa các tenant.
          </p>
        </div>
      </div>
    </div>
  );
}
