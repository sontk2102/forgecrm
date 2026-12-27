# ForgeCRM — Kịch bản phỏng vấn

## Pitch 30 giây
"Em dựng ForgeCRM, CRM SaaS multi-tenant bằng Golang theo modular monolith
clean architecture: 9 bounded context, PostgreSQL, worker riêng xử lý
automation qua transactional outbox và import CSV. Điểm em tập trung là cách
ly tenant + data scope phía server, state machine cho pipeline, chia lead theo
strategy, và idempotency để event trùng không tạo việc trùng. Code chia file
theo trách nhiệm, mỗi design pattern đều có bài toán và test đi kèm."

## Pitch 2 phút (theo luồng)
1. **Bài toán:** CRM nhiều doanh nghiệp dùng chung, dữ liệu khách hàng nhạy cảm,
   automation không được mất hoặc chạy trùng.
2. **Kiến trúc:** module theo bounded context, domain thuần, application qua
   port, PostgreSQL adapter, transport mỏng; manual DI ở composition root.
3. **Multi-tenancy:** shared schema + `tenant_id` mọi bảng/index/query, JWT mang
   tenant/role, cross-tenant trả 404, sales chỉ thấy record của mình.
4. **Nhất quán:** Unit of Work cho convert lead; outbox cùng transaction;
   worker claim SKIP LOCKED, retry backoff, dead-letter; inbox + unique
   execution cho effectively-once.
5. **Nghiệp vụ sâu:** deal state machine không bỏ giai đoạn, ticket SLA theo
   priority, lead assignment 3 strategy, import pipeline báo cáo từng dòng.
6. **Kiểm chứng:** unit test pattern/state machine, smoke end-to-end 37 checks
   trên PostgreSQL thật, chụp UI desktop/mobile, CI gofmt/vet/test + frontend build.
7. **Đường scale:** outbox relay sang Kafka, search sang OpenSearch, báo cáo
   sang ClickHouse, tách automation/communication trước.

## Câu hỏi xoáy và trả lời dựa trên code thật

**Vì sao không microservice ngay?**
Chưa có nhu cầu scale độc lập từng phần; modular monolith giữ transaction đơn
giản mà ranh giới module + port đã sẵn để tách. Tách sớm phải trả giá distributed
transaction và vận hành trước khi có tải thật.

**Chống lộ dữ liệu chéo tenant thế nào?**
Ba lớp: JWT tenant claim, mọi query lọc `tenant_id` (specification bắt buộc ở
contacts), và data scope theo role/owner trong application. Test smoke: admin
tenant Lotus đọc contact ForgeTech nhận 404; sales2 đọc contact của sales1
nhận 404.

**Automation chạy trùng thì sao?**
Delivery at-least-once nhưng execution có unique `(rule_id, event_id)` và inbox
dedupe theo consumer. Em đã kiểm chứng bằng cách reset một event processed về
pending: số task và execution không đổi.

**Worker chết giữa chừng?**
Event đang processing mà worker chết sẽ kẹt ở trạng thái đó — đây là giới hạn
MVP em biết rõ. Bản production cần lease/visibility timeout để reclaim, giống
cơ chế lease/fencing em đã làm ở OrbitFlow.

**Import 1 triệu dòng?**
Hiện tại CSV ≤5MB, worker chunk 500 dòng, dedupe bằng unique index, báo cáo
từng dòng. Scale tiếp: upload thẳng object storage, chia partition theo chunk,
bulk insert, và giới hạn import đồng thời theo tenant.

**Custom field mỗi tenant một kiểu?**
JSONB `custom_fields` + tags JSONB, tránh EAV query đau. Trường lọc thường
xuyên thì thêm expression index; cần validate schema chặt thì thêm bảng định
nghĩa field.

**Vì sao deal không được nhảy giai đoạn?**
Funnel và forecast mất ý nghĩa nếu new nhảy thẳng negotiation/won. State
machine ép đi từng bước, lùi một bước để sửa sai, reopen về negotiation.

**Đo hiệu năng chưa?**
Chưa load test ForgeCRM; em không bịa số. Phần đo tải/chaos em đã làm ở
OrbitFlow (trigger ~700 req/s, kill worker thu hồi lease). ForgeCRM bước tiếp
theo là benchmark dashboard/list và import lớn.

## Giới hạn nói thẳng khi được hỏi
Email giả lập, chưa billing/SSO, search ILIKE, chưa lease reclaim cho outbox
processing, round-robin chưa phải bộ đếm nguyên tử tuyệt đối. Biết giới hạn và
đường sửa quan trọng hơn khoe tính năng.
