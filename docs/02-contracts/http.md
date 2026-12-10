# HTTP 契约（演示实现 vs 待评审）
当前仅 demo 绑定回环地址，生产须经过 B 网关、授权与审计；禁止直接公开。
统一响应 {code,message,data,traceId,costMs}，traceId 从 X-Trace-Id 接入或生成；失败 data=null，消息面向用户，内部错误不外泄。
当前实现：GET /healthz、GET /api/v1/audit/rules、POST /api/v1/audit/check、POST /api/v1/group/calc、POST /demo/quality。请求体上限1MiB，拒绝未知 JSON 字段或尾随内容。详实示例在 README。
## 合同表
| 路由 | 状态 | 请求/响应要点 |
|---|---|---|
| POST /api/v1/audit/check | 演示 | current/details/scope → pack version/synthetic/hits；失败 10002（应细分运行错误） |
| GET /api/v1/audit/rules | 演示 | 规则列表；正式需分页、范围与读权限 |
| PUT /api/v1/audit/rules/{id} | 待确认 | 新版表达式、basis、version、二次确认；冲突 30002/30003 |
| POST /api/v1/audit/appeals | 待实现 | review ticket + evidence refs；D 草稿引用，人工审批 |
| POST /api/v1/group/calc | 演示 | mode, primaryDiagnosis, primaryOperation, secondaryDiagnoses, costCents, stayDays, age → matched/unclassified + version/path |
| GET /api/v1/group/analysis | 待实现 | 院区/科室/时间/版本过滤、分页、白名单排序；数据来源日期 |
| POST /api/v1/coding/suggest | 待实现 | patientRef + scope，经 B/D 代理；返回证据/引用/免责/模型及prompt版本 |
| POST /api/v1/coding/adopt | 领域已实现 | requestId, choice, reason；必须 X-Ai-Confirm:1，actor 从认证上下文，不信任客户端 |
| /demo/quality | 演示专用 | 合成 record 字段校验；正式 URL 由 B/C/A 评审 |

## 错误语义
10001缺字段、10002格式错误、10003枚举非法；20001未认证、20003无权限、20004行级越权；30001数据不存在、30002状态冲突、30003重复提交；50001 AI不可用、50003输出校验失败；90001内部异常、90002限流。HTTP与业务码双层映射需 B 冻结。置信度、evidence start/end 的字符单位、SSE、AI任务参数归 D/B，C 不重定义。

## 幂等与兼容
写命令应带业务幂等键、预期 revision；同键同内容返回原结果，异内容冲突。不能重试人工操作而产生两条审计。列表排序 白名单，pageSize≤200；导出异步。新增字段可选、保留原语义，破坏性更改升级版本并提供迁移和 Mock。当前不少合同字段仍是草案，未修改共享 contracts。

## v0.8 独立演示分层接口
POST /demo/group/v2, body {version?: string, case: Case}. 底层为经过校验的合成 HierarchyRegistry；省略版本读活动快照。请求结构非法400，版本无法计算422，未配置503；无分组为200 unclassified+reason。v1 原合同未改；此接口仅本地诊断，不是B共享生产合同，无真实患者输入。

v0.14: 见 [八路由联调交接](route-integration-v014.md)；五条有实际本地业务（adopt 需注入可信身份），三条明确 unavailable，不作虚假成功。
