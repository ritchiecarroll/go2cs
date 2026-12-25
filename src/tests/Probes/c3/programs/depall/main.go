package main

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"math"
	"os"
	"reflect"
	"runtime"
	"slices"
	"sort"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"
	"unsafe"
)

func main() {
	var b bytes.Buffer
	_ = binary.Write(&b, binary.LittleEndian, int32(1))
	j, _ := json.Marshal(map[string]int{"a": 1})
	fmt.Println(string(j), errors.New("x"), io.EOF, slices.Sorted(maps.Keys(map[int]int{1: 2})), math.Pi, reflect.TypeOf(b), strconv.Itoa(3), strings.ToUpper("a"))
	var m sync.Mutex
	var a atomic.Int32
	m.Lock()
	a.Add(1)
	m.Unlock()
	sort.Ints([]int{2, 1})
	runtime.GC()
	_ = time.Now()
	fmt.Println(unsafe.Sizeof(1), len(os.Args), b.Len())
}
