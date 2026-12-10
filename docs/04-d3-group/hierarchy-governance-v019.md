# D3 持久版本审批、回滚及 QA04 版本重算 v0.19

PostgreSQL 16.16 实际迁移 `004_hierarchy_governance.sql`：版本包原始字节与 SHA256、提交者不可覆盖；活动版本和单调 generation、审批审计同一事务。审批必须由有权且不同提交者的身份执行，X-Confirm: 1；请求 ID 同内容回放原结果，异内容冲突；旧 generation CAS 拒绝，A→B→A 不会误认为仍在旧 generation。历史包保留，不覆盖或删除。
本地全局合成 pack，尚非真实地区/生效日期或地方医保审批。

## 本地接口
- POST /demo/group/versions：原始合成 hierarchy JSON；返回版本、原始字节SHA、提交者。
- GET /demo/group/versions：活动版本、generation、包列表。
- POST /demo/group/versions/activate：version、requestId、expectedGeneration、reason；二次确认、独立 reviewer；回滚仍需审批和 CAS。
- POST /demo/group/version-calc：version 可空（活动版），case；固定历史或活动包真实重算。
- POST /demo/group/compare：fromVersion/toVersion/case；真实两版输出、支付/盈亏差值、代码与状态变化、各自完整命中轨迹。
- GET /demo/group/compare-view?fromVersion=...&toVersion=...：服务器生成的本地诊断 HTML，固定合成病例，使用同一实际比较器，不替代 A 生产 UI。

主服务可选 `DEMO_HIERARCHY_DSN`，严格回环 + 显式课堂假身份 `X-Demo-Role: author` 或 `reviewer`。不是生产鉴权；没有本地PG配置/真实B身份集成不能宣称生产发布。
```sh
export PG_BIN=/path/to/pg16/bin PG_SHARE=/path/to/pg16/share
cd backend
./sql/verify-hierarchy.sh
```
实际独立临时库：两版本、age17/DEMO-DX/STAY1、费用20000分；旧100000分、新200000分，差100000分，分组DEMO-Y不变；已回滚活动v1、generation3，三审计行。相同审批重放不产生第四行，过期CAS与版本内容冲突拒绝。重启后状态及审计一致。真实HTTP HTML 保存 `docs/evidence/v019-compare.html`，来自测试实际响应，非概念图。
正式真实规则、B权限、区域与版本生效日、A正式接入仍待联调；100000→200000只是本地合成费率变化，不能当医保结算。
