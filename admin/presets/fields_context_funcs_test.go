package presets

import "testing"

// The handler of a field in groups: of its name, the innermost group's that
// has one; else the fallback of the innermost that has one; none.
func TestFieldContextFuncsOf(t *testing.T) {
	mark := func(m string) FieldContextFunc { return func(fctx *FieldContext) { fctx.Label = m } }
	outer := NewFieldsGroup("outer").FieldContextFunc("a", mark("outer:a")).FieldContextFallback(mark("outer:*"))
	inner := NewFieldsGroup("inner").FieldContextFunc("b", mark("inner:b")).FieldContextFallback(mark("inner:*"))
	plain := NewFieldsGroup("plain")
	hs := (*fieldContextFuncs)(nil).with(outer).with(plain).with(inner)
	for name, want := range map[string]string{"a": "outer:a", "b": "inner:b", "c": "inner:*"} {
		fctx := &FieldContext{}
		hs.of(name)(fctx)
		if fctx.Label != want {
			t.Errorf("%s: %s", name, fctx.Label)
		}
	}
	if (*fieldContextFuncs)(nil).with(plain).of("a") != nil {
		t.Error("a handler of a group of none")
	}
	if outerOnly := (*fieldContextFuncs)(nil).with(outer); outerOnly.of("z") == nil {
		t.Error("no fallback")
	}
}
