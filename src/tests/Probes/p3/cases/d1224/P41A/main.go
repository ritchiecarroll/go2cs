// A type named as a package that the program reaches through another one: locals and parameters of the type's name,
// a generic type, a package other than main.
package main

import (
	"errors"
	"fmt"
	"maps"
	"os"
	"slices"

	"P41A/lib"
)

type fs struct{ root string }

func (f *fs) stat() (os.FileInfo, error) { return os.Stat(f.root) }

func mode(fi os.FileInfo) os.FileMode { return fi.Mode() & os.ModeDir }

// local has a variable of the type's name beside the alias of the package.
func local() string {
	fs := &fs{"."}
	fi, err := fs.stat()
	var info os.FileInfo = fi
	var entries []os.DirEntry
	return fmt.Sprint(info.IsDir(), err, fs.root, mode(info), len(entries))
}

func param(fs *fs, fi os.FileInfo) string {
	var pe *os.PathError
	_, err := os.Stat(fs.root + "/nowhere/at/all")
	return fmt.Sprint(fs.root, fi.IsDir(), errors.As(err, &pe), pe.Op, errors.Is(err, os.ErrNotExist))
}

type iter[T any] struct{ items []T }

func (it iter[T]) all() func(func(T) bool) {
	return func(yield func(T) bool) {
		for _, x := range it.items {
			if !yield(x) {
				return
			}
		}
	}
}

func keys(m map[string]int) []string {
	it := iter[string]{slices.Sorted(maps.Keys(m))}
	seq := maps.Values(m)
	n := 0
	for v := range seq {
		n += v
	}
	return append(slices.Collect(it.all()), fmt.Sprint(n))
}

func main() {
	fi, _ := os.Stat(".")
	fmt.Println(1, local(), param(&fs{"."}, fi))
	fmt.Println(2, keys(map[string]int{"b": 2, "a": 1}), fmt.Sprintf("%T", fs{}), fmt.Sprintf("%T", iter[int]{}))
	t := lib.New(".")
	info, err := t.Info()
	var pe *os.PathError
	fmt.Println(3, info.IsDir(), err, t.Modes(info, fi), errors.As(lib.Missing, &pe), pe.Path, fmt.Sprintf("%T", lib.Missing))
}
