# 固定任务进度
依据 docs/00-governance/requirements.md 的13项原始需求，完整验收目前0/13（0%），剩余100%。D2、D3、D4及QA多项已有部分实现，必须按原列的真实数据、持久化、联调、正式指标与证据全部满足才计入；不能把合成测试当最终验收。v0.6候选：新增D3分层规则与独立DIP路径，测试通过（仍未完成正式验收）。
v0.7: 0/13 complete, remaining 100%; D3-04 has in-memory validated immutable version/CAS rollback prototype. Official and local rule sources, signed approvals, durable history, UI integration and independent comparison still unresolved.
v0.8: 0/13 complete, remaining 100%; C-D3-01/02/04 and C-QA-04 have tested local hierarchy route, version and output evidence but official configuration, local policy, clinical gold labels and shared integration remain unresolved.
v0.9: 0/13完整验收，剩余100%；C-D3-03 本地领域聚合及可追踪明细已实测，ClickHouse/B供数仍待联调。
v0.10: 0/13完整验收；D4整改状态机、CAS与独立复核本地原型。原任务书第9节③确有地方方案缺失情况下的「可配置」兜底；仍需确认采用该验收口径，未改13项分母或声称准确率。
v0.11: 0/13完整验收，D4本地编码决策来源绑定、院区范围和重放；真实B/D身份、建议响应及事务仍待联调。
v0.12: 0/13完整验收；D4 PostgreSQL 16.16 真实本地事务与重启已验证，未接业务 API/ B 权限及生产数据。
v0.13: 0/13完整验收；真实HTTP→Go→PG16.16整改链路已通过，B生产权限、部署及其他正式任务待完成。

v0.14: 0/13 完整验收；八路由本地入口全部覆盖，三条外部依赖明确503；实际分析汇总与受信身份注入下编码人工决策。生产契约及真实数据仍待联调。

## 固定工程开发里程碑（2026-12-10 21:30）
和原13项正式验收分开。A=任务对应最小可运行核心逻辑或初步实测；B=本地完整关键链（指定引擎必须真实运行，模型代理允许明确的合成 Mock，不能以503冒充结果）。固定26，共13×2。每轮基于实际证据更新。

| ID | A | B | 当前证据 / 未完成 |
|---|---:|---:|---|
| C-D2-01 | 1 | 1 | 30条合成规则+HTTP |
| C-D2-02 | 1 | 1 | v0.17 PG16批量工作单、复核、科室查询真实HTTP与重启 |
| C-D2-03 | 1 | 1 | v0.18真实PG快照和确认工作单、历史规则重算、draft-only HTTP |
| C-D3-01 | 1 | 1 | 分层DRG/DIP、实际HTTP |
| C-D3-02 | 1 | 1 | 整数分估算/盈亏、实际HTTP |
| C-D3-03 | 1 | 1 | v0.16 真实ClickHouse24.8宽表、聚合和明细HTTP；B生产ETL待 |
| C-D3-04 | 1 | 0 | registry/CAS/回滚；持久审批、实际发布未接 |
| C-D4-01 | 1 | 1 | 质控整改、PG16 HTTP事务重启 |
| C-D4-02 | 1 | 1 | v0.15：合成建议代理→人工确认→决定重放；真实B/D、正式持久化待 |
| C-QA-01 | 1 | 0 | 规则分组回归；独立官方比对待 |
| C-QA-02 | 0 | 0 | 金标真实评测缺 |
| C-QA-03 | 1 | 1 | v0.17真实本地100单病例HTTP P95及万例PG批量门通过，生产SLA待 |
| C-QA-04 | 1 | 0 | 历史版本重算（100000→200000）；差异明细/A UI待 |

v0.14 独立核对基线 A12/B4=16/26（61.54%）。
v0.15 A12/B5=17/26（65.38%），剩9/26（34.62%）。原正式验收仍0/13；真实数据、正式权限、真实AI、持久化审计另验证。
v0.16 A12/B6=18/26（69.23%），剩8/26（30.77%）。真实 ClickHouse 24.8 本地合成聚合、下钻及持久化通过；正式0/13不变。
v0.17 A12/B8=20/26（76.92%），剩6/26（23.08%）；D2-02和QA03本地里程碑实测通过。原正式0/13。
v0.18 A12/B9=21/26（80.77%），剩5/26（19.23%）；D2-03本地可信证据与草稿闭环实际通过。原正式0/13。
