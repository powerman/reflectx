package reflectx

import (
	"reflect"
	"strconv"
	"strings"
)

func listMethods(typ reflect.Type) []string {
	names := make([]string, typ.NumMethod())
	for i := range typ.NumMethod() {
		names[i] = typ.Method(i).Name
	}
	return names
}

// trimMajorVersion removes the major version suffix from a module path:
// "/vN", or ".vN" for gopkg.in.
func trimMajorVersion(modulePath string) string {
	sep := "/v"
	if strings.HasPrefix(modulePath, "gopkg.in/") {
		sep = ".v"
	}
	pos := strings.LastIndex(modulePath, sep)
	if pos == -1 || !isNumber(modulePath[pos+len(sep):]) {
		return modulePath
	}
	return modulePath[:pos]
}

func isNumber(s string) bool {
	_, err := strconv.Atoi(s)
	return err == nil
}
