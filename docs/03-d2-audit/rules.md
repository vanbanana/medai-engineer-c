# 审核规则 DSL 与发布流程
## 现有实现
config/rules.yaml（demo-v2）包含 30 条显式 synthetic 的通用数据质量检查。通过 yaml.KnownFields 和 expr.AsBool 在 Load 时编译。证据表达式独立运行，返回真实输入行坐标，兼容 detailId 列表；规则命中带 ruleId/version、条件、basis、level 和建议。加载失败不覆盖旧快照；启停、scope 基础过滤已实现。
示例：
```yaml
id: DEMO-005
name: 数量为零
level: yellow
category: 演示数据质控
basis: SYNTHETIC-DATA-QUALITY-v1（非医保政策）
scope: ""
when: any(details, #.qty == 0)
evidence: map(filter(details, #.qty == 0), #.rowIndex)
message: 人工核对数量
version: 2
enabled: true
```
注意：教师示例的 filter/groupBy 链式写法不是直接保障 expr 可编译的真实语法；需使用当前依赖的表达式语法并测试。30 条合成检查并非 30 条正式医保政策，不能以此替代官方条款。

## 拟发布控制
DRAFT → VALIDATED → REVIEWED → ACTIVE → RETIRED；ACTIVE 不可修改，只可发布新版本。初始化包强校验 ID 唯一、范围枚举、版本、basis、有效日期、阈值来源、表达式长度、证据类型与执行预算。禁止用户注入函数、网络/文件访问或任意代码。表达式为受限声明式逻辑，不能作为程序运行环境。对 AST 和列表大小设上限，避免昂贵嵌套；运行失败应返回明确业务异常，不把异常当作未命中。灰度以已授权的院区/科室/规则版本确定性路由，记录快照。
每次变更执行：schema校验、编译、正反例、历史回归、差异报告、人工审批、原子切换。旧版本保留，允许回滚指针；正在处理的批次固定版本。规则生效时间与业务日期不能混淆。差异必须能定位新增/删除/等级/证据变化。

## 证据与可解释性
明细 ID 缺失或重复时，demo-v2 使用原始快照的零基行坐标；保留原业务 ID 仅作兼容。记录级问题使用明确字段路径。结构化条件应注明比较值（脱敏后）、阈值来源及关联行；避免消息模板含原始个人信息。证据必须在相同 snapshot/revision 上重新查验。禁止根据 AI 建议自动判定拒付。
## 测试
每规则正例、反例、边界、缺值、重复ID、禁用、跨scope、日期边界、错误配置；每次规则发布跑真实授权数据的独立人工评审。记录 false positive/false negative 与样本口径。

## 版本注册表保留历史，激活与编译分离（v0.4）
代码位置：`backend/internal/d2audit/versions.go`、`engine.go`。范围仅合成数据和进程内存；不依赖生产数据库。

```mermaid
flowchart LR
    YAML[合成 YAML] --> Stage[Stage 编译与 SHA256]
    Stage --> Valid{版本是否已存在}
    Valid -->|相同摘要| Registry[不可变快照表]
    Valid -->|不同摘要| Reject[冲突]
    Valid -->|新版本| Registry
    Registry --> Activate[Activate 校验预期活动版本]
    Activate --> Active[原子活动指针]
    Registry --> Pinned[CheckVersion 固定历史版本]
    Active --> Check[Check]
```

| 操作 | 成功结果 | 失败边界 |
|---|---|---|
| Stage | 返回版本、原始字节 SHA256、规则数量、是否活动 | 非合成、格式/编译错误、同版本不同字节 |
| Activate | 原子切换历史或新快照 | 预期活动版本不同、找不到版本 |
| Versions | 按版本字符串排序的元数据 | 进程重启后历史消失 |
| CheckVersion | 固定历史快照的审核结果 | 找不到版本；规则执行错误 |
| Load | 保留启动 API，先 Stage 后 Activate | 与其他切换竞争时返回冲突 |

同一版本原始字节必须一致，连注释变更也要用新版本号；摘要用于证明内容一致，不代表政策有效或已审批。已编译快照不会随活动指针切换而改变。实际发布审批、持久化、有效期和灰度不在本次实现内；生产必须引入单调发布修订号，避免版本切换后又切回造成的 ABA 问题。

验收以 `TestVersionRegistry` 为源：版本不可覆写、重复载入、预期版本冲突、历史读取、切换回滚、找不到版本、并发历史读取。未测真实政策正确性。
