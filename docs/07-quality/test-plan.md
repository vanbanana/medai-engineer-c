# 测试、评测及质量门
实际 v0.1：Go 1.23.12 Linux amd64；go vet 与 go test -race -cover 已通过。核心语句覆盖率 D2 84.6%、D3 84.5%、D4 88.0%，HTTP 73.6%；不是分支覆盖率，不能替代任务书≥80%核心分支覆盖要求。30合成规则各正例 + 同一健康基线反例；分组3合成组；真实回环HTTP请求验证。详见 test-results.txt。
## 矩阵
| ID | 场景 | 当前/下一步 |
|---|---|---|
| QA-R01 | 30规则正反 | 已通过；补每规则边界/缺值/证据 |
| QA-R02 | 编译失败不覆盖已发布快照 | 已通过；并发切换及历史回滚待测 |
| QA-R03 | 禁用/不同scope | 已通过；正式scope身份与多租户待测 |
| QA-G01 | NONE/CC/MCC/DIP 合成结果、6阶段路径 | 已通过；真实表、多优先级、异常/排除待测 |
| QA-G02 | 无规则→unclassified；费用溢出/取整 | 前者已测；追加边界性质测试与官方口径 |
| QA-C01 | 未确认、重复决定、UTC时间 | 已测内存；正式事务/幂等/授权待测 |
| QA-H01 | HTTP 正常/畸形/追踪 | 已测；401/403/404、超时、限流、错误分类待测 |
| QA-D01 | 模型超时/拒答/幻觉引用/证据无效 | 待D/B契约和替身测试 |
| QA-A01 | 统计字段、分母零、范围、下钻核对 | 待实现 |
## 性能协议
测实际单病例审核 HTTP P95（冷/热、样本大小/并发、数据源延迟均记录）；1万病例跑批固定版本、输出完成/失败、CPU/MEM/数据层负载与耗时。现有纯内存单病例基准约10µs/次只用于回归，不能证明业务P95或1万例真实批处理。
真实效果：冻结与训练无关的独立 gold 数据、明确规则来源、人工复核；official group agreement=一致/全部适用样本，无法分组与资料缺失明确列出。误报率用已人工标记结果并说明定义、样本量。当前无正式数据，指标 N/A；禁止以 demo 或自生成答案作为金标。
发布门：代码编译、单测/竞态/接口、配置校验、文档更新、真实命令记录、包解压复验。只有真通过才能打勾。

v0.21 QA-G03/QA-R04: real source row transcription and import parity
plus independent synthetic rule-label fixture, actual Go execution.
QA-G03 15/15 scoped configuration references (not clinical grouping);
QA-R04 300 synthetic case-rule pairs with independently frozen labels.
Formal clinical and regional acceptance remain unknown.
