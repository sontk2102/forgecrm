# Design Pattern trong ForgeCRM

Mỗi pattern dưới đây là code thật đang chạy, có test hoặc smoke chứng minh.
Nguyên tắc: pattern giải quyết bài toán cụ thể, không nhồi cho đủ số.

## 1. Clean/Hexagonal Architecture + Ports & Adapters
- **Bài toán:** business logic bị khóa vào HTTP/SQL thì khó test, khó tách service.
- **Ở đâu:** mọi module `domain/ application/ infrastructure/ transport/`;
  port ví dụ `contacts/application/ports.go`, adapter `infrastructure/postgres/`.
- **Vì sao:** domain thuần, use case test bằng fake port, thay PostgreSQL/Kafka
  không đụng nghiệp vụ.
- **Tradeoff:** nhiều file/interface hơn CRUD thẳng; chỉ đáng khi hệ thống sống lâu.

## 2. Repository + Unit of Work
- **Bài toán:** convert lead ghi contact + company + deal + lead status phải
  nguyên tử; event/audit không được lệch state.
- **Ở đâu:** `platform/database/unit_of_work.go` (tx qua context, repository
  resolve querier), `sales/application/convert_lead.go`.
- **Vì sao:** một transaction boundary rõ ràng, repository chạy được cả trong
  và ngoài tx.
- **Tradeoff:** tx qua context hơi ẩn; đổi lại application không biết pgx.

## 3. CQRS-lite
- **Bài toán:** đọc (dashboard/search/list view join nhiều bảng) và ghi
  (invariant, dedupe, state machine) có nhu cầu khác nhau.
- **Ở đâu:** command/query handler tách file (`lead_commands.go` /
  `lead_queries.go`), module `insights` là read-side thuần, cùng một database.
- **Vì sao:** tối ưu đọc không làm bẩn đường ghi, chưa cần event sourcing.
- **Khi không dùng:** CQRS đầy đủ + event sourcing là quá tay cho MVP này.

## 4. Domain Events + Transactional Outbox + Inbox
- **Bài toán:** lead tạo xong phải kích hoạt automation; ghi DB rồi publish
  event rời rạc sẽ mất event khi crash giữa chừng.
- **Ở đâu:** `shared/event`, `platform/outbox/{writer,claim}.go`, worker
  `bootstrap/worker.go`, unique `(rule_id,event_id)` trong migration 0005.
- **Vì sao:** event commit cùng state; worker retry/backoff/dead-letter;
  inbox dedupe cho effectively-once.
- **Tradeoff:** polling trễ ~2 giây; scale lớn thay bằng Kafka relay.

## 5. Strategy (chia lead)
- **Bài toán:** mỗi tenant chia lead một kiểu: vòng tròn, ít việc nhất, theo vùng.
- **Ở đâu:** `sales/domain/strategy_*.go`, factory `StrategyByName`, chọn qua
  API/settings, test từng strategy trong `assignment_test.go`.
- **Vì sao:** thêm cách chia mới không sửa intake pipeline.
- **Tradeoff:** round-robin suy ra từ tổng lead đã gán, đơn giản nhưng không
  phải bộ đếm nguyên tử tuyệt đối dưới tải cực cao.

## 6. State Machine
- **Bài toán:** lead/deal/ticket chuyển trạng thái bừa bãi làm hỏng funnel/SLA.
- **Ở đâu:** `sales/domain/{lead,deal}_state_machine.go`,
  `support/domain/ticket_state_machine.go` + test chuyển sai bị từ chối.
- **Vì sao:** luật chuyển trạng thái nằm trong domain, mọi đường ghi đều qua đó;
  deal không bỏ qua giai đoạn, converted/closed là terminal.
- **Tradeoff:** thêm trạng thái phải sửa bảng chuyển đổi có chủ đích.

## 7. Specification
- **Bài toán:** lọc contact theo search/company/owner/tag/scope kết hợp tùy ý,
  dễ sót điều kiện tenant/scope và dễ dính SQL injection.
- **Ở đâu:** `contacts/domain/specification.go`, dịch SQL parameterized ở
  `contacts/infrastructure/postgres/specification_sql.go`.
- **Vì sao:** tiêu chí là object domain kết hợp được; tenant + data scope là
  specification bắt buộc do builder chèn.
- **Tradeoff:** một tầng dịch nữa; module đơn giản hơn dùng filter struct.

## 8. Factory
- **Bài toán:** automation action lưu dạng `action_type + config JSON`, engine
  không nên if/else phình theo mỗi loại action.
- **Ở đâu:** `automation/application/action_factory.go` (create_task/send_email/
  add_tag/assign_owner), `NotificationChannelFactory` trong adapters.
- **Vì sao:** thêm action = thêm type + một case factory, engine không đổi.
- **Tradeoff:** config JSON cần validate ở factory (đã làm, có test).

## 9. Chain of Responsibility
- **Bài toán:** lead intake và import CSV là chuỗi bước validate → normalize →
  dedupe → assign/enrich → persist; mỗi bước cần test/sửa độc lập.
- **Ở đâu:** `sales/application/intake/step_*.go`,
  `imports/application/pipeline/step_*.go`, mỗi bước một file.
- **Vì sao:** dừng sớm khi trùng/lỗi, báo cáo từng dòng import, thứ tự rõ ràng.
- **Tradeoff:** luồng điều khiển gián tiếp hơn một hàm dài; bù bằng tên bước rõ.

## 10. Adapter
- **Bài toán:** email/search/webhook hôm nay giả lập/PostgreSQL, mai là
  SES/OpenSearch/HTTP thật.
- **Ở đâu:** `automation/infrastructure/adapters/` (simulated email, search
  indexer, webhook dispatcher) sau các port trong `application/ports.go`.
- **Vì sao:** worker pipeline giữ nguyên khi thay nhà cung cấp.
- **Tradeoff:** adapter no-op phải ghi rõ là seam, không giả vờ đã có OpenSearch.

## 11. Decorator
- **Bài toán:** logging/metrics cho command mà không rải vào use case.
- **Ở đâu:** `shared/application/decorators.go`, wiring thật ở
  `contacts/module.go` bọc create-contact; test ở `decorators_test.go`.
- **Vì sao:** cross-cutting concern tách khỏi nghiệp vụ, đo được từng command.
- **Khi không dùng:** không bọc mọi thứ; chỉ chỗ cần quan sát.

## 12. Builder
- **Bài toán:** tạo automation rule/segment lọc phải đảm bảo tổ hợp hợp lệ và
  không quên tenant/scope.
- **Ở đâu:** `automation/domain/rule_builder.go`,
  `contacts/application/segment_builder.go` + test.
- **Vì sao:** Build() validate toàn cục; segment builder tự chèn tenant + scope.
- **Tradeoff:** struct literal đơn giản thì builder là thừa; ở đây có invariant.

## Pattern cố ý không dùng
- **Event Sourcing:** audit + outbox đủ cho nhu cầu hiện tại; ES tăng độ phức tạp vận hành lớn.
- **Saga:** chưa có giao dịch phân tán qua nhiều service; Unit of Work trong một DB là đúng bài.
- **DI framework:** manual wiring ở composition root rõ ràng, dễ debug hơn ma thuật reflection.
- **Singleton/abstract factory:** không có bài toán tương ứng, thêm vào chỉ để khoe là phản pattern.
