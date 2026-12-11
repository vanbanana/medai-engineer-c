# 公开地方参考配置（v0.23）
以已知组码查询本地公开表，不负责将患者自动归组；不用于临床、医保结算或真实费用预测。福州市2025年DRG 2.0（榕医保文〔2025〕23号）839条，774权重、50据实支付、15按床日付费；65基层、35疑难、739常规。来源 [政策](https://ybj.fuzhou.gov.cn/zwgk/zfxxgk/gkml/zcwj/202506/t20250606_5030040.htm) / [23页附件2](https://ybj.fuzhou.gov.cn/zwgk/zfxxgk/gkml/zcwj/202506/P020250606617132773054.pdf)。
鄂州市2026年度住院DIP：2463核心、1066综合，另60基层同病同价分值，三种目录单独标记。 [政策](https://ybj.ezhou.gov.cn/xwzx/tzgg/202611/t20261119_795664.html) / [附件1](https://ybj.ezhou.gov.cn/xwzx/tzgg/202611/P020261119339686914834.xlsx)。首张综合汇总工作表实际空白；中医31组46行有两份表，15行三级目录/分值空缺，不平铺或补值，暂不纳入本次普通参数查询；不将基层0.9分值当核心基准。原始PDF名称部分跨行，导入只保留明确组码、序号、页号、权重/模式及类别，不猜接名称。金额和临床验证始终null/false。
两地口径分别版本化，以 region/version/kind/code 精确匹配，不能跨国家3.0与地方2.0。发布日和生效日分列；缺发布时间时按保守日期口径发布当日及之前无可用结果。只是公开参考目录，并非目标医院规则、完整地方分组器或真实支付核验；两地不是同一版本的回滚，旧v0.19合成治理测试独立。
## 复现
Python openpyxl、poppler pdftotext：
```sh
python tools/official/import_regional.py fuzhou.pdf ezhou.xlsx /tmp/regional.json
cmp /tmp/regional.json backend/config/regional-reference-v023.json
cd backend
go test ./internal/d3group/regional
go run ./cmd/regional-reference -port 18090
```
另一终端请求 `http://127.0.0.1:18090/api/regional?region=FUZHOU&version=DRG-2.0-2025&kind=DRG&code=0000&knownOn=2025-06-07`。未知/未公开返回404，字段不齐/日期错400。没有写入或外部网络接口。根目录 `python tools/official/verify_regional.py` 运行真实Go HTTP证据。

**快照边界**：福州 `DRG-2.0-2025` 指2025年6月6日最初公开的附件，不声称是全年最新可执行政策。2025年11月另有[221病组调整公告](https://ybj.fuzhou.gov.cn/zwgk/zfxxgk/gkml/zcwj/202511/t20251125_5236183.htm)，本次尚未导入该修订；查询 `knownOn` 仅约束该指定快照是否已公开，不自动选择最新政策。
