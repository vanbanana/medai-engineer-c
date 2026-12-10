# 架构决策索引
- [ADR-001](../ADR-001.md)：领域与运行时边界，保留原始记录。
- ADR-002：规则和分组使用不可变配置快照。原子加载避免部分更新；代价是需要独立历史版本存储与批次版本绑定。
- ADR-003：金额固定整数分，权重精度明确配置。避免浮点误差；真实舍入方式必须业务评审。
- ADR-004：演示启动器与正式业务装配分离。可提前测试，不越权修改 B；代价是必须验证 Gin/权限/数据库联调。
- ADR-005：合成规则包显式标记，拒绝未经验证的正式包。课程可复现，真实准确率不得推定。
- ADR-006：AI 仅端口，C 不训练/调用未经批准模型，不把建议变成确定业务结论。
后续每有不可逆或跨域决定，新增独立 ADR（背景、选择、替代方案、代价、验证、回滚、状态），不覆写旧决定。

## ADR — remediation local reference (v0.10)
Store is in-memory; lock serializes state and audit history with CAS revision; distinct reviewer from submitter, mandatory evidence reference, no terminal mutation. Production B service must enforce tenant/actor authorization and transactional persistence; evidence references must be resolved by authorized B read interface. No clinical writeback.

## ADR — coding decision local reference v0.11
Simple in-memory maps keyed by trusted tenant and suggestion ID. Immutable upstream suggestion, decision actor sourced by trusted adapter and explicit confirmation. Equal replay returns existing decision. No real access control or automatic writeback; B/D own respective authorization and response contracts.

## ADR — PostgreSQL local reference v0.12
Standalone two-table migration and a single transaction function, not a new app framework. Tenant + defect ID primary key, row lock, revision CAS, request uniqueness, database constraint rollback. Test-owned isolated loopback PG16 with randomized SCRAM password, no real patient data. B integration still owns auth and production migration policy.

## ADR — remediation HTTP / v0.13
Use database/sql and one pinned PostgreSQL driver, no extra framework. Inject identity resolver from host, do not accept user-controlled identity or expose DB messages; reference route independent of production auth. Actual HTTP server used in integration test, fresh PG16 and restart. No new medical writeback.
