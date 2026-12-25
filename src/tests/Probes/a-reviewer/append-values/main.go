// append-values: append in every place with every kind of value, on defined, generic and unnamed slices. One unit is one
// small body from units.txt (a line "### label", then Go statements that end in a return of a string); the generator wraps
// each in a function that recovers, so one panic does not end the run. A unit that does not build after conversion can be
// left out: go run . -skip=12,40 > main.go
package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

func main() {
	skip := map[int]bool{}

	for _, a := range os.Args[1:] {
		if v, ok := strings.CutPrefix(a, "-skip="); ok {
			for _, s := range strings.Split(v, ",") {
				if n, err := strconv.Atoi(strings.TrimSpace(s)); err == nil {
					skip[n] = true
				}
			}
		}
	}

	prelude, err := os.ReadFile("prelude.go.txt")

	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	file, err := os.Open("units.txt")

	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	defer file.Close()

	var body, calls strings.Builder
	id := 0
	open := false
	scanner := bufio.NewScanner(file)

	closeUnit := func() {
		if open {
			body.WriteString("}\n\n")
			open = false
		}
	}

	skipping := false

	for scanner.Scan() {
		line := scanner.Text()

		if label, ok := strings.CutPrefix(line, "### "); ok {
			closeUnit()
			id++
			skipping = skip[id]

			if skipping {
				continue
			}

			fmt.Fprintf(&body, "func u%04d() (out string) {\n\tdefer func() {\n\t\tif r := recover(); r != nil {\n\t\t\tout = fmt.Sprint(\"PANIC \", r)\n\t\t}\n\t}()\n", id)
			fmt.Fprintf(&calls, "\tfmt.Printf(\"%%04d %%s | %%s\\n\", %d, %q, u%04d())\n", id, label, id)
			open = true
			continue
		}

		if open && !skipping && strings.TrimSpace(line) != "" {
			body.WriteString("\t" + line + "\n")
		}
	}

	closeUnit()
	fmt.Print(string(prelude), "\n", body.String(), "func main() {\n", calls.String(), "}\n")
}
