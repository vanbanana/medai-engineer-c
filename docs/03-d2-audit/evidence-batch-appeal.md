# D2 证据、批量与申诉数据合同（v0.5）

作用域：`backend/internal/d2audit/{engine,evidence,batch,appeal,workorder}.go`。已实现并通过合成测试。真实平台访问、拒付条目的授权联系、任务持久化仍需 B/D 联调。

## 输入快照保留行坐标

旧证据 DSL 返回业务 ID；缺失或重复时，不能知道具体是哪行。新 pack `demo-v2` 用内部生成的零基 `rowIndex`，不修改调用者原始数据。旧 pack 字节保存在 `config/history/demo-v1.yaml`，兼容唯一非空 ID，遇模糊 ID 明确失败，不能按猜测选行。

| 字段 | 权威含义 |
|---|---|
| evidenceRows | 快照内零基明细索引，去重 |
| evidenceFields | 受限记录级字段路径，例如 current.diagCodes |
| detailIds | 原业务 ID 兼容字段，不能作为唯一键；工单存储可能排序 |
| snapshotSha256 | Go JSON 编码的完整 Case 摘要；非匿名化或源系统签名 |

同一个快照版本必须对应同一输入。生产适配器须在数据库保证 caseRef + revision 不可被替换；不能只靠调用者承诺。

## 批量固定版本，不随发布切换

```mermaid
flowchart TD
  A[可信来源获取病例集合] --> B[校验 scope 和重复引用]
  B --> C[固定已注册规则快照]
  C --> D[最多 16 个 worker]
  D --> E[按输入顺序保存 outcome]
  E --> F[汇总成功失败跳过]
```

`Engine.Batch` 是同步领域函数，每次最多 10,000 病例，调用者传 1–16 worker。未授权范围整批拒绝，重复 caseRef + revision 拒绝；单例执行错误记录失败，不输出可能含个人信息的底层错误。取消不再排新任务，已完成结果保留；执行中的单例可能仍完成。计数 invariant：processed = succeeded + failed，processed + skipped = len(items)。

| 测试 | 结果 |
|---|---|
| TestBatch | 部分失败、输入顺序、已取消、跨 scope 拒绝 |
| BenchmarkSyntheticBatch10000 | 单次 10,000 个单明细合成病例，4 worker，110.10ms |
| 正式性能 P95、真实 10k、数据库 I/O | 未验收 |

该基准仅内存计算，不包括数据库、工单写入、网络，不能宣称老师的生产指标已满足。异步 Job 接口、队列、断点恢复和事务仍待实现。

## 申诉只聚合已确认事实

```mermaid
sequenceDiagram
    participant B as 可信授权适配器（待联调）
    participant S as AppealService
    participant R as WorkReader
    participant E as Engine
    B->>S: 授权快照和拒付/工单引用
    S->>R: Get(actor, orderID)
    R-->>S: 工单及 revision
    S->>E: CheckVersion(pack, snapshot)
    E-->>S: 重算命中
    S->>S: 校验确认状态、摘要、证据坐标
    S-->>B: 合成标记与证据引用，不含申诉正文
```

当前接口只组装数据，必须由可信适配器确认拒付条目属于该病例。未确认、范围错误、版本/摘要不同或缺可靠证据时拒绝；没有生成申诉结论或提交外部系统。D 的文字生成和人工确认属于下一步。实际历史快照的持久化、敏感字段最小化、证据 hash 和授权关系审计仍待联调。
