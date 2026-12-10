# 病案质控与编码协作
当前 Quality() 仅检查诊断、出院小结缺失与年龄超出演示范围；非权威临床规范。正式质控分两层：结构化必填/一致性规则（C），语义疑点/建议（D）。任何缺陷均附 fieldPath、severity、ruleVersion、evidence；整改流程 OPEN→IN_REVIEW→RESOLVED 或 DISMISSED，复核后再关闭。只记录整改，不改原文。
## AI 代理
C 通过 B 约定的只读视图获得脱敏病例，裁剪最小字段；由授权的 B/D 接口返回 task coding_suggest。AIClient 是领域端口，不在 C 写 Prompt/训练模型。D 负责真实引用、evidence 位置与 notice；C 校验请求关联、响应结构和证据引用版本，不把候选转换为确定诊断。
超时/降级/拒答/校验失败各自明确展示。AI不可用时规则审核与质控仍可运行。结果不得自动落入最终编码或支付表。
## 采纳/驳回
现有 Service.Adopt 支持确认、必填检查、UTC时间、Repository 抽象和 demo 内存去重；不具备实际鉴权/持久化。正式流程：从受信认证上下文取 actor（不接受客户端自报）；请求 X-Ai-Confirm:1、requestId、choice、reason、suggestionId、expectedRevision；读取已保存建议并验证同院区、患者、建议版本，不能由用户随意伪造 model/promptVersion。事务写入 decision 与审计，幂等同内容返回原决定。只有明确操作才记录采纳，不自动改 HIS/病历。
## 失败检验
拒答不显示空白成功；模型缺字段→50003；用户未确认→20003/403（契约冻结后）；建议过期→30002；重复同键→幂等；跨院区→20004；错误证据坐标→拒绝；日志不含原始文本。

## v0.10 本地整改参考实现
状态与审计事件同锁提交，缺陷号唯一，修订号 CAS 拒绝过期请求。OPEN→IN_REVIEW→RESOLVED/DISMISSED；提交者不得自行复核；关闭状态不可覆盖，需另建缺陷。转移必须附理由与证据引用，历史读取返回副本。演示 actor 不是认证身份，无实际 B 授权、持久化或临床数据，不自动修改原记录。

## v0.11 本地编码决定
CodingProxy 仅供内部 B/D 适配参考，Principal 由可信接入方传入（目前无真实认证）。按 tenant+suggestionId 保存不可变建议，决定只接受 suggestionId、choice、reason 与显式确认；患者、模型、提示版本来自已保存建议，actor 来自 Principal；同内容重放保留原时间，冲突拒绝。未实现独立 requestId/expectedRevision、实际患者级权限、D 请求响应关联与真实持久事务。旧 Service.Adopt 无外部 HTTP 路由，仅留演示兼容。无真实模型或编码建议，不修改 HIS。

## v0.12 PostgreSQL 16 持久整改参考
执行 backend/sql/001_remediation.sql（独立本地演示数据库）。复合主键 tenant/id、按行锁定、修订 CAS、独立复核、同请求幂等重放，状态与审计同事务；审计约束失败回滚。测试用两院区相同 ID，A 由 OPEN→IN_REVIEW→RESOLVED rev3，B 保持 OPEN rev1，准确两条审计；重启后检查。真实 PG16.16 运行，初始 OPEN 为合成种子，并未实现生产创建事件/真实认证、患者权限或 B/D 共享事务。无病历写回。

## v0.13 Go HTTP + PostgreSQL
独立 RemediationHTTP 使用 database/sql/lib/pq 和真实 v0.12 事务函数。GET/POST /demo/remediation/{id}；请求体不允许指定 actor/tenant，身份由调用方注入 PrincipalResolver；测试仅使用固定合成凭据，非 B 认证。状态：401 未认证、400 非法JSON、409业务冲突、503存储失败，GET按院区过滤、返回状态与版本。真实回环HTTP从空库执行提交/重放/独立复核、B保持版本1，库重启后A版本3与两条审计持久。尚未接主demo入口、生产JWT/RBAC、病例级权限、创建审计或真实医院数据。
