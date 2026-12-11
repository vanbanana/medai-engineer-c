# QA 独立金标验收交接（v0.20）

## 已完成
本地 23/26（88.46%）；原正式验收 0/13。剩 QA01 B / QA02 A / QA02 B。独立标签不可由本系统反推，不把演示结果当业务效果。

国家医保局 2026-09-09 发布、2026-09-12 更正，已完整下载更正版两个国家级工作簿并通过 ZIP CRC。
- 发布 https://www.nhsa.gov.cn/art/2026/9/9/art_14_22070.html
- 更正 https://www.nhsa.gov.cn/art/2026/9/12/art_14_22123.html
- DRG https://www.nhsa.gov.cn/module/download/downfile.jsp?classid=0&filename=e8b3d9e98f0a43b0823fe5d31758c891.xlsx
  3485057 bytes, SHA256 aae8c10f7a5bb5317898c5ef763b7beeec1d7f863da286269d4dc4dd186e2e1f; MDC/ADRG/DRG/集合/CC/排除表共6张。
- DIP https://www.nhsa.gov.cn/module/download/downfile.jsp?classid=0&filename=304d49bda67940e89dd9e401b01ae672.xlsx
  594645 bytes, SHA256 dec2b17b8f277bec8153d8d8922380e8145ca420dc90758bcb45ad2a98a5dc7d; 共10张（先期、并项、烧伤/肿瘤/结核辅助、耐药附表、基础、不纳入诊断/手术、基层）。
国家工作簿并非地方权重生效版本，也不是独立病例比对结果。未转换为可部署规则，不宣称完整覆盖。

## 组员需提供的最小资料
1. 地方版分组方案、权重/点值、地区/生效期/来源版本；若无法取得，确认原任务书 §9③ 的“可配置”替代验收口径。
2. 独立脱敏病例样本及官方分组输出（病例伪ID、DRG/DIP模式、版本、期望代码、实际代码、差异原因）；不要把真实病历或个人信息提交到 Git。
3. 独立人工标注的审查规则正负例/病案缺陷标签，需有抽样方法、标签来源、复核者与评估版本；预先约定误报率口径。
4. 组员确认正式接口、部署、权限及数据范围。

## 可执行评价
`python tools/qa/evaluate.py groups.json rules.json --provenance external_unverified`

两个 JSON 数组，每行唯一字符串 id，group expected/observed 非空字符串、不一致 reason 非空；rules expected/observed 必须 JSON 布尔值。空值/未标注在独立清洗时显式追踪，不得剔除困难样本以提高分数。本脚本严格拒绝重复、非法输入；缺数据 NO_DATA、零分母 null、无通过；外部数据默认 EXTERNAL_UNVERIFIED，不是可信认证。

一致率 = 正确/总例数，M1≥95%、M3≥98%，每一不一致需原因（人工核验）。误报率定义明确为 FP/(FP+TN)，召回=TP/(TP+FN)，≤15%与≥80%（原任务书§8指标）；如果老师将误报率定义为 FP/(TP+FP)，先确认口径，不能混用。比较用整数交叉乘积，避免浮点边界。冻结测试为合成边界，不计官方准确率。

v0.21 用户授权继续替代开发：已做国家表限定首序规则导入与实际15条参考
比对、独立合成QA对照完整300对；见 [替代QA](alternative-qa-v021.md)。
原临床、地方权重及正式接口仍待实际材料，不重复阻塞其余工程工作。
