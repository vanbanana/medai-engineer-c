# C 工程文档索引 v0.2
本目录是开发者和后续维护代理的工作知识库，不是课程宣传稿。代码为准；设计状态须标记 **已实现 / 设计待实现 / 需四方确认**。国家医保更正工作簿已核验并有受限参考工具；地方版和真实标注仍缺，业务演示为合成，不得做实际医保或临床决策。

| 文档 | 一次阅读要解决的问题 | 维护触发 |
|---|---|---|
| [需求追踪](00-governance/requirements.md) | 任务书逐项映射和验收边界 | 范围或功能变化 |
| [协作与开发规约](00-governance/workflow.md) | 文件归属、提交、版本、分支、交付节奏 | 团队政策 |
| [架构与依赖方向](01-architecture/system.md) | 领域服务、适配器、启动和部署边界 | 模块/依赖变化 |
| [领域模型与不变量](01-architecture/domain.md) | 实体、值对象、状态、时间和金额 | 数据语义变化 |
| [接口契约](02-contracts/http.md) | 现有接口、拟新增待评审接口、异常与幂等 | API 变更 |
| [规则 DSL](03-d2-audit/rules.md) | 编译、证据、版本、执行性能、发布 | DSL/规则更新 |
| [审核工单与申诉](03-d2-audit/workflow.md) | 状态机、批量任务、反馈、证据 | 工单/申诉变化 |
| [分组决策](04-d3-group/grouper.md) | 表驱动顺序、路径、无法分组、差异 | 分组策略更新 |
| [权重与分析](04-d3-group/analytics.md) | 估算与结算边界、口径、ClickHouse | 公式/指标变化 |
| [质控与编码](05-d4-coding/coding.md) | 规则与AI分离、人工确认、证据坐标 | 质控/AI契约 |
| [数据及版本治理](06-data/storage.md) | 数据视图、事务、持久化、规则版本 | 数据接口变化 |
| [安全与隐私](06-data/security.md) | 最小权限、脱敏、日志和防滥用 | 威胁或数据变化 |
| [测试与验收](07-quality/test-plan.md) | 测试矩阵、覆盖、性能与真实度 | 每次功能交付 |
| [运维与故障](08-operations/runbook.md) | 启动、可观测性、错误处理、回滚 | 部署/异常变化 |
| [跨团队联调](09-integration/handoff.md) | B/A/D 的依赖清单和待确认决策 | 每次评审 |
| [路线图及风险](09-integration/roadmap.md) | 可演示里程碑、风险和退出条件 | 每周 |
| [ADR 索引](10-decisions/index.md) | 为什么作出选择 | 架构决策 |
| [状态](STATUS.md) | 实际开发状态 | 每个版本 |
| [测试结果](test-results.txt) | 上一次真实测试结果 | 每次运行 |

- [2026-12-10 代码审查](07-quality/review-2026-12-10.md)

- [证据、批量和申诉](03-d2-audit/evidence-batch-appeal.md)

- [国家配置限定参考 v0.21](04-d3-group/national-reference-v021.md)
- [QA课程替代 v0.21](07-quality/alternative-qa-v021.md)

- [国家官方配置只读目录 v0.22](04-d3-group/national-catalog-v022.md)

- [真实地方参考配置 v0.23](04-d3-group/regional-reference-v023.md)
