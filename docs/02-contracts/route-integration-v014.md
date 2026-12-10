# C 联调交接（v0.14，供 A/B/D）

依据原任务书 §3.7/§8，八条正式路径均有本地处理入口；不是八条已正式验收。A 可按 `backend/contracts/openapi.local.json` 对接本地 demo。B 完成共享网关、JWT/患者权限、生产服务装配；D 提供 A2/A6 受信模型响应。禁止把客户端传入 actor 作为身份。

| 路由 | 当前实际状态 | 下一步/责任 |
|---|---|---|
| POST audit/check | 合成规则运行 | B 数据源、C 真实规则与性能 |
| GET audit/rules | 合成规则列表 | B 权限、分页与真实规则 |
| PUT audit/rules/{id} | 503/90001，拒绝未审批写入 | B/C 授权、二次确认、版本事务 |
| POST audit/appeals | 503/90001，未接编排 | B/D A6、C 工作单证据 |
| POST group/calc | 旧版合成计算 | C 接分层版本与真实分组 |
| GET group/analysis | 三例合成内存聚合、分区/科室查询 | C ClickHouse 24.8 与 B 宽表 |
| POST coding/suggest | 503/50001，未接 D，不造建议 | B/D A2 |
| POST coding/adopt | 注入受信身份才可确认/决策；默认 demo 503 | B 身份与授权、C 持久化 |

分析黄金：demo/v1 三例、两组、费用13000分、CMI8/5、时间1、费用7/6。空/未配置不造数据；精确分数 JSON 字符串是**本地约定**，生产小数格式由 B/C 确定。未实现分页、生产时间/院区授权或 ClickHouse。现仅汇总无明细列表。所有患者均合成。

统一 envelope camelCase；金额 int64 分，时间 ISO8601。原任务书 page/pageSize 20 默认/200 上限、未登录20001/过期20002/禁止20003/跨域20004、缺参10001/格式10002/枚举10003、未找到30001/状态30002/重复30003、模型50001/拒答无检索50002/结构50003/配额50004、内部90001；当前未接 B/D 的业务码与 HTTP 映射不冒充最终共享合同。主控 MED-AI-PJ-001 尚未提供。OpenAPI 是可导入路由清单及**示例**，非完整生产 schema。

执行 `cd backend && go run ./cmd/demo`，访问 `curl 'http://127.0.0.1:8081/api/v1/group/analysis?region=demo&version=v1'`；其它未接服务如上明确返回 503。真实测试 `go test ./internal/cintegration -run TestContractRoutes` 使用 httptest.NewServer 实际 HTTP 往返，固定黄金、未认证、未确认、伪造 actor、冲突、重放等。生产身份不由测试专用请求头模拟。
