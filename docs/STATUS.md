# 状态和交付边界
## 第一阶段
- [x] 独立 Go 模块，D2/D3/D4 与 HTTP 隔离
- [x] 30 条合成数据校验规则、expr 编译、证据行 ID、等级和依据
- [x] 原子规则快照，非法配置不覆盖旧版本
- [x] 合成 DRG/DIP 三组匹配、CC/MCC、六阶段路径与整数金额
- [x] 病案字段缺陷、人工确认与采纳/驳回存储接口
- [x] 独立 demo HTTP 契约与统一错误 envelope
## 待实现/联调
- [x] D2 审核工单领域状态机、进程内原子版本比较、请求重放和事件历史（非真实数据库）
- [x] D2 进程内不可变版本注册、摘要、CAS 活动切换、历史固定审核和回滚
- [x] D2 稳定证据行/字段、固定版本并发批量、确认工单申诉证据组装（合成领域原型）
- [ ] D2 真实数据库事务、API/RBAC 适配、异步持久任务、规则审批/灰度与持久化历史
- [ ] D3 官方地方规则与权重资料、预处理字典、分组完整优先级与年龄/离院细分、ClickHouse 聚合/下钻、版本重算差异
- [ ] D4 质控整改流、业务视图/AI 代理适配、真实审计持久化
- [ ] 与 B 确认 JWT/行级权限、审计写入接口以及数据字典；和 D 确认 AI task response。共享契约不得擅改。
- [ ] 真实院方测试与官方分组一致率无法由合成数据证明；未测不填数。
- v0.6候选：新增合成 Hierarchy；分层、独立 DIP、年龄闭区间、未知次诊断处理。尚未接HTTP、未完成真实正式验收。
v0.6 分层原型实际 go test -race -cover ./...、go vet ./...、go build -buildvcs=false ./... 全部退出0。D3语句覆盖80.0%，不是分支覆盖或官方一致率。
v0.7: D3 synthetic HierarchyRegistry immutable exact-byte SHA, stage, generation CAS active/rollback (including ABA), historical version calculations. Race/coverage, vet/build exit 0; D3 statements 80.1%. NHSA DRG/DIP 3.0 official workbooks download attempt timed out at 196193/3485057 and 15970/594645 bytes; incomplete files discarded, not imported or hashed as valid artifacts.
v0.8 候选：配置化合成分层注册表接入独立 /demo/group/v2，保持 v1 旧接口。真实规则仍未下载完整或导入；正式验收未完成。
v0.8 verified: actual localhost HTTP DRG and DIP responses saved in docs/evidence, render from responses; all Go race/cover, vet and build exits 0. Integration statement coverage 80.6%, D3 80.1%, D2 86.2%, D4 88.0%. Not clinical or settlement.
v0.9: 精确DRG合成事实聚合、区域/版本分区、零基准null、重复与冲突、下钻。官方手册原PDF核对；Go race/cover、vet/build均退出0，D3语句83.5%。真实CLI输出已保存 docs/evidence/analytics-v09.json。
v0.10 verified: D4 local remediation CAS state machine with immutable history, independent review and mandatory transition evidence. Go race/cover, vet and build exited 0; D4 statement coverage 87.5%. Task book §9 prerequisite ③ explicitly provides configurable fallback absent local rules; stakeholder selection pending. ClickHouse 24.8 locked in §12.
v0.11 verified: local D4 source-bound suggestion decision, tenant separation, explicit confirmation and idempotent replay. Not a real AI integration, auth boundary or clinical coding. Go race-cover, vet and build exit 0; D4 89.2% statement coverage. Independent reviewer PASS (local scope).
v0.12: actual PostgreSQL 16.16 migration, transition, replay, independent review, stale CAS, forced audit constraint rollback, restart. Synthetic seed only; B auth/Go API integration pending. Original acceptance denominator unchanged.
v0.13: real Go HTTP + PG16 local workflow, trusted resolver injection, strict body, scoped GET; explicitly demo only. Go suite and reviewer evidence separately recorded.

v0.14: formal eight-route local integration and OpenAPI draft; real synthetic aggregate and conditional coding adopt, explicit 503 for unavailable rule approval/appeal/model. Existing audit/group APIs preserved. See docs/02-contracts/route-integration-v014.md.

v0.15: actual opt-in loopback synthetic coding suggestion→human-confirmed decision, replay and invalid/unauthorized response gates. Explicit fixed 26 engineering milestones, separate formal 13. No clinical model, patient data, production auth or coding decision persistence claimed.

v0.16: verified real ClickHouse 24.8.14.39 local engine / persisted wide table, deterministic duplicate collapse and conflicting version rejection, exact expected synthetic counts/amounts and numeric indexes with tolerance, HTTP summary and detail. No production B ETL, auth or clinical assurance.

v0.17: PostgreSQL 16.16 actual batch/workorder lifecycle, trusted scope and department query, atomic review+history+replay, database restart. Frozen 100 single HTTP P95 and 10,000 batch including 1,000 actual persisted workorders passed locally. No clinical or production acceptance.

v0.18: PG immutable snapshots and synthetic denied-reference mapping, actual appeal draft-only orchestration with confirmed evidence and rule-version recomputation. Prior batch benchmark rerun includes snapshot writes. No real B/D or claim submission.

v0.19: actual PG16.16 immutable hierarchy pack bytes/digest, separate synthetic author and approval, CAS/replay and restart audit; real historical comparison HTTP with old/new result, delta and both paths plus server-rendered diagnostic HTML. No approved regional rules, production B or A integration. Default Go coverage excludes environment-gated PG/CH tests; not comparable to previous totals.

v0.20: national corrected DRG/DIP workbooks fully retrieved and ZIP-CRC checked, not authorized regional configuration or independent clinical labels. Offline QA evaluation utility and synthetic boundary tests, external labels marked unverified. Remaining 3 engineering milestones unchanged; handoff docs/07-quality/qa-gold-handoff.md.

v0.21: bounded national workbook reference import (pinned corrected SHA,
15 scoped rows, explicit provenance, abstention/unknown payment fields)
and separately frozen source references, actual 15/15 national configuration
matches. Independent manually designed 10 synthetic cases, 300 rule pairs,
actual 25 TP/275 TN/0 FP/FN, not clinical. Local QA01 B completed within
reference scope; QA02 A/B original real labels remain pending, 24/26 local.
No formal acceptance claimed; 0/13 unchanged.

v0.22: actual national DRG/DIP read-only catalog 16 sheets, 151411 nonempty
physical source rows (including headings), exact cell/pipe-token query,
pagination, source SHA and row position, actual local HTTP + HTML. Independent
all-cell parity comparison passed. Original 24/26, 0/13 unchanged; no
clinical labels, new grouping logic, or payment.

v0.23: Public local regional reference catalogue with explicit region/version/category and date-level availability, full source row parity. Clinical accuracy/payment still unverified. 24/26 local engineering; formal 0/13.
