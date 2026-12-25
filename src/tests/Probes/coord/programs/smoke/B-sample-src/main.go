package main

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"sort"
)

func main() {
	fmt.Println("GOOS =", runtime.GOOS)

	dir, err := os.MkdirTemp("", "relsmoke")
	if err != nil {
		fmt.Println("MkdirTemp error:", err)
		return
	}
	defer os.RemoveAll(dir)

	for _, name := range []string{"b.txt", "a.txt"} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(name), 0o644); err != nil {
			fmt.Println("WriteFile error:", err)
			return
		}
	}

	entries, err := os.ReadDir(dir)
	if err != nil {
		fmt.Println("ReadDir error:", err)
		return
	}
	var names []string
	for _, e := range entries {
		names = append(names, e.Name())
	}
	sort.Strings(names)
	fmt.Println("ReadDir =", names)

	data, err := os.ReadFile(filepath.Join(dir, "a.txt"))
	fmt.Println("ReadFile =", string(data), err)

	// The sort forms whose converted bodies once called themselves (each xSlice.Sort() is `{ Sort(x) }`
	// in Go, which C# bound back to the method itself): every method form, and the bare call form.
	ints := sort.IntSlice{3, 1, 2}
	ints.Sort()
	floats := sort.Float64Slice{2.5, -1, 0.5}
	floats.Sort()
	strs := sort.StringSlice{"c", "a", "b"}
	strs.Sort()
	bare := []string{"z", "x", "y"}
	sort.Sort(sort.StringSlice(bare))
	fmt.Println("Sort =", ints, floats, strs, bare)

	// Which file of each tag's pair compiled: the converter's default tag set and the Go baseline must agree.
	fmt.Println("BuildTag =", buildModeSafe, buildModePurego, buildModeNoasm)
}
