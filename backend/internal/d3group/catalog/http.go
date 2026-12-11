package catalog

import (
	"encoding/json"
	"fmt"
	"html/template"
	"net/http"
	"net/url"
	"strconv"
)

func params(r *http.Request) (mode, sheet, q string, offset, limit int, err error) {
	p := r.URL.Query()
	for k, v := range p {
		if len(v) != 1 || (k != "mode" && k != "sheet" && k != "q" && k != "offset" && k != "limit") {
			err = fmt.Errorf("invalid parameter")
			return
		}
	}
	mode = p.Get("mode")
	if mode == "" {
		mode = "DRG"
	}
	sheet = p.Get("sheet")
	if sheet == "" {
		if mode == "DRG" {
			sheet = "MDC"
		} else if mode == "DIP" {
			sheet = "一、先期分组"
		}
	}
	q = p.Get("q")
	offset = 0
	limit = 20
	if p.Has("offset") {
		offset, err = strconv.Atoi(p.Get("offset"))
		if err != nil {
			return
		}
	}
	if p.Has("limit") {
		limit, err = strconv.Atoi(p.Get("limit"))
		if err != nil {
			return
		}
	}
	return
}
func href(page Page, offset int) string {
	p := url.Values{"mode": {page.Mode}, "sheet": {page.Sheet}, "q": {page.Query}, "offset": {strconv.Itoa(offset)}, "limit": {strconv.Itoa(page.Limit)}}
	return "/catalog?" + p.Encode()
}

type view struct {
	Page
	DRG, DIP       []SheetInfo
	Previous, Next string
	Columns        []string
}

func Handler(c *Catalog) http.Handler {
	mux := http.NewServeMux()
	query := func(w http.ResponseWriter, r *http.Request) (Page, bool) {
		if r.Method != http.MethodGet {
			w.Header().Set("Allow", "GET")
			http.Error(w, "只读接口", 405)
			return Page{}, false
		}
		mode, sheet, q, offset, limit, err := params(r)
		var page Page
		if err == nil {
			page, err = c.Query(mode, sheet, q, offset, limit)
		}
		if err != nil {
			http.Error(w, "INVALID_QUERY", 400)
			return Page{}, false
		}
		w.Header().Set("Cache-Control", "no-store")
		return page, true
	}
	mux.HandleFunc("/api/catalog", func(w http.ResponseWriter, r *http.Request) {
		p, ok := query(w, r)
		if !ok {
			return
		}
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		_ = json.NewEncoder(w).Encode(p)
	})
	mux.HandleFunc("/catalog", func(w http.ResponseWriter, r *http.Request) {
		p, ok := query(w, r)
		if !ok {
			return
		}
		v := view{Page: p, DRG: c.Sheets("DRG"), DIP: c.Sheets("DIP")}
		for i := 0; i < p.MaxColumn; i++ {
			v.Columns = append(v.Columns, fmt.Sprintf("列 %d", i+1))
		}
		if p.Offset > 0 {
			prev := p.Offset - p.Limit
			if prev < 0 {
				prev = 0
			}
			v.Previous = href(p, prev)
		}
		if p.NextOffset != nil {
			v.Next = href(p, *p.NextOffset)
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_ = catalogPage.Execute(w, v)
	})
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		http.Redirect(w, r, "/catalog", http.StatusFound)
	})
	return mux
}

var catalogPage = template.Must(template.New("catalog").Funcs(template.FuncMap{
	"cell": func(v any) string {
		if v == nil {
			return "∅"
		}
		return fmt.Sprint(v)
	},
}).Parse(`<!doctype html><html lang="zh-CN"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1">
<title>国家医保配置参考目录</title><style>
*{box-sizing:border-box}body{margin:0;background:#eef1f5;color:#192837;font:15px system-ui,"Noto Sans CJK SC",sans-serif}
header{background:#121f35;color:white;padding:28px 5vw}header h1{margin:0;font-size:27px}header p{margin:9px 0 0;color:#c5d2e1}main{display:grid;grid-template-columns:255px minmax(0,1fr);gap:24px;max-width:1500px;margin:auto;padding:24px}
nav,article{background:white;border:1px solid #dce3ec;border-radius:10px;padding:20px}nav h2{color:#5b718d;font-size:14px;margin:0 0 12px}nav a{display:flex;text-decoration:none;justify-content:space-between;gap:8px;color:#21364e;padding:9px 7px;border-radius:5px;margin-bottom:3px}nav a:hover{background:#e8f0fa}nav small{color:#788a9c}
article h2{margin:0 0 12px;font-size:24px}.meta{font-size:13px;color:#54687e;overflow-wrap:anywhere}.warn{margin:18px 0;background:#fdf3ce;color:#735914;padding:12px;border-radius:5px}
form{display:flex;gap:8px;max-width:750px;margin:18px 0}input{flex:1;min-width:0;padding:11px;border:1px solid #b4c1d0;border-radius:5px;font:inherit}button,.pager a{background:#1766a5;color:white;border:0;border-radius:5px;padding:10px 14px;text-decoration:none;font:inherit}
table{border-collapse:collapse;width:100%;min-width:620px;font-size:14px}th,td{padding:12px;border-bottom:1px solid #dce3ec;text-align:left;vertical-align:top;white-space:pre-wrap;overflow-wrap:anywhere}th{background:#e9eff6;color:#314d67}tbody tr:nth-child(even){background:#f9fbfd}.table{overflow-x:auto}.pager{display:flex;gap:12px;align-items:center;margin-top:18px}.count{font-weight:bold;margin-bottom:12px}
@media(max-width:780px){main{grid-template-columns:1fr;padding:12px}nav{max-height:230px;overflow:auto}header{padding:22px}article{padding:14px}}
</style></head><body><header><h1>国家医保配置参考目录 · 3.0</h1><p>更正版 2026-09-12 ｜ 只读来源查询 ｜ 非临床分组、非支付结算</p></header>
<main><nav><h2>DRG · 6 sheets</h2>{{range .DRG}}<a href="/catalog?mode=DRG&sheet={{.Name | urlquery}}"><span>{{.Name}}</span><small>{{.NonemptyRows}}</small></a>{{end}}
<h2 style="margin-top:16px">DIP · 10 sheets</h2>{{range .DIP}}<a href="/catalog?mode=DIP&sheet={{.Name | urlquery}}"><span>{{.Name}}</span><small>{{.NonemptyRows}}</small></a>{{end}}</nav>
<article><h2>{{.Mode}} / {{.Sheet}}</h2><div class="meta">非空物理行 {{.NonemptyRows}} · 工作表物理行 {{.PhysicalRows}} · 原件 SHA256：{{.SourceSHA256}}</div>
<div class="warn">配置原表只读参考。未核验临床一致率，未知地方费率与权重不可用于支付。行号含表头，空白行保留位置。搜索严格整格或 | 分隔项，不推断复合规则或编码前缀。</div>
<form method="get" action="/catalog"><input type="hidden" name="mode" value="{{.Mode}}"><input type="hidden" name="sheet" value="{{.Sheet}}"><input name="q" value="{{.Query}}" aria-label="精确搜索" placeholder="精确编码或单元格值，例如 G43.000"><button type="submit">精确查询</button></form>
<div class="count">匹配 {{.Total}} 行 · 偏移 {{.Offset}} · 每页 {{.Limit}}</div>
<div class="table"><table><thead><tr><th>源表行</th>{{range .Columns}}<th>{{.}}</th>{{end}}</tr></thead><tbody>{{range .Rows}}<tr><td><strong>{{.Number}}</strong></td>{{range .Cells}}<td>{{cell .}}</td>{{end}}</tr>{{else}}<tr><td colspan="20">未找到精确匹配。不表示不存在适用的临床规则。</td></tr>{{end}}</tbody></table></div>
<div class="pager">{{if .Previous}}<a href="{{.Previous}}">上一页</a>{{end}}{{if .Next}}<a href="{{.Next}}">下一页</a>{{end}}</div></article></main></body></html>`))
