package web_test

import (
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/go-rvq/rvq/web"
	"github.com/go-rvq/rvq/web/multipartestutils"
)

// A form's text is never read with \r\n — decoded or by its value —, of a
// multipart form as of an urlencoded one; a file's bytes as they are.
func TestFormUnixLines(t *testing.T) {
	multi := multipartestutils.NewMultipartBuilder().AddField("Text", "a\r\nb\r\n").
		AddReader("File", "f.txt", strings.NewReader("x\r\ny")).BuildEventFuncRequest()
	if err := multi.ParseMultipartForm(1 << 20); err != nil {
		t.Fatal(err)
	}
	plain := httptest.NewRequest("POST", "/", strings.NewReader(url.Values{"Text": {"a\r\nb\r\n"}}.Encode()))
	plain.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	if err := plain.ParseForm(); err != nil {
		t.Fatal(err)
	}
	for name, ctx := range map[string]*web.EventContext{"multipart": {R: multi}, "urlencoded": {R: plain}} {
		var v struct{ Text string }
		if err := ctx.UnmarshalForm(&v); err != nil {
			t.Fatal(err)
		}
		if v.Text != "a\nb\n" || ctx.R.FormValue("Text") != "a\nb\n" {
			t.Errorf("%s: decoded %q, its value %q", name, v.Text, ctx.R.FormValue("Text"))
		}
	}
	if fs := multi.MultipartForm.File["File"]; len(fs) != 1 || fs[0].Size != 4 {
		t.Errorf("the file changed: %v", fs)
	}
}
