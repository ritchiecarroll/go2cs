package main

import (
	"bufio"
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"reflect"
	"strings"
)

// ReflectSizedArrayNamedElem guards reflect building an array whose ELEMENT is a named array type:
// [2]quad, where `type quad [4]int32`.
//
// A reflect descriptor for [2]quad carries both lengths, [2, 4]: the outer 2 belongs to the unnamed
// array and the 4 to quad's own declaration. reflect.New and reflect.Zero size the value from that
// cargo one level at a time. At the named element the walk must stop: quad is its own type, built
// from its own declaration, never an array<int32> built from the cargo. Each arm prints the outer
// length, every element's length and the value itself, then writes one element through reflect and
// reads it back as a [2]quad.
//
// An arm that fails here can end the process with an error recover() cannot see, so the program
// re-runs itself once per arm and prints, for each, the child's stdout, the first line of its stderr
// and its exit status.

type quad [4]int32

var arms = []struct {
	name string
	typ  func() reflect.Type
	zero bool
}{
	{"a: New of TypeOf([2]quad{})", func() reflect.Type { return reflect.TypeOf([2]quad{}) }, false},
	{"b: Zero of TypeOf([2]quad{})", func() reflect.Type { return reflect.TypeOf([2]quad{}) }, true},
	{"c: New of ArrayOf(2, TypeOf(quad{}))", func() reflect.Type { return reflect.ArrayOf(2, reflect.TypeOf(quad{})) }, false},
	{"d: Zero of ArrayOf(2, TypeOf(quad{}))", func() reflect.Type { return reflect.ArrayOf(2, reflect.TypeOf(quad{})) }, true},
	{"e: New of TypeOf([][2]quad{{}}).Elem()", func() reflect.Type { return reflect.TypeOf([][2]quad{{}}).Elem() }, false},
	{"f: Zero of TypeOf([][2]quad{{}}).Elem()", func() reflect.Type { return reflect.TypeOf([][2]quad{{}}).Elem() }, true},
	{"g: New of TypeOf((*[2]quad)(nil)).Elem()", func() reflect.Type { return reflect.TypeOf((*[2]quad)(nil)).Elem() }, false},
	{"h: Zero of TypeOf((*[2]quad)(nil)).Elem()", func() reflect.Type { return reflect.TypeOf((*[2]quad)(nil)).Elem() }, true},
}

func main() {
	if arm := os.Getenv("SIZED_ARRAY_NAMED_ELEM_ARM"); arm != "" {
		if arm == "i" {
			makeSlice()
			return
		}
		for _, a := range arms {
			if a.name[:1] == arm {
				child(a.typ(), a.zero)
			}
		}
		return
	}

	for _, a := range arms {
		parent(a.name)
	}
	parent("i: MakeSlice of TypeOf([]quad{}), length 2")
}

func child(t reflect.Type, zero bool) {
	var v reflect.Value
	if zero {
		v = reflect.Zero(t)
	} else {
		v = reflect.New(t).Elem()
	}
	fmt.Printf("type %v len %d elem lens %d %d\n", v.Type(), v.Len(), v.Index(0).Len(), v.Index(1).Len())
	fmt.Printf("value %v\n", v.Interface())
	if zero {
		return
	}
	v.Index(1).Index(3).SetInt(7)
	got := v.Interface().([2]quad)
	fmt.Printf("after write %v, [1][3] = %d\n", got, got[1][3])
}

func makeSlice() {
	v := reflect.MakeSlice(reflect.TypeOf([]quad{}), 2, 2)
	fmt.Printf("type %v len %d elem lens %d %d\n", v.Type(), v.Len(), v.Index(0).Len(), v.Index(1).Len())
	v.Index(1).Index(3).SetInt(7)
	got := v.Interface().([]quad)
	fmt.Printf("after write %v, [1][3] = %d\n", got, got[1][3])
}

func parent(name string) {
	cmd := exec.Command(os.Args[0])
	cmd.Env = append(os.Environ(), "SIZED_ARRAY_NAMED_ELEM_ARM="+name[:1])
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	err := cmd.Run()

	code := 0
	if exit, ok := err.(*exec.ExitError); ok {
		code = exit.ExitCode()
	} else if err != nil {
		code = -1
	}

	fmt.Println("== arm", name)
	for _, line := range strings.Split(strings.TrimRight(stdout.String(), "\n"), "\n") {
		if line != "" {
			fmt.Println("  stdout:", line)
		}
	}

	first := ""
	if scanner := bufio.NewScanner(&stderr); scanner.Scan() {
		first = scanner.Text()
	}
	fmt.Println("  stderr first line:", first)
	fmt.Println("  exit status:", code)
}
