// Package dotted has a dot in the last element of its path,
// which the compiler escapes in function names.
package dotted

import (
	"reflect"

	"github.com/powerman/reflectx"
)

type local struct{}

// ReflectPkgPath returns the path of this package as reported by reflect.
func ReflectPkgPath() string { return reflect.TypeFor[local]().PkgPath() }

// CallerPkgPath returns the path of this package as reported by reflectx.
func CallerPkgPath() string { return reflectx.CallerPkgPath(0) }

// CallerPkg returns the last element of the path of this package as reported by reflectx.
func CallerPkg() string { return reflectx.CallerPkg(0) }
