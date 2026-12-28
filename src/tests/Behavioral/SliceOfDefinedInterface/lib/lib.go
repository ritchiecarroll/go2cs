package lib

import "fmt"

type Any interface{}
type Args []Any

func IsArgs(v any) string {
	_, plain := v.([]Any)
	_, named := v.(Args)
	return fmt.Sprint(plain, named)
}
