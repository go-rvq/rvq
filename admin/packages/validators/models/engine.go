package models

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"regexp"
	"time"

	"github.com/gad-lang/gad"
	"github.com/gad-lang/gad/encoder"
	"github.com/go-rvq/rvq/x/gaderr"
)

// The validation contract (GAD): the script is a module that exports what it
// checks by, and — optional — what a field it is of is drawn and kept by:
//
//	export mask = "###.###.###-##"
//	export normalize(value) { … }          // the value alone: no punctuation
//	export validation(value) { … }         // required
//
// validation returns when the value is right; when it is not, it throws the key
// of the message that says why — `throw error("cpf")` —, translated by the
// validator's Messages. It answers as the `[validation=…]` of a field of a
// schemaform does, so the module is the metadata of a field as it is:
// `[label="CPF", **validators.cpf] cpf str`. As there, a str returned is a key
// too, and false a generic failure. Any other error is the script's.
//
// A script of before — a main, `param value`, that returns true or throws the
// key — still runs: a user's override of it is not lost.

// moduleName is what the main that runs a validator imports it by.
const moduleName = "validator"

// moduleMain runs the validation of the module on `value`, by the contract of
// a script of before (legacyParam): true, or the key thrown.
const moduleMain = `
param value

const v = import("` + moduleName + `")
r := v.validation(value)

if isNil(r) {
    return true
}

if isStr(r) {
    throw error(str(r))
}

return r
`

// legacyParam tells a script of before, a main: a module has no param.
var legacyParam = regexp.MustCompile(`(?m)^[ \t]*param\b`)

// validationExport is the export a validator must have.
var validationExport = regexp.MustCompile(`(?m)^[ \t]*export[ \t]+(?:(?:const|var|func)[ \t]+)?validation\b`)

// ErrNoValidation is a validator that exports no validation.
var ErrNoValidation = errors.New("validator script: no `export validation(value) { … }`")

// RunTimeout is how long a validator may run: its algorithm is written by the
// users, and runs in their requests.
var RunTimeout = 2 * time.Second

// compileScript compiles a GAD validation script (self-contained, using only
// the default builtins) into bytecode: a main of the param `value`.
func compileScript(script string) (*gad.Bytecode, error) {
	st := gad.NewSymbolTable(gad.NewBuiltins().Build().Builtins().NameSet)
	var opts gad.CompileOptions
	if !legacyParam.MatchString(script) {
		if !validationExport.MatchString(script) {
			return nil, ErrNoValidation
		}
		mm := gad.NewModuleMap()
		mm.AddSourceModule(moduleName, []byte(script))
		opts.ModuleMap = mm
		script = moduleMain
	}
	res, err := gad.Compile(st, []byte(script), opts)
	if err != nil {
		return nil, fmt.Errorf("validator script: %w", err)
	}
	return res.Bytecode, nil
}

// EncodeScript compiles script and returns its serialized bytecode, for caching
// in the Validator.Bytecode column. Its one module is the script's own, kept in
// the bytecode: it is self-contained.
func EncodeScript(script string) ([]byte, error) {
	bc, err := compileScript(script)
	if err != nil {
		return nil, err
	}
	var buf bytes.Buffer
	if _, err = encoder.EncodeBytecodeTo(encoder.NewWriteContext(context.Background(), encoder.NewWriter(&buf)), bc); err != nil {
		return nil, fmt.Errorf("encode bytecode: %w", err)
	}
	return buf.Bytes(), nil
}

// decodeBytecode deserializes cached bytecode.
func decodeBytecode(data []byte) (*gad.Bytecode, error) {
	return encoder.DecodeBytecodeFrom(encoder.NewReadContext(encoder.NewReader(bytes.NewReader(data))))
}

// evalBytecode runs compiled bytecode with value as the `value` param. It returns
// ok=true when the script returns truthy; when the script throws a message key,
// ok=false and msgKey is the thrown key; a plain falsy return yields ok=false with
// an empty msgKey. A non-thrown error is a real script error.
func evalBytecode(bc *gad.Bytecode, value string) (ok bool, msgKey string, err error) {
	vm := gad.NewVM(gad.NewBuiltins().Build(), bc)
	timer := time.AfterFunc(RunTimeout, vm.Abort)
	defer timer.Stop()
	ret, rerr := vm.Run(gad.Str(value))
	if rerr != nil {
		if key, thrown := gaderr.Thrown(rerr); thrown {
			return false, key, nil
		}
		return false, "", fmt.Errorf("validator script: %w", rerr)
	}
	if ret == nil {
		return false, "", nil
	}
	if b, isBool := ret.(gad.Bool); isBool {
		return bool(b), "", nil
	}
	return !ret.IsFalsy(), "", nil
}

// Eval runs the validator against value, using the cached Bytecode when available
// (falling back to compiling the effective script). It returns ok, the thrown
// message key (when the script threw one) and any real script error.
func (v *Validator) Eval(value string) (ok bool, msgKey string, err error) {
	var bc *gad.Bytecode
	if len(v.Bytecode) > 0 {
		if decoded, derr := decodeBytecode(v.Bytecode); derr == nil {
			bc = decoded
		}
	}
	if bc == nil {
		if bc, err = compileScript(v.EffectiveValue()); err != nil {
			return false, "", err
		}
	}
	return evalBytecode(bc, value)
}

// Validate reports whether value is valid (ignoring the specific message key).
func (v *Validator) Validate(value string) (bool, error) {
	ok, _, err := v.Eval(value)
	return ok, err
}

// ErrInvalid is returned by Check when the value fails validation and no specific
// message is available.
var ErrInvalid = errors.New("invalid value")

// MsgKeyInvalid is the fallback message key used when the script signals failure
// without throwing a specific key.
const MsgKeyInvalid = "invalid"

// Check runs the validator and, when value is invalid, returns an error whose
// message is the validator's translation (for lang, falling back to DefaultLang)
// of the thrown message key — or of MsgKeyInvalid for a plain falsy return.
// Real script errors are returned as-is.
func (v *Validator) Check(value, lang string) error {
	ok, msgKey, err := v.Eval(value)
	if err != nil {
		return err
	}
	if ok {
		return nil
	}
	if msgKey == "" {
		msgKey = MsgKeyInvalid
	}
	if msg := v.Message(lang, msgKey); msg != msgKey {
		return errors.New(msg)
	}
	return ErrInvalid
}
