# 领域模型与不变量
当前代码结构是最小可运行的合成样本，不等同于完整数据库模型。

| 实体/值对象 | 关键字段 | 约束 |
|---|---|---|
| CaseSnapshot | caseRef, revision, hospitalId, deptId, admit/discharge, age, sex, dx, operations | 脱敏引用、不可变、快照时间/字典版本；年龄/日期数据错误不得当作正常 |
| ChargeDetail | detailId, itemCode, name, type, qty, amount, serviceDate, repeatable | ID唯一；金额int64分；来源可追溯；缺ID时用输入行序号标识，不伪造业务ID |
| RuleDefinition | ruleId, version, packVersion, basis, severity, expression, evidence selector, scope | 引用来源与生效期；条件必须bool；禁用不执行 |
| AuditHit | snapshotRef, ruleId/version, condition, evidence refs, basis, severity | 只表示疑点；不能自动拒付或修改记录 |
| ReviewTicket | ticketId, hitId, state, revision, actor, timestamps, feedbackReason | 人工确认；并发 CAS；状态变更审计事件 |
| GroupInput | diagnosis, operation, secondary codes, cost, age, discharge, mode | 编码合法性由权威字典校验；无匹配明确返回，不猜组 |
| GroupDecision | packVersion, groupCode, weight/points, estimate, path, snapshotRef | 可重复计算；步步有来源行；估算不是正式结算 |
| Defect | caseRef, field, severity, ruleVersion, evidence, status | 不改病历；修正后重新审核 |
| CodingDecision | requestId, caseRef, choice, actor, reason, model/promptVersion, evidence, costMs | 人工确认且唯一；不得自动写回；不能用自填身份冒充授权用户 |

统一时间：业务日期 YYYY-MM-DD（按院区时区）；事件 ISO 8601 UTC，展示转换归 A；钱 int64 分；权重千分制仅为当前演示，正式精度需与 B 评审。禁止 float 金额。空值与缺失要分别定义，不能将未知年龄默认作 0 后自动匹配。所有 API JSON 使用 camelCase。
