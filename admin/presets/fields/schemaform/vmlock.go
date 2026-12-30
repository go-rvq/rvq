package schemaform

import (
	"runtime"
	"sync"
	"weak"

	"github.com/gad-lang/gad"
)

// vmLocks are the locks of the VMs of the schemas: a schema is shared by the
// requests that draw and read its form, and a VM runs one function at a time.
var vmLocks sync.Map // weak.Pointer[gad.VM] → *sync.Mutex

// lockVM takes vm for one call of a function of a schema — never while a
// request of the web is waited for —; the function it answers gives it back.
func lockVM(vm *gad.VM) (unlock func()) {
	if vm == nil {
		return func() {}
	}
	key := weak.Make(vm)
	mu, loaded := vmLocks.LoadOrStore(key, &sync.Mutex{})
	if !loaded {
		runtime.AddCleanup(vm, func(k weak.Pointer[gad.VM]) { vmLocks.Delete(k) }, key)
	}
	m := mu.(*sync.Mutex)
	m.Lock()
	return m.Unlock
}
