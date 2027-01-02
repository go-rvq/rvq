package models

import (
	"os"
	"regexp"
	"testing"
)

// The modules of the documentation compile, and refuse what they say.
func TestDocsExamples(t *testing.T) {
	for file, c := range map[string]struct{ ok, bad, key string }{
		"../README.md":          {"36570-000", "36570-00", "cep"},
		"../docs/developing.md": {"120.6198.767-4", "123", "pis"},
	} {
		src, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		m := regexp.MustCompile("(?s)```gad\n(export mask.*?)```").FindSubmatch(src)
		if m == nil {
			t.Fatalf("%s: no module", file)
		}
		v := &Validator{InitialValue: string(m[1])}
		if ok, key, err := v.Eval(c.ok); err != nil || !ok {
			t.Errorf("%s: %s: ok=%v key=%q err=%v", file, c.ok, ok, key, err)
		}
		if ok, key, err := v.Eval(c.bad); err != nil || ok || key != c.key {
			t.Errorf("%s: %s: ok=%v key=%q err=%v", file, c.bad, ok, key, err)
		}
	}
}
