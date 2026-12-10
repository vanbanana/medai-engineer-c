# D4 编码工作台本地闭环 v0.15
默认主服务没有 B/D，suggest 仍返回503。课堂演示显式启动：
```sh
cd backend
DEMO_CODING_MOCK=1 go run ./cmd/demo
curl -s -H 'Content-Type: application/json' -d '{"requestId":"demo-1","patientRef":"synthetic-patient-1"}' http://127.0.0.1:8081/api/v1/coding/suggest
curl -s -H 'Content-Type: application/json' -H 'X-Ai-Confirm: 1' -d '{"suggestionId":"demo-1","choice":"ADOPT","reason":"classroom confirmation"}' http://127.0.0.1:8081/api/v1/coding/adopt
```
仅回环 IP；固定本地 demo 身份，不是认证。仅接受 synthetic- 前缀、返回标记 DEMO-NOT-A-CLINICAL-CODE；不会读/写病案、不能用于临床。无需模型训练、无需API费用。

真实B/D适配边界 SuggestionProvider：身份从 B resolver，提供者负责患者引用授权与证据验证；响应ID、患者引用、模型/提示版本、证据均核验。未确认400，陌生建议404，跨域403，服务不可用503，响应不匹配502/50003，异内容同身份409；同一采纳重放不创建新决定。当前决策仅内存，正式PG持久化、患者级真实权限和模型输出真实性仍待联调。实际 demo 输出 docs/evidence/v015-coding-http.json 及 TestCodingSuggestVertical。
