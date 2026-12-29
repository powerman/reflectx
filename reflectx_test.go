package reflectx_test

import (
	"testing"

	"github.com/powerman/check"

	"github.com/powerman/reflectx"
	dotted "github.com/powerman/reflectx/testdata/dotted.v1"
)

var initFuncName string

func init() { initFuncName = reflectx.CallerFuncName(0) }

var varClosureFuncName = func() string { return reflectx.CallerFuncName(0) }

type valRecv struct{}

func (valRecv) typeName() string { return reflectx.CallerTypeMethodName(0) }
func (valRecv) method() string   { return reflectx.CallerMethodName(0) }
func (valRecv) pkg() string      { return reflectx.CallerPkg(0) }

type ptrRecv struct{}

func (*ptrRecv) typeName() string { return reflectx.CallerTypeMethodName(0) }
func (*ptrRecv) method() string   { return reflectx.CallerMethodName(0) }
func (*ptrRecv) pkg() string      { return reflectx.CallerPkg(0) }

type genRecv[T any] struct{}

func (genRecv[T]) typeName() string     { return reflectx.CallerTypeMethodName(0) }
func (genRecv[T]) method() string       { return reflectx.CallerMethodName(0) }
func (*genRecv[T]) ptrTypeName() string { return reflectx.CallerTypeMethodName(0) }
func (*genRecv[T]) ptrMethod() string   { return reflectx.CallerMethodName(0) }

type rangeRecv struct{}

func (rangeRecv) typeName() (name string) {
	for range once {
		name = reflectx.CallerTypeMethodName(0)
	}
	return name
}

func (rangeRecv) method() (name string) {
	for range once {
		name = reflectx.CallerMethodName(0)
	}
	return name
}

type closureRecv struct{}

func (*closureRecv) sendTypeName(names chan<- string) {
	call(func() { names <- reflectx.CallerTypeMethodName(0) })
}

// call must not be inlined, otherwise the compiler inlines f too,
// and f does not become a separate function.
//
//go:noinline
func call(f func()) { f() }

// helperRecv has methods which get their names from the same line of a shared helper.
type helperRecv struct{}

func (helperRecv) first() string          { return inlinedHelper() }
func (helperRecv) second() string         { return inlinedHelper() }
func (helperRecv) firstNoInline() string  { return notInlinedHelper() }
func (helperRecv) secondNoInline() string { return notInlinedHelper() }

func inlinedHelper() string { return reflectx.CallerMethodName(1) }

//go:noinline
func notInlinedHelper() string { return reflectx.CallerMethodName(1) }

type pkgPathTest struct{}

func (pkgPathTest) callerPkgPath() string { return reflectx.CallerPkgPath(0) }

// Calls to reflectx from a top-level function have no receiver type,
// so TypeMethodName and MethodName must panic.
func topTypeName() string { return reflectx.CallerTypeMethodName(0) }
func topMethod() string   { return reflectx.CallerMethodName(0) }
func topFuncName() string { return reflectx.CallerFuncName(0) }

func topGenericFuncName[T any]() string { return reflectx.CallerFuncName(0) }

func topRangeFuncName() (name string) {
	for range once {
		name = reflectx.CallerFuncName(0)
	}
	return name
}

// once is an iterator: the compiler turns the body of a loop over it into a separate function.
func once(yield func() bool) { yield() }

func TestMethodsOf(tt *testing.T) {
	tt.Parallel()
	t := check.Must(tt)

	type testInterface interface {
		A()
		B()
	}
	methods := reflectx.MethodsOf(new(testInterface))
	t.Len(methods, 2)
	t.Equal(methods[0], "A")
	t.Equal(methods[1], "B")
}

func TestMethodsOfPanics(tt *testing.T) {
	tt.Parallel()
	t := check.Must(tt)

	const wantPanic = "^require pointer to interface$"
	t.PanicMatch(func() { reflectx.MethodsOf(nil) }, wantPanic)
	t.PanicMatch(func() { reflectx.MethodsOf("not a pointer to interface") }, wantPanic)
	t.PanicMatch(func() { reflectx.MethodsOf(struct{}{}) }, wantPanic)
}

func TestMethodsFor(tt *testing.T) {
	tt.Parallel()
	t := check.Must(tt)

	type testInterface interface {
		A()
		B()
	}
	methods := reflectx.MethodsFor[testInterface]()
	t.Len(methods, 2)
	t.Equal(methods[0], "A")
	t.Equal(methods[1], "B")
}

func TestMethodsForPanics(tt *testing.T) {
	tt.Parallel()
	t := check.Must(tt)

	type testInterface interface{ A() }

	const wantPanic = "^require interface type$"
	t.PanicMatch(func() { reflectx.MethodsFor[int]() }, wantPanic)
	t.PanicMatch(func() { reflectx.MethodsFor[struct{}]() }, wantPanic)
	t.PanicMatch(func() { reflectx.MethodsFor[*testInterface]() }, wantPanic)
}

func TestCallerPkg(tt *testing.T) {
	tt.Parallel()
	t := check.Must(tt)

	t.Equal(valRecv{}.pkg(), "reflectx_test")
	t.Equal((&ptrRecv{}).pkg(), "reflectx_test")
	t.Equal(dotted.CallerPkg(), "dotted.v1")
}

func TestCallerPkgPath(tt *testing.T) {
	tt.Parallel()
	t := check.Must(tt)

	t.HasSuffix(pkgPathTest{}.callerPkgPath(), "/reflectx_test")
	t.Equal(dotted.CallerPkgPath(), dotted.ReflectPkgPath())
}

func TestCallerMethodName(tt *testing.T) {
	tt.Parallel()
	t := check.Must(tt)

	t.Equal(valRecv{}.method(), "method")
	t.Equal((&ptrRecv{}).method(), "method")
	t.Equal(genRecv[int]{}.method(), "method")
	t.Equal((&genRecv[int]{}).ptrMethod(), "ptrMethod")
	t.Equal(rangeRecv{}.method(), "method")

	// From a closure inside a method — returns the enclosing method name.
	closure := func() string { return valRecv{}.method() }
	t.Equal(closure(), "method")
}

// Names are cached, so a repeated call must return the name of its own caller.
func TestCallerMethodName_repeated(tt *testing.T) {
	tt.Parallel()
	t := check.Must(tt)

	for range 2 {
		t.Equal(helperRecv{}.first(), "first")
		t.Equal(helperRecv{}.second(), "second")
		t.Equal(helperRecv{}.firstNoInline(), "firstNoInline")
		t.Equal(helperRecv{}.secondNoInline(), "secondNoInline")
		t.Panic(func() { reflectx.CallerMethodName(0) })
	}
}

func TestCallerMethodNamePanics(tt *testing.T) {
	tt.Parallel()
	t := check.Must(tt)

	t.Panic(func() { topMethod() })
	t.Panic(func() { reflectx.CallerMethodName(0) })
}

func TestCallerFuncName(tt *testing.T) {
	tt.Parallel()
	t := check.Must(tt)

	t.Equal(reflectx.CallerFuncName(0), "TestCallerFuncName")

	// From a top-level function — should NOT panic.
	t.Equal(topFuncName(), "topFuncName")
	t.Equal(topGenericFuncName[int](), "topGenericFuncName")
	t.Equal(topRangeFuncName(), "topRangeFuncName")
	t.Equal(initFuncName, "init")

	// From a closure — returns the enclosing function name.
	closure := func() string { return reflectx.CallerFuncName(0) }
	t.Equal(closure(), "TestCallerFuncName")
	t.Equal(varClosureFuncName(), "init")
}

func TestCallerTypeMethodName(tt *testing.T) {
	tt.Parallel()
	t := check.Must(tt)

	t.Equal(valRecv{}.typeName(), "valRecv.typeName")
	t.Equal((&ptrRecv{}).typeName(), "ptrRecv.typeName")
	t.Equal(genRecv[int]{}.typeName(), "genRecv.typeName")
	t.Equal((&genRecv[int]{}).ptrTypeName(), "genRecv.ptrTypeName")
	t.Equal(rangeRecv{}.typeName(), "rangeRecv.typeName")

	// A closure inside a function reports its enclosing context.
	closure := func() string { return valRecv{}.typeName() }
	t.Equal(closure(), "valRecv.typeName")
}

// The compiler creates a copy of a closure
// for each place where its enclosing function is inlined,
// and this place must not affect the reported name.
func TestCallerTypeMethodName_inlinedClosure(tt *testing.T) {
	tt.Parallel()
	t := check.Must(tt)

	names := make(chan string, 1)

	(&closureRecv{}).sendTypeName(names)
	t.Equal(<-names, "closureRecv.sendTypeName")

	// Here sendTypeName is inlined into a wrapper which the compiler creates for the go statement.
	go (&closureRecv{}).sendTypeName(names)
	t.Equal(<-names, "closureRecv.sendTypeName")
}

func TestCallerTypeMethodNamePanics(tt *testing.T) {
	tt.Parallel()
	t := check.Must(tt)

	t.Panic(func() { topTypeName() })
	t.Panic(func() { reflectx.CallerTypeMethodName(0) })
}

func TestCallerPkg_skip(tt *testing.T) {
	tt.Parallel()
	t := check.Must(tt)

	// skip=0 from test helper should return our test package.
	t.Equal(reflectx.CallerPkg(0), "reflectx_test")

	// From a helper function one frame up, skip=1 should also
	// still return the test package (the helper is in this package).
	checkPkg := func(skip int) string { return reflectx.CallerPkg(skip + 1) }
	t.Equal(checkPkg(0), "reflectx_test")
}

func TestCaller_skipExceedsStack(tt *testing.T) {
	tt.Parallel()
	t := check.Must(tt)

	const skip = 1000
	const wantPanic = "^skip exceeds the call stack$"
	t.PanicMatch(func() { reflectx.CallerPkg(skip) }, wantPanic)
	t.PanicMatch(func() { reflectx.CallerPkgPath(skip) }, wantPanic)
	t.PanicMatch(func() { reflectx.CallerFuncName(skip) }, wantPanic)
	t.PanicMatch(func() { reflectx.CallerMethodName(skip) }, wantPanic)
	t.PanicMatch(func() { reflectx.CallerTypeMethodName(skip) }, wantPanic)
}

func BenchmarkCallerMethodName(b *testing.B) {
	b.ReportAllocs()
	for b.Loop() {
		valRecv{}.method()
	}
}

func BenchmarkCallerMethodName_parallel(b *testing.B) {
	b.ReportAllocs()
	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			valRecv{}.method()
		}
	})
}
