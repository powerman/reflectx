package reflectx

import (
	"runtime"
	"sync"
)

// nameCache returns names of callers and remembers them,
// because it takes much longer to get and parse a runtime function name
// than to find where the caller is: BenchmarkCallerMethodName takes 120 ns instead of 840 ns.
//
// The name depends only on the program counter, for inlined functions too:
// runtime returns a distinct one for each of them.
// So the size of the cache is limited by the number of call sites in the binary.
type nameCache struct {
	Parse func(runtimeName string) string // May panic, then nothing is remembered.

	names sync.Map // Program counter (uintptr) -> result of Parse (string).
}

// Caller returns the name of the function skip frames up the call stack (0 = Caller itself).
func (c *nameCache) Caller(skip int) string {
	var pcs [1]uintptr
	n := runtime.Callers(skip+1, pcs[:]) // For runtime.Callers 0 is Callers itself.
	if n == 0 {
		panic("skip exceeds the call stack")
	}
	pc := pcs[0]
	if name, ok := c.names.Load(pc); ok {
		return name.(string) //nolint:forcetypeassert // Only strings are stored.
	}

	// A new slice, because CallersFrames moves its argument to the heap,
	// and pcs must stay on the stack to avoid an allocation when the name is in the cache.
	frame, _ := runtime.CallersFrames([]uintptr{pc}).Next()
	name := c.Parse(frame.Function)
	c.names.Store(pc, name)
	return name
}
