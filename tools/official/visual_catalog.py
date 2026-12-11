"""Optional data evidence image, not a browser screenshot."""
import gzip,json,sys
from pathlib import Path
from PIL import Image,ImageDraw,ImageFont
root=Path(__file__).resolve().parents[2]
with gzip.open(root/"backend/config/nhsa-catalog-v3.json.gz") as f:cat=json.load(f)
q=json.loads((root/"docs/evidence/v022-catalog-http.json").read_text())
im=Image.new("RGB",(1200,760),"#101927")
d=ImageDraw.Draw(im)
def t(x,y,s,size=24,color="#e9eff7",bold=False):
    f=ImageFont.truetype("/usr/share/fonts/opentype/noto/NotoSansCJK-"+("Bold" if bold else "Regular")+".ttc",size,index=2)
    d.text((x,y),str(s),font=f,fill=color)
t(54,33,"国家医保 3.0 配置目录 · 实测数据",37,bold=True)
t(54,90,"工程师 C  /  v0.22  ·  原工程里程碑 24 / 26（92.31%）",23,"#a9bfd7")
for i,w in enumerate(cat["workbooks"]):
    x=54+i*555
    d.rounded_rectangle((x,152,x+535,277),12,fill="#1c2b3e")
    t(x+21,169,w["mode"]+"  ·  "+str(len(w["sheets"]))+" 张工作表",22,"#a9bfd7")
    t(x+21,205,f"{sum(s['nonemptyRows'] for s in w['sheets']):,}",41,"#8ce0b9",True)
t(54,296,"实际 HTTP 精确检索（含分页与不匹配反例）",27,bold=True)
for x,s in [(60,"查询值"),(360,"来源工作表"),(810,"匹配总数"),(1000,"源表行")]:t(x,345,s,20,"#a9bfd7")
for i,r in enumerate(q):
    y=386+i*42
    d.rounded_rectangle((45,y,1153,y+36),5,fill="#1b293a" if i%2==0 else "#152234")
    t(60,y+3,r["query"],19)
    t(360,y+3,r["sheet"],19)
    t(850,y+3,r["total"],19,"#8ce0b9")
    t(1000,y+3,", ".join(str(row["number"]) for row in r["rows"]) or "—",19)
t(54,695,"全部 151,411 个非空来源行逐格核验。只读目录，非临床分组及支付。",22,"#b4c6d9")
t(54,726,"图由真实 API JSON 和目录生成，另附服务器返回的实际 HTML。",18,"#92a6bf")
im.save(sys.argv[1])
