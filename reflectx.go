// Package reflectx provides generic helpers built on reflect and runtime,
// such as listing an interface's methods and resolving the caller's
// function/method name or package name from the call stack.
//
// The Caller* functions — CallerPkg, CallerPkgPath, CallerMethodName,
// CallerFuncName, CallerTypeMethodName — examine the program counter
// of the calling function by using [runtime.Caller]. Each accepts a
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

import (
	"fmt"
	urlpkg "net/url"
	"reflect"
	"runtime"
	"runtime/debug"
	"strings"
	"sync"
)

// callDepthBase is the number of internal stack frames between
// [runtime.Caller] and an exported function's immediate caller that
// must always be skipped: callerName (1) + the exported function (1).
const callDepthBase = 2

// MethodsOf returns the names of all methods of the interface v points to,
// in lexicographic order.
// v must be a pointer to an interface, e.g. new(Service).
func MethodsOf(v any) []string {
	typ := reflect.TypeOf(v)
	if typ == nil || typ.Kind() != reflect.Pointer || typ.Elem().Kind() != reflect.Interface {
		panic("require pointer to interface")
	}
	return listMethods(typ.Elem())
}

// MethodsFor returns the names of all methods of the interface T,
// in lexicographic order.
// T must be an interface, e.g. MethodsFor[Service]().
func MethodsFor[T any]() []string {
	typ := reflect.TypeFor[T]()
	if typ.Kind() != reflect.Interface {
		panic("require interface type")
	}
	return listMethods(typ)
}

// CallerPkg returns the last element of the package path
// of the caller at the given stack depth, without the major version of the module.
// For a function in "a/b/pkg.Func" it returns "pkg".
//
// The version is dropped only for a package in the root of a module:
// it returns "foo" for the module "example.com/foo/v2" and "yaml" for "gopkg.in/yaml.v3",
// but "v2" for the package "example.com/foo/api/v2" of the module "example.com/foo".
// The version is kept if the binary has no information about this module:
// e.g. it was built without modules, or the caller is in a plugin.
//
// The result may differ from the name in the package clause.
// Use [CallerPkgPath] to get the exact path.
func CallerPkg(skip int) string {
	return pkgName(callerName(callDepthBase+skip), buildModules())
}

// CallerPkgPath returns the full package path of the caller at the
// given stack depth. For a function in "a/b/pkg.Func" it returns
// "a/b/pkg".
func CallerPkgPath(skip int) string {
	return pkgPath(callerName(callDepthBase + skip))
}

// CallerFuncName returns the function or method name of the caller at the given stack depth.
// For a closure it returns the name of the enclosing function or method.
// Unlike CallerMethodName, it works for both top-level functions and methods without panicking.
func CallerFuncName(skip int) string {
	return funcName(callerName(callDepthBase + skip))
}

// CallerMethodName returns the method name of the caller at the given stack depth.
// For a method "pkg.Type.Method" it returns "Method".
// For a closure "pkg.Type.Method.func1" it returns "Method".
// It panics if the caller is a top-level function or a closure in it.
func CallerMethodName(skip int) string {
	return methodName(callerName(callDepthBase + skip))
}

// CallerTypeMethodName returns the "Type.Method" name of the caller at the given stack depth,
// with any pointer-receiver parentheses and type arguments stripped
// (e.g. both "(*T).M" and "(*T[int]).M" become "T.M").
// For a closure it returns "EnclosingType.EnclosingMethod".
// It panics if the caller is a top-level function or a closure in it.
func CallerTypeMethodName(skip int) string {
	return stripTypeRef(typeMethodName(callerName(callDepthBase + skip)))
}

// buildModules returns paths of all modules which have packages in the binary.
// It returns nil if the binary has no such information.
//
//nolint:gochecknoglobals // A cache of data which never changes while the program runs.
var buildModules = sync.OnceValue(func() map[string]bool {
	info, ok := debug.ReadBuildInfo()
	if !ok {
		return nil
	}
	modules := map[string]bool{info.Main.Path: true}
	for _, dep := range info.Deps {
		modules[dep.Path] = true
	}
	return modules
})

// callerName returns the fully-qualified runtime function name of the
// function skip frames up the call stack (0 = callerName itself).
func callerName(skip int) string {
	pc, _, _, ok := runtime.Caller(skip)
	if !ok {
		panic("skip exceeds the call stack")
	}
	return runtime.FuncForPC(pc).Name()
}

// pkgPath returns the full package path from a runtime function name.
func pkgPath(name string) string {
	path, _, _ := splitName(name)
	return path
}

// pkgName returns the last element of the package path from a runtime function name.
// If this path is one of the modules, then its major version is dropped,
// because it tells the version of the module, not the name of the package.
func pkgName(name string, modules map[string]bool) string {
	path, _, _ := splitName(name)
	base := strings.TrimSuffix(path, "_test")
	testSuffix := path[len(base):] // Not empty for an external test package.
	if modules[base] {
		base = trimMajorVersion(base)
	}
	return base[strings.LastIndexByte(base, '/')+1:] + testSuffix
}

// typeMethodName returns the "type.method" portion of a runtime function name,
// dropping the package path.
// It panics if the name refers to a top-level function or a closure in it.
func typeMethodName(name string) string {
	_, recv, method := splitName(name)
	if recv == "" {
		panic(fmt.Sprintf("not a method name: %s", name))
	}
	return recv + "." + method
}

// methodName extracts the method name from the "type.method" portion of
// a runtime function name.
// It panics if the name refers to a top-level function or a closure in it.
func methodName(name string) string {
	_, method, _ := strings.Cut(typeMethodName(name), ".")
	return method
}

// funcName returns the function or method name from a runtime function name.
// Unlike methodName, it handles top-level functions without panicking
// (returns the function name directly).
func funcName(name string) string {
	_, _, fn := splitName(name)
	return fn
}

// stripTypeRef removes the pointer-receiver parentheses from a "(*T).method" name,
// returning "T.method". Other names are returned unchanged.
func stripTypeRef(name string) string {
	if name != "" && name[0] == '(' {
		pos := strings.IndexByte(name, ')')
		name = name[2:pos] + name[pos+1:]
	}
	return name
}

// splitName splits a runtime function name into the unescaped package path,
// the receiver type (empty for a function) and the name of the function or method.
//
// The path "a/b%2ev1" becomes "a/b.v1".
// The rest of the name depends on where the calling code is:
//
//	calling code                               rest of the name   recv, fn
//
//	function                                   F                  "", F
//	  closure                                  F.func1            "", F
//	  closure in a closure                     F.func1.1          "", F
//	  closure, when F is inlined in a closure  F.1                "", F
//	  body of a range-over-func loop           F-range1           "", F
//	  body of a nested loop                    F-range1-range1    "", F
//	  closure in a loop body                   F-range1.1         "", F
//	  loop body in a closure                   F.func1-range1     "", F
//	  iterator returned by F (a closure)       F.func1            "", F
//	generic function                           F[...]             "", F
//	  closure                                  F[...].func1       "", F
//	method                                     T.M                T, M
//	method with a pointer receiver             (*T).M             (*T), M
//	  closure                                  (*T).M.func1       (*T), M
//	  body of a range-over-func loop           (*T).M-range1      (*T), M
//	  closure in a loop body                   (*T).M-range1.1    (*T), M
//	generic method                             (*T).M[...]        (*T), M
//	method of a generic type                   (*T[...]).M        (*T), M
//	generic method of a generic type           (*T[...]).M[...]   (*T), M
//	func init                                  init.0             "", init
//	  closure                                  init.0.func1       "", init
//	  body of a range-over-func loop           init.0-range1      "", init
//	closure in a package variable              init.func1         "", init
//	method named like a closure                T.func1            "", T (wrong)
//	  with a pointer receiver                  (*T).func1         (*T), func1
func splitName(name string) (path, recv, fn string) {
	start := strings.LastIndexByte(name, '/') + 1
	pos := strings.IndexByte(name[start:], '.')
	if pos == -1 {
		panic(fmt.Sprintf("bad runtime func name: %s", name))
	}
	path = unescapePkgPath(name[:start+pos])
	recv, fn = splitSymbol(name[start+pos+1:])
	return path, recv, fn
}

// unescapePkgPath restores dots (in the last element of the path)
// and special characters, which the compiler replaces with %xx.
//
// Go 1.27 escapes the path twice ("%252e") for a closure from a function
// inlined into another package, so unescape while there is something to unescape.
// This is safe because an import path can't contain a real '%'.
func unescapePkgPath(path string) string {
	for {
		unescaped, err := urlpkg.PathUnescape(path)
		if err != nil || unescaped == path {
			return path
		}
		path = unescaped
	}
}

// splitSymbol splits a symbol into the receiver type (empty for a function)
// and the name of the function or method,
// dropping everything the compiler and runtime add to them:
//   - "[...]" in place of type arguments;
//   - "-rangeN" for the body of a range-over-func loop;
//   - ".funcN" and ".N" for a closure;
//   - ".N" after "init", which distinguishes init functions of the package.
func splitSymbol(symbol string) (recv, fn string) {
	elems := strings.Split(strings.ReplaceAll(symbol, "[...]", ""), ".")
	for i := range elems {
		elems[i], _, _ = strings.Cut(elems[i], "-")
	}
	if len(elems) == 1 {
		return "", elems[0]
	}
	// Functions have no pointer receiver, so "(*T).func1" is always a method.
	isPtrMethod := strings.HasPrefix(elems[0], "(*")
	isNumbered := isNumber(strings.TrimPrefix(elems[1], "func"))
	if isNumbered && !isPtrMethod {
		return "", elems[0]
	}
	return elems[0], elems[1]
}
