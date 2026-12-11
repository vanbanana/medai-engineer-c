# 医保智能管理系统 · 工程师 C 独立演示模块

开发与维护入口：[docs/INDEX.md](docs/INDEX.md)。各领域、测试、数据安全和接口契约独立维护。
**仅限合成数据与课程演示。不是官方医保审核、分组或临床工具。**

职责：D2 审核、D3 分组和估算、D4 病案质控与编码决策留痕。B 负责身份鉴权、数据存取、结算与系统装配；D 负责模型与 Prompt。无模型训练、无真实病历、无自动业务回写。

## 启动
需要 Go 1.23.x。进入 backend 执行：
```sh
go mod download
go test ./...
go run ./cmd/demo
```
仅绑定 127.0.0.1:8081（本机测试）。通过 DEMO_ADDR 可配置地址；不应将无业务鉴权的 demo 暴露公网。
```sh
curl http://127.0.0.1:8081/healthz
curl http://127.0.0.1:8081/api/v1/audit/rules
curl -H 'Content-Type: application/json' -d '{"current":{"patientRef":"demo-p","deptId":"demo-d","admitDate":"2026-01-01","dischargeDate":"2026-01-05","diagCodes":["DEMO-DX"],"age":54},"details":[{"id":"line-1","itemCode":"DEMO-X","itemName":"演示","itemType":"SERVICE","qty":0,"amount":100,"serviceDate":"2026-01-02"}],"scope":"inpatient"}' http://127.0.0.1:8081/api/v1/audit/check
curl -H 'Content-Type: application/json' -d '{"mode":"DRG","primaryDiagnosis":"DEMO-DX","secondaryDiagnoses":["DEMO-CC"],"stayDays":3,"age":60,"costCents":50000}' http://127.0.0.1:8081/api/v1/group/calc
```
规则 YAML 与分组 JSON 只使用明显标注的合成样例；真实数据须由团队提供并独立校验。

D4 remediation v0.10: local versioned state machine, independent review and auditable evidence references; see docs/05-d4-coding/coding.md.

v0.11 D4 coding decision reference binds model/prompt and patient metadata to the stored suggestion, rather than the decision request body. See coding.md for integration limitations.

v0.12: real PG16 reference test (requires PostgreSQL 16): `PG_BIN=/path/to/bin PG_SHARE=/path/to/share backend/sql/verify-remediation.sh`. Starts a fresh private localhost database, tests rollback and restart, then cleans up; never use production data.

v0.13: `PG_BIN=/path/bin PG_SHARE=/path/share backend/sql/verify-pg-http.sh` starts private synthetic PG16, runs the Go HTTP integration test, restarts PG and checks persisted state. This route is test/integration reference, not production B identity.

v0.15: optional local-only synthetic coding demo, see `docs/05-d4-coding/suggestion-local-v015.md`. Real B/D dependencies still required for production; no model training or HIS writeback.

v0.17 opt-in local PostgreSQL workorder/batch demo and actual performance check:
see `docs/03-d2-audit/workorder-pg-v017.md`; no production credentials stored.

v0.18: D2 draft-only appeal endpoint from immutable synthetic PG snapshot,
confirmed workorder and historical rules. See `docs/03-d2-audit/appeal-pg-v018.md`.

v0.19: PostgreSQL hierarchy version governance and diagnostic historical
comparison view, see `docs/04-d3-group/hierarchy-governance-v019.md`.

## v0.21 — official configuration alternative
The isolated read-only national configuration reference imports a bounded
prefix of actual corrected NHSA workbooks. It is not the complete clinical
grouper. For a reproducible alternative classroom evaluation, run
`python tools/qa/run_alternative.py` from the repository root (Go 1.23).
See docs/04-d3-group/national-reference-v021.md and
docs/07-quality/alternative-qa-v021.md.

## v0.22 — read-only national configuration catalog
From backend: `go run ./cmd/official-catalog -port 18089`.
The local-only HTML/API includes all 16 source sheets and original row positions.
See docs/04-d3-group/national-catalog-v022.md for verification and scope.
