package sheetjs

import (
	"encoding/json"
	"testing"
)

// The browser's request: the values the cells show, why a formula failed,
// a style not here told; the references moved, a column renamed.
func TestEvaluate(t *testing.T) {
	var r Response
	req := `{"header":true,"cells":[["v","q",""],["10","2","=SUM(T[v])*B2"],["","","=1/0"],["","","=SUM("]],"now":"2026-12-18"}`
	if err := json.Unmarshal(Evaluate([]byte(req)), &r); err != nil {
		t.Fatal(err)
	}
	if r.Values[1][2] != "20" || r.Values[2][2] != "#DIV/0!" || r.Values[3][2] != "#NAME?" || r.Errors["3,2"] == "" {
		t.Errorf("%+v", r)
	}
	json.Unmarshal(Evaluate([]byte(`{"style":"gad","cells":[["=1"]]}`)), &r)
	if r.Error == "" {
		t.Errorf("gad not here: %+v", r)
	}
	json.Unmarshal(Evaluate([]byte(`{`)), &r)
	if r.Error == "" {
		t.Errorf("not JSON: %+v", r)
	}
	if s := Rewrite("=A2+B1", "rows", 1, 1); s != "=A3+B1" {
		t.Errorf("rewrite: %q", s)
	}
	if s := Rewrite("=B1", "cols", 0, -1); s != "=A1" {
		t.Errorf("rewrite cols: %q", s)
	}
	if s := RenameColumn("=SUM(T[a])", "a", "b"); s != "=SUM(T[b])" {
		t.Errorf("rename: %q", s)
	}
}
