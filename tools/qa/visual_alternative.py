"""Optional Pillow picture derived from actual v0.21 QA output."""
import json
import sys
from pathlib import Path
from PIL import Image, ImageDraw, ImageFont

root=Path(__file__).resolve().parents[2]
obj=json.loads((root/"docs/evidence/v021-alternative-qa.json").read_text())
g=obj["nationalConfiguration"];r=obj["syntheticRules"]
im=Image.new("RGB",(1080,700),"#111a26")
d=ImageDraw.Draw(im)
def text(x,y,s,size=22,fill="#eff4fa",bold=False):
    f=ImageFont.truetype("/usr/share/fonts/opentype/noto/NotoSansCJK-"+("Bold" if bold else "Regular")+".ttc",size,index=2)
    d.text((x,y),str(s),font=f,fill=fill)
text(50,30,"工程师 C  ·  v0.21",36,bold=True)
text(50,89,"原固定工程进度 24/26（92.31%）",25,"#b8cde0")
text(50,145,"国家医保官方配置参考",26,bold=True)
text(50,188,f"{g['matched']} / {g['count']}",54,"#79e2ba",True)
text(280,205,"DRG 5 行 · DIP 10 行 · 源表定位可查",23)
text(50,271,"与临床分组一致率无关；权重、点数及支付均为 null",21,"#b8cde0")
text(50,326,f"独立子 Agent 预先定义的合成质控 · {obj['caseCount']} 例 × 30 规则",26,bold=True)
for x,label,key in [(50,"正确命中 TP","tp"),(310,"误报 FP","fp"),(570,"正确未命中 TN","tn"),(830,"漏报 FN","fn")]:
    d.rounded_rectangle((x,383,x+205,506),12,fill="#1d2a3c")
    text(x+13,395,label,20,"#b8cde0")
    text(x+13,435,r[key],39,"#79e2ba",True)
text(50,537,"合成门：误报率 0 / 275，召回 25 / 25",24)
text(50,599,"临床正确率/误报/召回：未验收   |   正式验收 0/13",22,"#f3cb82")
text(50,646,"真实地方权重与独立临床金标仍缺；课程替代评测已跑通。",20,"#b8cde0")
im.save(sys.argv[1])
