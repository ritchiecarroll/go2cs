// Package mid hands a pointer type parameter on to lib.
package mid

import (
	"fmt"

	"go2cs/P3Z3/lib"
)

// Ptr takes a T whose pointer has the method.
func Ptr[T any, PT interface {
	*T
	fmt.Stringer
}](v T) string {
	return lib.Name(PT(&v)) + lib.Ext(PT(&v))
}
