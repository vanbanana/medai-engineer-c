# 审核工单、批量与申诉数据层（工单领域原型已实现，其他待实现）
## 状态机
NEW（待处理）→ CONFIRMED（人工确认）或 FALSE_POSITIVE（人工判误报）。允许授权监督者 REOPEN 并填写理由；终态不可覆盖历史动作。反馈不直接修改规则，更不修改病历或结算。每次 transition 必须检查授权作用域、expectedRevision，事务写 state 和 append-only event；并发冲突返回 30002。事件含 actor、UTC、reason、before/after、traceId、规则/病例版本。
幂等键建议 caseRef + snapshotRevision + ruleId + ruleVersion + evidence fingerprint。重复审核不制造新工单；版本变更独立记录并可比较。
## 批量
Job: QUEUED→RUNNING→SUCCEEDED/PARTIAL/FAILED/CANCELLED。锁定病例集合与规则版本，按有界并发处理，单例错误记录分类和可重试性；事务按单个病例提交。支持取消，保留已完成结果。统计 processed/succeeded/failed/skipped、耗时、版本。批量超过约定页数异步，禁止请求同步阻塞十分钟。通知/科室推送属于团队评审，不自动对外发消息。
## 申诉
只聚合已授权拒付条目和确认事实，证据模型（sourceId, revision, field, start/end, excerptHash, policyRef）。C 不生成法律或政策结论；D 通过契约生成草稿，缺依据标待补充。核对引用与病例快照，人工编辑/确认，水印和导出由 A/B 联调。提交外部系统禁止自动化。
## 验收矩阵
并发两人确认→仅一方成功；同幂等键重试→无新增事件；跨院区拒绝；证据失效→提示重新读取；批量中断→可恢复且版本一致；无证据申诉→拒绝生成确定性结论；反馈审计可查询。

## 实现边界（v0.3 候选）
`WorkService` 接收可信授权适配器提供的 Actor，而非 HTTP 请求体；`WorkRepository` 将事务语义隔离。内存实现以互斥锁保证状态、事件和请求重放原子一致，不能代替 B 的持久化事务。以院区、病例与快照版本、规则包/规则版本、排序后的证据 ID 计算确定性工单键；相同请求精确重放返回首次结果，变更载荷或并发陈旧版本返回冲突；监督者可重开。输入 Result/Hit 必须出自服务内部可信审核流程，不能由客户端直接提供。正式接入还需由授权适配器验证病例访问权限以及本地持久化侧的唯一约束、事务、重启恢复。

## 工单状态和重放顺序（v0.3 源码）
```mermaid
stateDiagram-v2
    [*] --> NEW : Create
    NEW --> CONFIRMED : 人工确认
    NEW --> FALSE_POSITIVE : 人工判误报
    CONFIRMED --> NEW : 监督者重开
    FALSE_POSITIVE --> NEW : 监督者重开
```

```mermaid
sequenceDiagram
    participant Adapter as 可信授权适配器（待联调）
    participant Service as WorkService
    participant Repo as MemoryWorkRepository
    Adapter->>Service: Review(Actor, Review)
    Service->>Repo: Transition(actor, request, UTC)
    Repo->>Repo: 锁内校验作用域
    alt 精确幂等重放
        Repo-->>Service: 首次结果
    else 新请求
        Repo->>Repo: 校验 revision 与状态
        Repo->>Repo: 写状态、事件、重放记录
        Repo-->>Service: 新修订工单
    end
    Service-->>Adapter: WorkOrder 或领域错误
```

| 证据 | 验收状态 |
|---|---|
| 新建去重、确认、精确重放、重开、历史 | TestWorkLifecycle 通过 |
| 两人并发确认，恰一成功 | TestConcurrentReview 通过 |
| HTTP actor 来源、数据库跨进程事务、批量 | 未联调，不可上线 |
