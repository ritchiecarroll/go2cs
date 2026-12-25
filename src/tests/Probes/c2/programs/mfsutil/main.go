package main

import (
	"fmt"
	"os"

	"github.com/tonistiigi/fsutil"
)

func main() {
	d, _ := os.MkdirTemp("", "fs")
	defer os.RemoveAll(d)
	st, err := fsutil.Stat(d)
	fmt.Println(st.IsDir(), err)
	f, err := fsutil.NewFS(d)
	fmt.Println(f != nil, err)
}
