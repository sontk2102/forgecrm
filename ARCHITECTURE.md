# Kiến trúc ForgeCRM

## Định vị

ForgeCRM là **modular monolith** sẵn sàng tách microservice: mỗi module là một
bounded context (identity, contacts, sales, activities, support, automation,
imports, insights, tenant) với ranh giới domain/application/infrastructure/
transport. Chưa giả vờ có Kafka/OpenSearch/ClickHouse thật; thay vào đó có
ports/adapters + transactional outbox để thay thế khi quy mô đòi hỏi.

```text
React SPA ──HTTP/JSON──> API (Go) ──> PostgreSQL
                            │  ▲            ▲
                     outbox events     claim SKIP LOCKED
                            ▼  │            │
                         Worker (Go): automation engine + CSV import
```

## Nguyên tắc chia code

- `domain/` không import HTTP/PostgreSQL/framework; chứa entity, state machine,
  strategy, specification, builder.
- `application/` chứa use case (CQRS-lite command/query), chỉ phụ thuộc port.
- `infrastructure/postgres/` implement port bằng SQL parameterized.
- `transport/http/` chỉ parse/validate/map response.
- `internal/bootstrap/` là composition root, manual DI, không framework ma thuật.
- `internal/shared/` chỉ chứa kernel thật sự dùng chung; cấm misc/utils/helpers.
- Mỗi file một trách nhiệm, mục tiêu ≤220 dòng.

## Multi-tenancy

Shared database + shared schema: mọi bảng nghiệp vụ có `tenant_id`, mọi index
nghiệp vụ bắt đầu bằng `tenant_id`, mọi query bắt buộc lọc tenant. JWT mang
`tenant_id` + role. Bản ghi của tenant khác trả **404** (không lộ tồn tại).
Data scope: admin/manager thấy toàn tenant; sales chỉ record mình phụ trách
(contacts/companies/leads/deals); support xử lý ticket của mình + ticket chưa
gán, xem contacts/companies để hỗ trợ nhưng không sửa. Kiểm tra ở server trong
application layer, có smoke test chứng minh.

Đường nâng cấp: tenant enterprise cần cách ly mạnh → chuyển sang schema/DB
riêng; code không đổi vì tenant luôn đi qua actor/port.

## Nhất quán dữ liệu

- Transaction/Unit of Work cho flow nhiều bảng (convert lead, tạo lead/contact/
  ticket kèm outbox event + audit log).
- **Transactional Outbox**: event ghi cùng transaction với state; worker claim
  bằng `FOR UPDATE SKIP LOCKED`, retry backoff, dead-letter sau 5 lần.
- **Inbox + unique execution**: giao nhận at-least-once nhưng automation chạy
  effectively-once; event trùng không tạo task/email trùng (đã kiểm chứng bằng
  cách reset event processed về pending).
- Dedupe contact/lead bằng unique index từng phần `(tenant_id, lower(email))`
  và `(tenant_id, phone)` làm chốt chặn cuối dưới concurrency.
- Migration runner có `schema_migrations` + advisory lock; seed idempotent.

## Worker

Một binary riêng poll outbox (automation engine, search indexer adapter,
webhook adapter) và import jobs (claim SKIP LOCKED, xử lý chunk 500 dòng,
pipeline validate → normalize → dedupe → enrich → persist, báo cáo từng dòng).
API và worker scale độc lập; nhiều worker chạy song song an toàn nhờ SKIP
LOCKED + idempotency.

## Bảo mật

bcrypt password, JWT HMAC có exp/issuer/tenant/role claims, secret qua env,
error envelope nhất quán không lộ nội bộ, request id + structured logging,
validation ở domain, SQL parameterized toàn bộ (specification dịch sang SQL an
toàn), giới hạn kích thước body/CSV, page size clamp ≤200.

## Đường scale lên hệ thống lớn

| Nhu cầu | Hiện tại (MVP) | Khi scale |
|---|---|---|
| Event bus | Outbox + polling worker | Outbox relay → Kafka, consumer giữ nguyên inbox dedupe |
| Tìm kiếm | ILIKE PostgreSQL qua SearchIndexer port | OpenSearch fed từ outbox/CDC |
| Báo cáo | Aggregate PostgreSQL (insights read-side) | CDC → ClickHouse, dashboard đọc OLAP |
| Email | Simulated adapter ghi DB | SES/SMTP adapter + queue + rate limit theo tenant |
| Tách service | Module boundaries + ports | Automation/communication/search tách trước, core ở lại |
| Tenant lớn | Shared schema + tenant_id index | Partition theo tenant, DB riêng cho enterprise |
| Cache | Chưa cần | Redis cho cấu hình tenant/quyền/rate limit, key luôn chứa tenant_id |

Điểm nghẽn cần theo dõi trước: bảng `activities`/`outbox_events` tăng nhanh
(partition theo thời gian), tenant ồn ào (quota/rate limit theo tenant),
dashboard aggregate (materialized view rồi mới tới ClickHouse).

## Giới hạn MVP (nói thẳng)

- Email/campaign giả lập, chưa có SMTP thật, chưa webhook HTTP thật.
- Chưa có đăng ký tenant tự phục vụ, billing, SSO, 2FA.
- Tìm kiếm ILIKE, chưa full-text ranking.
- Kanban dùng nút chuyển giai đoạn, chưa kéo-thả.
- Chưa đo load/chaos như OrbitFlow; smoke test là kiểm chứng chức năng.
