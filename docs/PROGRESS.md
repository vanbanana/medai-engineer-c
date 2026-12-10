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
