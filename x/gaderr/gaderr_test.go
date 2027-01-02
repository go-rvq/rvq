package gaderr

import (
	"errors"
	"testing"

	"github.com/gad-lang/gad"
)

func run(t *testing.T, src string) error {
	t.Helper()
	res, err := gad.Compile(gad.NewSymbolTable(gad.NewBuiltins().Build().Builtins().NameSet), []byte(src), gad.CompileOptions{})
	if err != nil {
		t.Fatal(err)
	}
	_, err = gad.NewVM(gad.NewBuiltins().Build(), res.Bytecode).Run()
	return err
}

func TestThrown(t *testing.T) {
	for src, want := range map[string]string{
		`throw error("k")`: "k",
		`throw "k"`:        "k",
		`func f() { throw error("k") }; func g() { f() }; g()`: "k",
		`int("zz")`:                "",
		`1/0`:                      "",
		`[1][5]`:                   "",
		`x := 1; x.foo.bar`:        "",
		`throw TypeError.New("k")`: "",
		`throw error("")`:          "",
		`return 1`:                 "",
	} {
		if got, ok := Thrown(run(t, src)); got != want || ok != (want != "") {
			t.Errorf("%s: %q %v, want %q", src, got, ok, want)
		}
	}
	if got, ok := Thrown(errors.New("x")); ok {
		t.Errorf("a Go error: %q", got)
	}
}
