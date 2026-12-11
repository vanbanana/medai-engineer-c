package official

import (
    "os"
    "testing"
)

func TestFrozenOfficialReference(t *testing.T) {
    data, err := os.ReadFile("../../../config/nhsa-reference-v3.json")
    if err != nil { t.Fatal(err) }
    p, err := Load(data)
    if err != nil { t.Fatal(err) }
    // Independent literals transcribed from the corrected national workbooks.
    cases := []struct {mode, operation, code, category string; serial, sourceRow int}{
        {"DRG","33.6x00","AA19","",0,3},
        {"DRG","33.5000x001","AA29","",0,4},
        {"DRG","37.5100","AA39","",0,5},
        {"DRG","50.5902","AB19","",0,6},
        {"DRG","50.5100x002","AB29","",0,7},
        {"DIP","33.6x00","","XQ",1,4},
        {"DIP","37.5100x001","","XQ",2,5},
        {"DIP","50.5902","","XQ",3,6},
        {"DIP","50.5100x002","","XQ",4,7},
        {"DIP","52.8200","","XQ",5,8},
        {"DIP","55.6901","","XQ",6,9},
        {"DIP","33.5200","","XQ",7,10},
        {"DIP","41.0800x001","","XQ",8,11},
        {"DIP","41.0600","","XQ",9,12},
        {"DIP","41.0701","","XQ",10,13},
    }
    for _,c := range cases {
        r := p.Reference(c.mode,c.operation)
        if r.Status!="REFERENCE_MATCH" || r.DRGCode!=c.code || r.Category!=c.category || r.Serial!=c.serial || r.Evidence[len(r.Evidence)-1].Row!=c.sourceRow {
            t.Fatalf("%s %s: %+v",c.mode,c.operation,r)
        }
        if r.PaymentCents!=nil || r.WeightMilli!=nil || r.Points!=nil || r.ClinicalValidated { t.Fatalf("unsupported claims: %+v",r) }
    }
    for _, c := range [][2]string{{"DRG",""},{"DRG","33.6"},{"DRG","55.6100"},{"DIP","39.6500"},{"DIP","33.5000"},{"DIP","unknown"},{"OTHER","33.6x00"}} {
        r:=p.Reference(c[0],c[1])
        if r.Status!="REVIEW_REQUIRED" || r.DRGCode!="" || r.Serial!=0 || r.PaymentCents!=nil {t.Fatalf("false match %+v",r)}
    }
}

func TestCorruptSourceRejected(t *testing.T) {
    raw,err:=os.ReadFile("../../../config/nhsa-reference-v3.json")
    if err!=nil {t.Fatal(err)}
    p,err:=Load(raw)
    if err!=nil {t.Fatal(err)}
    p.DRG[0].Operations=append(p.DRG[0].Operations,p.DRG[1].Operations[0])
    if err:=p.Validate(); err==nil { t.Fatal("ambiguous operation accepted") }
    p.DRG[0].Operations=p.DRG[0].Operations[:1]
    p.SourceDRG="invalid"
    if p.Validate()==nil { t.Fatal("unverified source accepted") }
}
