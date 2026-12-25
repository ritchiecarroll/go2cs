package main

import (
	"bytes"
	"context"
	"crypto/subtle"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"html/template"
	"io"
	"io/ioutil"
	"iter"
	"log"
	"maps"
	"math"
	"math/big"
	"math/bits"
	"math/cmplx"
	"math/rand"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"reflect"
	"regexp"
	"runtime"
	"runtime/debug"
	"runtime/pprof"
	"runtime/trace"
	"slices"
	"sort"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"testing"
	"text/tabwriter"
	"time"
	"unique"
	"unsafe"
)

var _ iter.Seq[int]
var _ sync.Mutex
var _ atomic.Int32
var _ syscall.Errno
var _ testing.T
var _ tabwriter.Writer
var _ template.HTML
var _ exec.Cmd
var _ big.Int
var _ *regexp.Regexp
var _ unsafe.Pointer
var _ = []any{bytes.NewReader, context.Background, subtle.ConstantTimeEq, binary.Size, json.Marshal, errors.New, io.EOF, ioutil.ReadAll, log.Println, math.Pi, bits.Len, cmplx.Abs, rand.Int, os.Exit, signal.Notify, filepath.Join, reflect.TypeOf, runtime.GC, debug.FreeOSMemory, pprof.Profiles, trace.IsEnabled, sort.Ints, strconv.Itoa, strings.ToUpper, time.Now, unique.Make[int]}

func main() {
	fmt.Println(slices.Sorted(maps.Keys(map[int]int{1: 1})))
}
