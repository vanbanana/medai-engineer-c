# 数据、持久化及配置版本
本仓无正式数据库 DDL，B 拥有迁移和基础设施。以下是 C 提议，不执行跨域改表。
## 业务读视图
建议 v_case_snapshot、v_charge_detail、v_coding_text、v_group_source；由 B 提供字段字典、唯一键、revision、院区/科室、快照时间、脱敏引用。只读账号，不直接读取不必要原始身份字段；异步任务以快照版本可重算。
## 写模型草案
audit_hit（eventId, caseRef, caseVersion, rulePackVersion, ruleId, severity, evidenceRefs, traceId）；review_ticket（state, rev, assignee, timestamps）；review_event（append-only）；group_result（caseVersion, groupPack, path, estimate, sourceHash）；coding_decision（requestId, suggestionId, actor, reason, choice, modelVersion, promptVersion, costMs, createdAt）；qc_defect（fieldPath, status, evidenceRefs, rev）。
建议唯一索引对应业务键而非显示名；查询索引 hospitalId/deptId/time/state；审计 append-only，保留周期由院方批准。事件与状态同事务，外部分析写通过 outbox 可靠异步；失败重试需唯一事件ID。
## 版本发布
配置包必须包含 manifest（版本、来源、地区、有效期、schema版本、SHA256、批准人、发布时间、变更说明）。完整校验+回归→暂存→人工批准→原子切换。旧版可回滚/replay，不能覆盖。实际业务版本不可由未经授权的 demo 配置替换。
备份分为业务DB、配置包、审计事件；恢复后核对计数、摘要与版本；演示源不含患者。当前实现是内存状态，重启会清除 demo 决策；禁止把它当正式持久化。
