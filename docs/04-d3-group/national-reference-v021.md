# v0.21 国家 DRG/DIP 3.0 可配置参考核验

用户要求地方资料缺失时采用最优替代，不停开发。原任务书 §9③
允许“可配置”替代口径；采用国家医保局更正原件做来源可追踪的本地
参考工具。未宣称老师/小组已经批准正式替代验收。

- 来源：2026-09-09 [发布](https://www.nhsa.gov.cn/art/2026/9/9/art_14_22070.html)、
  2026-09-12 [更正](https://www.nhsa.gov.cn/art/2026/9/12/art_14_22123.html)。
  DRG 6 张，DIP 10 张，SHA 与物理行数写入配置。
- 导入工具 `tools/official/import_reference.py`（仅开发时依赖 openpyxl 3.1.5）
  验 SHA/ZIP，解析官方真实工作簿。DRG 从第一 MDC MDCA
  只编译排序连续的 5 条简单主手术集合规则及单一无条件 DRG 子组；
  遇到第一条复杂组合 AC1 就停止。DIP 先期前 10 条字面主手术
  规则，遇到非主操作或复杂条件即停止，绝不跳过高优先级规则。
  共 15 行，来源表/行/字段保留；不是完整官方分组算法。
- `internal/d3group/official` 纯 Go 只读参考模块，严格字面编码；
  不同模式不混用，未知/复杂/大小写错误返回 REVIEW_REQUIRED，
  不默认、不建议改变诊断、不执行复杂官方 DSL。
- 单独输出 REFERENCE_MATCH 而不是临床 matched；DIP 分类和序号
  不是正式组码或点数，权重、点数、支付金额全部 null，
  clinicalValidated 永远 false。原合成分组/HTTP 结算演示不变。
- 配置 SHA 字段不是签名；可信来源靠实际原件哈希和重抽取字节对比。
  不导入任意第三方配置，真实地方版仍需授权及审批。

## 复现
从本仓库根目录，使用原件 `DRG.xlsx`、`DIP.xlsx`：
```sh
python tools/official/import_reference.py DRG.xlsx DIP.xlsx | cmp - backend/config/nhsa-reference-v3.json
cd backend
go run ./cmd/official-reference -mode DRG -operation 33.6x00
go run ./cmd/official-reference -mode DIP -operation 33.6x00
go run ./cmd/official-reference -mode DIP -operation 39.6500
go test ./internal/d3group/official -v
```
实际 DRG AA19，MDC/ADRG/集合/DRG来源行 3/3/2/3；
DIP XQ 序号1，先期 r4；39.6500复杂操作要求 REVIEW_REQUIRED。
冻结独立15行、7个负例、配置冲突/来源拒绝测试通过。
下一轮可增加严格表驱动、可核验覆盖及只读演示；临床准确率仍空。
