package main

import "fmt"

// A struct FIELD whose type is a VARIADIC func type — the go/build Context shape
// (`JoinPath func(elem ...string) string`, build.go:84). The field's declared type must render
// structurally (the string display path destroyed the ellipsis: `Func<.@string, @string>`,
// CS1031), a func literal and a named function must assign to it, and calls through the field
// must accept loose args, an empty tail, and a spread.

type Context struct {
	Name     string
	JoinPath func(elem ...string) string
	Log      func(format string, args ...any)
}

// slashJoin is a named variadic function assigned to the field (method-group conversion).
func slashJoin(elem ...string) string {
	joined := ""

	for i, e := range elem {
		if i > 0 {
			joined += "/"
		}

		joined += e
	}

	return joined
}

func (c *Context) join(elem ...string) string {
	if c.JoinPath != nil {
		return c.JoinPath(elem...)
	}

	return slashJoin(elem...)
}

func main() {
	// Composite-literal initialization: a func literal in one field, a named func in another.
	ctxt := Context{
		Name:     "demo",
		JoinPath: slashJoin,
		Log: func(format string, args ...any) {
			fmt.Printf(format+"\n", args...)
		},
	}

	// Loose args through the field.
	fmt.Println(ctxt.JoinPath("a", "b", "c"))

	// Empty variadic call through the field.
	fmt.Println(ctxt.JoinPath() == "")

	// Spread through the field (the go/build `ctxt.joinPath(elem...)` shape).
	parts := []string{"x", "y"}
	fmt.Println(ctxt.join(parts...))

	// Reassign the field with a literal; nil-check the other.
	ctxt.JoinPath = func(elem ...string) string {
		return fmt.Sprint(len(elem))
	}
	fmt.Println(ctxt.JoinPath("p", "q"))

	ctxt.Log("%s:%d", ctxt.Name, 3)
	ctxt.Log("done")

	namedLists()
}

// A named list whose element is a variadic func type, hclog's
// `type ExcludeFuncs []func(level Level, msg string, args ...interface{}) bool`: the declaration spells the element too.

type Level int

type Filters []func(level Level, msg string, args ...interface{}) bool

func (fs Filters) Any(level Level, msg string, args ...interface{}) bool {
	for _, f := range fs {
		if f(level, msg, args...) {
			return true
		}
	}

	return false
}

func always(level Level, msg string, args ...interface{}) bool { return true }

func (l Level) above(level Level, msg string, args ...interface{}) bool { return level > l }

type Pair [2]func(elem ...string) string

type Counters []map[string]func(values ...int) int

type Runners []func(run func(values ...*int), values ...[]int)

type Table [][]func(values ...any)

func namedLists() {
	filters := Filters{
		func(level Level, msg string, args ...interface{}) bool { return level > 3 },
		func(level Level, msg string, args ...interface{}) bool { return len(args) == 2 },
	}
	fmt.Println(filters.Any(1, "a"), filters.Any(4, "b"), filters.Any(1, "c", 1, "d"), Filters(nil).Any(9, "e"))

	filters = append(filters, func(level Level, msg string, args ...interface{}) bool { return msg == "f" })
	filters = append(filters, always, Level(7).above)
	one := filters[0]
	filters = append(filters, one)
	fmt.Println(len(filters), filters[2](1, "f"), filters[3](1, "g"), filters[4](8, "h", 1), filters[5](1, "i"))

	var pair Pair
	pair[1] = slashJoin
	fmt.Println(pair[0] == nil, pair[1]("m", "n"))

	counters := Counters{{"len": func(values ...int) int { return len(values) }}}
	fmt.Println(counters[0]["len"](1, 2, 3))

	runners := Runners{func(run func(values ...*int), values ...[]int) {
		run(&values[0][1], nil)
	}}
	runners[0](func(values ...*int) { fmt.Println(len(values), *values[0]) }, []int{5, 6})

	table := Table{{func(values ...any) { fmt.Println(values...) }}}
	table[0][0]("x", 1, nil)
}
