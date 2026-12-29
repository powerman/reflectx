// Package reflectx provides generic helpers built on reflect and runtime,
// such as listing an interface's methods and resolving the caller's
// function/method name or package name from the call stack.
//
// The Caller* functions — CallerPkg, CallerPkgPath, CallerMethodName,
// CallerFuncName, CallerTypeMethodName — examine the program counter
// of the calling function by using [runtime.Callers]. Each accepts a
// skip parameter that controls how many stack frames to ascend:
//   - 0 = the immediate caller of the Caller* function
//   - 1 = the caller's caller, and so on.
//
// The body of a range-over-func loop is a separate function, called by the iterator.
// So inside such a loop the caller of the enclosing function is at skip = 2+N,
// where N is the number of the iterator's own frames:
// 1 for a simple iterator, more for one which wraps another iterator.
// Outside the loop it is at skip = 1, as usual.
//
// A closure is reported as the function or method which contains it,
// and a closure in a package variable is reported as "init".
// The runtime names closures func1, func2, etc.,
// so a method with such a name and a value receiver looks like a closure
// in a function named after the type, and is reported as that function.
// To avoid this, rename the method or use a pointer receiver.
//
// Panic behavior:
//   - All Caller* functions panic when skip exceeds the call stack.
//   - CallerMethodName and CallerTypeMethodName panic when the caller
//     is a top-level function or a closure in it (no receiver type).
//     They are designed for use inside methods.
//   - CallerFuncName handles both functions and methods without panicking.
//   - CallerPkg and CallerPkgPath panic if the call stack entry is
//     malformed — this should never happen in practice.
//   - MethodsOf panics when v is not a pointer to an interface.
//   - MethodsFor panics when T is not an interface.
package reflectx
