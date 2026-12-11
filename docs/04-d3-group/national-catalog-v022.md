# v0.22 国家官方配置目录（只读学术参考）

v0.21 限定首序规则参考依旧保持，新增与其独立的完整原表目录。
不是全功能临床分组器，不执行 DSL，不按支付金额选择路径。

## 可运行
```sh
cd backend
go run ./cmd/official-catalog -port 18089
```
打开 http://127.0.0.1:18089/catalog 。本机回环，GET-only；
左栏可切换 DRG 6 / DIP 10 个表，右侧精确查询及分页，保留源表行号、
原件 SHA、物理行/非空行计数和原始列。API:
`GET /api/catalog?mode=DRG&sheet=集合&q=G43.000&offset=0&limit=1`。
查询范围是单一表；严格整格或竖线分隔 token，不执行 +、范围、
通配符、复合表达式，不自动填补前缀或大小写。数字保持 JSON 数字，
不擅自恢复 Excel 显示格式中的尾零。null、空格和字符串区分；
空白行不作为结果但原行号和工作表物理范围保留。空结果不是临床
排除结论。每页 1–100；重复/非法参数 400；非 GET 405。
不提供临床分类结果，paymentCents null、clinicalValidated false。

## 来源和可复核
国家医保局 2026-09-09发布、09-12更正，原件 SHA 见 v0.21。
用原始工作簿通过 SHA/ZIP CRC，逐格导入；开发时依赖 openpyxl 3.1.5。
```sh
python tools/official/import_catalog.py DRG.xlsx DIP.xlsx /tmp/catalog.json.gz
cmp /tmp/catalog.json.gz backend/config/nhsa-catalog-v3.json.gz
python tools/official/verify_catalog.py /tmp/http.json /tmp/view.html
cmp /tmp/http.json docs/evidence/v022-catalog-http.json
cmp /tmp/view.html docs/evidence/v022-catalog.html
```
归档 gzip SHA256 2e843d0c1625c6791ffafb31ea65c2259ae9a02a98813b9fbef7478b7b245f29。
原件/导入记录需要完全重抽取 cmp；运行时 SHA 字段是来源标记，不是签名。

实际非空 151411 行（含表头），DRG 137234、DIP 14177；物理行
151420，DIP 并项表尾 9 空行（1728–1736）。独立审查逐格确认
576429 字符串、24875 null、6688 整数、25 浮点，未把空格和
null 合并。冻结实测 G43.000 集合 r1499、r7564，每页1条；
AA19 DRG r3，A01.0 DIP 基础 r3、先期 37.5100x001 r5；
缺末位和大写 X 均为零行。Go 真实 HTTP 与 HTML 回归通过。
未能启动浏览器截图（本环境无完整 Chromium，下载拒绝），
附实际服务器响应 HTML 及由真实 JSON 生成的数据图，不冒充截图。

本目录解决国家规则资料可查询、可核验交付问题，不替代地方有效版本、
权重/点数、官方病例独立分组结果或独立真人标签。固定24/26进度不变；
课程替代QA两链继续可运行。
