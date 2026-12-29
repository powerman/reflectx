package reflectx

import (
	"testing"

	"github.com/powerman/check"
)

func TestPkgPath(t *testing.T) {
	t.Parallel()

	tests := []struct {
		given     string
		want      string
		wantPanic bool
	}{
		{"", "", true},
		{"bad", "", true},
		{"main.main", "main", false},
		{"main.f", "main", false},
		{"main.f.func1", "main", false},
		{"main.f.func2", "main", false},
		{"main.f.func2.1", "main", false},
		{"main.f.func2.1.1", "main", false},
		{"main.f.func3", "main", false},
		{"main.T.m", "main", false},
		{"main.T.m.func1", "main", false},
		{"main.T.m.func2", "main", false},
		{"main.T.m.func2.1", "main", false},
		{"main.(*T).M", "main", false},
		{"github.com/powerman/whoami/subpkg.F", "github.com/powerman/whoami/subpkg", false},
		{"github.com/powerman/whoami/subpkg.F.func1", "github.com/powerman/whoami/subpkg", false},
		{"github.com/powerman/whoami/subpkg.F.func2", "github.com/powerman/whoami/subpkg", false},
		{"github.com/powerman/whoami/subpkg.F.func2.1", "github.com/powerman/whoami/subpkg", false},
		{"github.com/powerman/whoami/subpkg.(*T).M", "github.com/powerman/whoami/subpkg", false},
		{"github.com/powerman/whoami/subpkg.(*T).M.func1", "github.com/powerman/whoami/subpkg", false},
		{"github.com/powerman/whoami/subpkg.(*T).M.func2", "github.com/powerman/whoami/subpkg", false},
		{"github.com/powerman/whoami/subpkg.(*T).M.func2.1", "github.com/powerman/whoami/subpkg", false},
		{"main.init", "main", false},
		{"main.init.0", "main", false},
		{"main.init.0.func1", "main", false},
		{"main.init.func1", "main", false},
		{"main.F[...]", "main", false},
		{"main.F[...].func1", "main", false},
		{"main.G[...].M", "main", false},
		{"main.(*G[...]).M", "main", false},
		{"main.(*G[...]).M[...].func1", "main", false},
		{"main.f-range1", "main", false},
		{"main.f-range1.1", "main", false},
		{"main.(*T).M-range1", "main", false},
		{"main.(*T).M-range1.1-range1", "main", false},
		{"example.com/yaml%2ev3.F", "example.com/yaml.v3", false},
		{"example.com/yaml%252ev3.F.func1", "example.com/yaml.v3", false},
		{"example.com/a-b.c/d-range1.F", "example.com/a-b.c/d-range1", false},
	}
	for _, tc := range tests {
		t.Run(tc.given, func(tt *testing.T) {
			tt.Parallel()
			t := check.Must(tt)
			if tc.wantPanic {
				t.Panic(func() { pkgPath(tc.given) })
			} else {
				t.Equal(pkgPath(tc.given), tc.want)
			}
		})
	}
}

func TestPkgName(t *testing.T) {
	t.Parallel()

	modules := map[string]bool{
		"example.com/foo/v2":  true,
		"example.com/bar":     true,
		"example.com/dot.v2":  true,
		"example.com/x/video": true,
		"gopkg.in/yaml.v3":    true,
	}
	tests := []struct {
		given     string
		want      string
		wantPanic bool
	}{
		{"", "", true},
		{"bad", "", true},
		{"main.main", "main", false},
		{"main.f", "main", false},
		{"main.f.func1", "main", false},
		{"main.f.func2", "main", false},
		{"main.f.func2.1", "main", false},
		{"main.f.func2.1.1", "main", false},
		{"main.f.func3", "main", false},
		{"main.T.m", "main", false},
		{"main.T.m.func1", "main", false},
		{"main.T.m.func2", "main", false},
		{"main.T.m.func2.1", "main", false},
		{"main.(*T).M", "main", false},
		{"github.com/powerman/whoami/subpkg.F", "subpkg", false},
		{"github.com/powerman/whoami/subpkg.F.func1", "subpkg", false},
		{"github.com/powerman/whoami/subpkg.F.func2", "subpkg", false},
		{"github.com/powerman/whoami/subpkg.F.func2.1", "subpkg", false},
		{"github.com/powerman/whoami/subpkg.(*T).M", "subpkg", false},
		{"github.com/powerman/whoami/subpkg.(*T).M.func1", "subpkg", false},
		{"github.com/powerman/whoami/subpkg.(*T).M.func2", "subpkg", false},
		{"github.com/powerman/whoami/subpkg.(*T).M.func2.1", "subpkg", false},
		{"main.init", "main", false},
		{"main.init.0", "main", false},
		{"main.init.0.func1", "main", false},
		{"main.init.func1", "main", false},
		{"main.F[...]", "main", false},
		{"main.F[...].func1", "main", false},
		{"main.G[...].M", "main", false},
		{"main.(*G[...]).M", "main", false},
		{"main.(*G[...]).M[...].func1", "main", false},
		{"main.f-range1", "main", false},
		{"main.f-range1.1", "main", false},
		{"main.(*T).M-range1", "main", false},
		{"main.(*T).M-range1.1-range1", "main", false},
		{"example.com/yaml%2ev3.F", "yaml.v3", false},
		{"example.com/yaml%252ev3.F.func1", "yaml.v3", false},
		{"example.com/a-b.c/d-range1.F", "d-range1", false},
		{"example.com/foo/v2.F", "foo", false},
		{"example.com/foo/v2_test.F", "foo_test", false},
		{"example.com/foo/v2/v2.F", "v2", false},
		{"example.com/foo/v2/api/v2.F", "v2", false},
		{"example.com/bar.F", "bar", false},
		{"example.com/bar_test.F", "bar_test", false},
		{"example.com/bar/v2.F", "v2", false},
		{"example.com/dot%2ev2.F", "dot.v2", false},
		{"example.com/x/video.F", "video", false},
		{"gopkg.in/yaml%2ev3.F", "yaml", false},
		{"gopkg.in/yaml%2ev3_test.F", "yaml_test", false},
		{"gopkg.in/unknown%2ev3.F", "unknown.v3", false},
	}
	for _, tc := range tests {
		t.Run(tc.given, func(tt *testing.T) {
			tt.Parallel()
			t := check.Must(tt)
			if tc.wantPanic {
				t.Panic(func() { pkgName(tc.given, modules) })
			} else {
				t.Equal(pkgName(tc.given, modules), tc.want)
			}
		})
	}
}

func TestTypeMethodName(t *testing.T) {
	t.Parallel()

	tests := []struct {
		given     string
		want      string
		wantPanic bool
	}{
		{"", "", true},
		{"bad", "", true},
		{"main.main", "", true},
		{"main.f", "", true},
		{"main.f.func1", "", true},
		{"main.f.func2", "", true},
		{"main.f.func2.1", "", true},
		{"main.f.func2.1.1", "", true},
		{"main.f.func3", "", true},
		{"main.T.m", "T.m", false},
		{"main.T.m.func1", "T.m", false},
		{"main.T.m.func2", "T.m", false},
		{"main.T.m.func2.1", "T.m", false},
		{"main.(*T).M", "(*T).M", false},
		{"github.com/powerman/whoami/subpkg.F", "", true},
		{"github.com/powerman/whoami/subpkg.F.func1", "", true},
		{"github.com/powerman/whoami/subpkg.F.func2", "", true},
		{"github.com/powerman/whoami/subpkg.F.func2.1", "", true},
		{"github.com/powerman/whoami/subpkg.(*T).M", "(*T).M", false},
		{"github.com/powerman/whoami/subpkg.(*T).M.func1", "(*T).M", false},
		{"github.com/powerman/whoami/subpkg.(*T).M.func2", "(*T).M", false},
		{"github.com/powerman/whoami/subpkg.(*T).M.func2.1", "(*T).M", false},
		{"main.init", "", true},
		{"main.init.0", "", true},
		{"main.init.0.func1", "", true},
		{"main.init.func1", "", true},
		{"main.F[...]", "", true},
		{"main.F[...].func1", "", true},
		{"main.G[...].M", "G.M", false},
		{"main.(*G[...]).M", "(*G).M", false},
		{"main.(*G[...]).M[...].func1", "(*G).M", false},
		{"main.f-range1", "", true},
		{"main.f-range1.1", "", true},
		{"main.(*T).M-range1", "(*T).M", false},
		{"main.(*T).M-range1.1-range1", "(*T).M", false},
		{"example.com/yaml%2ev3.F", "", true},
		{"example.com/yaml%252ev3.F.func1", "", true},
		{"example.com/a-b.c/d-range1.F", "", true},
		{"main.f.1", "", true},
		{"main.T.m.1", "T.m", false},
		{"main.T.func1", "", true},
		{"main.T.func1x", "T.func1x", false},
		{"main.(*T).func1", "(*T).func1", false},
	}
	for _, tc := range tests {
		t.Run(tc.given, func(tt *testing.T) {
			tt.Parallel()
			t := check.Must(tt)
			if tc.wantPanic {
				t.Panic(func() { typeMethodName(tc.given) })
			} else {
				t.Equal(typeMethodName(tc.given), tc.want)
			}
		})
	}
}

func TestMethodName(t *testing.T) {
	t.Parallel()

	tests := []struct {
		given     string
		want      string
		wantPanic bool
	}{
		{"", "", true},
		{"bad", "", true},
		{"main.main", "", true},
		{"main.f", "", true},
		{"main.f.func1", "", true},
		{"main.f.func2", "", true},
		{"main.f.func2.1", "", true},
		{"main.f.func2.1.1", "", true},
		{"main.f.func3", "", true},
		{"main.T.m", "m", false},
		{"main.T.m.func1", "m", false},
		{"main.T.m.func2", "m", false},
		{"main.T.m.func2.1", "m", false},
		{"main.(*T).M", "M", false},
		{"github.com/powerman/whoami/subpkg.F", "", true},
		{"github.com/powerman/whoami/subpkg.F.func1", "", true},
		{"github.com/powerman/whoami/subpkg.F.func2", "", true},
		{"github.com/powerman/whoami/subpkg.F.func2.1", "", true},
		{"github.com/powerman/whoami/subpkg.(*T).M", "M", false},
		{"github.com/powerman/whoami/subpkg.(*T).M.func1", "M", false},
		{"github.com/powerman/whoami/subpkg.(*T).M.func2", "M", false},
		{"github.com/powerman/whoami/subpkg.(*T).M.func2.1", "M", false},
		{"main.init", "", true},
		{"main.init.0", "", true},
		{"main.init.0.func1", "", true},
		{"main.init.func1", "", true},
		{"main.F[...]", "", true},
		{"main.F[...].func1", "", true},
		{"main.G[...].M", "M", false},
		{"main.(*G[...]).M", "M", false},
		{"main.(*G[...]).M[...].func1", "M", false},
		{"main.f-range1", "", true},
		{"main.f-range1.1", "", true},
		{"main.(*T).M-range1", "M", false},
		{"main.(*T).M-range1.1-range1", "M", false},
		{"example.com/yaml%2ev3.F", "", true},
		{"example.com/yaml%252ev3.F.func1", "", true},
		{"example.com/a-b.c/d-range1.F", "", true},
		{"main.f.1", "", true},
		{"main.T.m.1", "m", false},
		{"main.T.func1", "", true},
		{"main.T.func1x", "func1x", false},
		{"main.(*T).func1", "func1", false},
	}
	for _, tc := range tests {
		t.Run(tc.given, func(tt *testing.T) {
			tt.Parallel()
			t := check.Must(tt)
			if tc.wantPanic {
				t.Panic(func() { methodName(tc.given) })
			} else {
				t.Equal(methodName(tc.given), tc.want)
			}
		})
	}
}

func TestFuncName(t *testing.T) {
	t.Parallel()

	tests := []struct {
		given     string
		want      string
		wantPanic bool
	}{
		{"", "", true},
		{"bad", "", true},
		{"main.main", "main", false},
		{"main.f", "f", false},
		{"main.f.func1", "f", false},
		{"main.f.func2", "f", false},
		{"main.f.func2.1", "f", false},
		{"main.f.func2.1.1", "f", false},
		{"main.f.func3", "f", false},
		{"main.T.m", "m", false},
		{"main.T.m.func1", "m", false},
		{"main.T.m.func2", "m", false},
		{"main.T.m.func2.1", "m", false},
		{"main.(*T).M", "M", false},
		{"github.com/powerman/whoami/subpkg.F", "F", false},
		{"github.com/powerman/whoami/subpkg.F.func1", "F", false},
		{"github.com/powerman/whoami/subpkg.F.func2", "F", false},
		{"github.com/powerman/whoami/subpkg.F.func2.1", "F", false},
		{"github.com/powerman/whoami/subpkg.(*T).M", "M", false},
		{"github.com/powerman/whoami/subpkg.(*T).M.func1", "M", false},
		{"github.com/powerman/whoami/subpkg.(*T).M.func2", "M", false},
		{"github.com/powerman/whoami/subpkg.(*T).M.func2.1", "M", false},
		{"main.init", "init", false},
		{"main.init.0", "init", false},
		{"main.init.0.func1", "init", false},
		{"main.init.func1", "init", false},
		{"main.F[...]", "F", false},
		{"main.F[...].func1", "F", false},
		{"main.G[...].M", "M", false},
		{"main.(*G[...]).M", "M", false},
		{"main.(*G[...]).M[...].func1", "M", false},
		{"main.f-range1", "f", false},
		{"main.f-range1.1", "f", false},
		{"main.(*T).M-range1", "M", false},
		{"main.(*T).M-range1.1-range1", "M", false},
		{"example.com/yaml%2ev3.F", "F", false},
		{"example.com/yaml%252ev3.F.func1", "F", false},
		{"example.com/a-b.c/d-range1.F", "F", false},
		{"main.f.1", "f", false},
		{"main.T.m.1", "m", false},
		{"main.T.func1", "T", false},
		{"main.T.func1x", "func1x", false},
		{"main.(*T).func1", "func1", false},
	}
	for _, tc := range tests {
		t.Run(tc.given, func(tt *testing.T) {
			tt.Parallel()
			t := check.Must(tt)
			if tc.wantPanic {
				t.Panic(func() { funcName(tc.given) })
			} else {
				t.Equal(funcName(tc.given), tc.want)
			}
		})
	}
}

func TestStripTypeRef(t *testing.T) {
	t.Parallel()

	tests := []struct {
		given string
		want  string
	}{
		{"T.M", "T.M"},
		{"(*T).M", "T.M"},
		{"(*PackageType).Method", "PackageType.Method"},
		{"Func.func1", "Func.func1"},
		{"T.m.func1", "T.m.func1"},
		{"", ""},
	}
	for _, tc := range tests {
		t.Run(tc.given, func(tt *testing.T) {
			tt.Parallel()
			t := check.Must(tt)
			t.Equal(stripTypeRef(tc.given), tc.want)
		})
	}
}
