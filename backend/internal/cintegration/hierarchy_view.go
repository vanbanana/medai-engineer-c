package cintegration

import "html/template"

// A diagnostic view of the real comparison result, not A's production UI.
var hierarchyCompareView = template.Must(template.New("comparison").Parse(`<!doctype html>
<html lang="zh-Hans"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width, initial-scale=1"><title>分组版本对比</title>
<style>body{background:#101b29;color:#e8f0f7;font:16px system-ui,sans-serif;margin:0}main{max-width:980px;margin:40px auto;padding:20px}h1{font-size:28px}p{color:#9db4c9}.grid{display:grid;grid-template-columns:1fr 1fr;gap:16px}.panel{background:#213246;padding:22px;border-radius:10px}strong{font-size:31px;color:#75dfb7}table{width:100%;border-collapse:collapse;font-size:14px}td,th{text-align:left;padding:9px;border-bottom:1px solid #395067;word-break:break-word}.delta{font-size:20px;color:#75dfb7;margin:20px 0}.foot{font-size:13px;color:#9db4c9}@media(max-width:700px){.grid{grid-template-columns:1fr}main{margin:10px auto}}</style></head>
<body><main><h1>分组版本重算对比</h1><p>真实 PostgreSQL 版本快照 · 合成病例 · 不是医保结算或临床数据</p>
<div class="grid"><section class="panel"><h2>旧版 {{.Before.Version}}</h2><p>分组 {{.Before.Code}} · {{.Before.Status}}</p><strong>{{.Before.EstimatedPaymentCents}}</strong> 分
<table><thead><tr><th>阶段</th><th>规则行</th><th>结果</th></tr></thead><tbody>{{range .Before.Path}}<tr><td>{{.Stage}}</td><td>{{.RowID}}</td><td>{{.Result}}</td></tr>{{end}}</tbody></table></section>
<section class="panel"><h2>新版 {{.After.Version}}</h2><p>分组 {{.After.Code}} · {{.After.Status}}</p><strong>{{.After.EstimatedPaymentCents}}</strong> 分
<table><thead><tr><th>阶段</th><th>规则行</th><th>结果</th></tr></thead><tbody>{{range .After.Path}}<tr><td>{{.Stage}}</td><td>{{.RowID}}</td><td>{{.Result}}</td></tr>{{end}}</tbody></table></section></div>
<p class="delta">支付估算变化 {{.PaymentDelta}} 分 · 盈亏变化 {{.ProfitDelta}} 分</p><p>分组代码改变：{{.ChangedCode}} · 状态改变：{{.ChangedStatus}}</p>
<p class="foot">同一合成输入在两份不可覆盖版本上实际重算。本地诊断视图，生产前端与正式规则审批另行联调。</p></main></body></html>`))
