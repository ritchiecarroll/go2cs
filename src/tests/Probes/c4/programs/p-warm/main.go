package main

import (
	"errors"
	"fmt"
	"os"
	"reflect"
	"runtime"
	"strings"
	"sync"
	"time"
	"unsafe"
)

var _ = unsafe.Pointer(nil)

func main() {
	var m sync.Mutex
	m.Lock()
	fmt.Println(reflect.TypeOf(1), runtime.GOOS, time.Second, strings.ToUpper("a"), errors.New("x"), len(os.Args))
}
