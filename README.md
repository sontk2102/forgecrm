# ForgeCRM

CRM SaaS multi-tenant cỡ lớn cho portfolio/phỏng vấn: backend **Golang** theo
Clean/Hexagonal Architecture, PostgreSQL, worker automation/outbox, frontend
React + TypeScript. Code chia file/folder theo trách nhiệm, design pattern áp
dụng đúng bài toán và có test (xem [DESIGN_PATTERNS.md](DESIGN_PATTERNS.md)).

## Chạy nhanh (Windows)

1. Cài và mở **Docker Desktop**, đợi nó khởi động xong.
2. Giải nén, bấm đúp **`CHAY-FORGECRM.bat`**, đợi build xong (lần đầu vài phút).
3. Trình duyệt tự mở http://localhost:5173 — đăng nhập `admin@forgecrm.vn` / `Forge@123`.
4. Dừng bằng **`DUNG-FORGECRM.bat`** (dữ liệu vẫn giữ trong Docker volume).

## Chạy bằng Docker Compose (mọi hệ điều hành)

```bash
docker compose up --build
# Frontend http://localhost:5173 · API http://localhost:8080/healthz
```

## Deploy Render (free, một service duy nhất)

Repo có sẵn `render.yaml` (Blueprint) + `Dockerfile` ở thư mục gốc: **một**
web service Docker free (region Singapore, nhánh `main`) phục vụ cả frontend
React lẫn API Go trên cùng một URL, worker automation/import chạy nhúng trong
API (`EMBED_WORKER=true`). Không tạo database mới: dùng chung PostgreSQL free
hiện có với schema riêng `forgecrm` (`DB_SCHEMA=forgecrm`), không đụng bảng của
app khác trong cùng database.

Khi tạo Blueprint, Render sẽ hỏi `DATABASE_URL`: dán **External Database URL**
của database free hiện có trong dashboard (không commit giá trị thật vào repo).
`JWT_SECRET` được Render tự sinh. Tài khoản demo đăng nhập như mục dưới
(`admin@forgecrm.vn` / `Forge@123`) — đây là demo công khai, đổi
`SEED_DEMO_PASSWORD` trong dashboard trước khi chứa dữ liệu thật.

Lưu ý gói free: service ngủ khi không có truy cập nên lần mở đầu chậm
(khoảng 1 phút), và database free hiện dùng chung hết hạn khoảng
**21/01/2027** — cần gia hạn/nâng cấp hoặc chuyển database trước mốc đó.

## Tài khoản demo (mật khẩu `Forge@123`)

| Email | Vai trò | Tenant |
|---|---|---|
| admin@forgecrm.vn | Admin | ForgeTech Việt Nam |
| manager@forgecrm.vn | Manager | ForgeTech Việt Nam |
| sales1@forgecrm.vn | Sales (Hà Nội) | ForgeTech Việt Nam |
| sales2@forgecrm.vn | Sales (TP.HCM) | ForgeTech Việt Nam |
| support@forgecrm.vn | Support | ForgeTech Việt Nam |
| admin@lotus.vn | Admin | Lotus Retail (chứng minh cách ly tenant) |

## Tính năng

- Dashboard KPI, funnel pipeline, việc đến hạn, ticket SLA, activity gần đây
- Contacts/Companies: tìm kiếm, lọc, phân trang, custom fields JSONB, chống trùng email/SĐT
- Leads: chia tự động 3 chiến lược (round-robin / least-loaded / territory),
  chuyển đổi thành contact + company + deal trong một transaction
- Deals Kanban 6 giai đoạn với state machine (không bỏ qua giai đoạn)
- Activities/tasks timeline, Tickets với SLA theo mức ưu tiên
- Automation rule trigger/condition/action chạy qua transactional outbox + worker,
  chống chạy trùng bằng inbox + unique execution
- Import contacts CSV bất đồng bộ, báo cáo từng dòng success/duplicate/error
- Tìm kiếm toàn hệ thống, audit log, outbox monitor, team & settings
- Phân quyền RBAC + data scope phía server; bản ghi tenant khác trả 404

Email automation là **giả lập** (ghi vào bảng `simulated_emails`), không gửi thư thật.

## Cấu trúc

```text
backend/
  cmd/api, cmd/worker          # hai binary: HTTP API và background worker
  internal/bootstrap/          # composition root, manual DI
  internal/platform/           # config, database/UoW/migration, http, security, outbox, seed
  internal/shared/             # kernel dùng chung thật sự: actor, apperr, event, audit
  internal/modules/<module>/   # identity, contacts, sales, activities, support,
                               # automation, imports, insights, tenant
    domain/ application/ infrastructure/postgres/ transport/http/ module.go
  migrations/                  # SQL đánh số, embed vào binary
frontend/src/
  app/ features/<feature>/ components/ui/ lib/ styles/
scripts/smoke_test.py          # smoke end-to-end 37 checks
```

Chi tiết: [ARCHITECTURE.md](ARCHITECTURE.md) · [DESIGN_PATTERNS.md](DESIGN_PATTERNS.md) ·
[INTERVIEW.md](INTERVIEW.md) · [docs/API.md](docs/API.md)

## Kiểm chứng

```bash
cd backend && gofmt -l . && go vet ./... && go test ./...
cd frontend && npm run build
python3 scripts/smoke_test.py http://127.0.0.1:8080   # cần API + worker đang chạy
```
