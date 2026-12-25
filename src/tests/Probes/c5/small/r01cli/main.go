package main

import (
	"bufio"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"sort"
	"strconv"
	"strings"
)

type Priority int

const (
	Low Priority = iota + 1
	Medium
	High
)

func (p Priority) String() string { return [...]string{"", "low", "medium", "high"}[p] }
func (p *Priority) Set(s string) error {
	for i := Low; i <= High; i++ {
		if i.String() == s {
			*p = i
			return nil
		}
	}
	return fmt.Errorf("invalid priority %q", s)
}

type Todo struct {
	ID    int
	Title string
	Done  bool
	Pri   Priority
	Tags  []string
	Subs  []*Todo
}
type TodoList struct {
	todos  []Todo
	nextID int
	undo   []func()
}
type command struct {
	name, help string
	run        func(l *TodoList, args []string, w io.Writer) error
}

var errUsage = errors.New("usage")
var commands []command

func init() {
	commands = []command{
		{"add", "add <title>", cmdAdd},
		{"done", "done <id>", func(l *TodoList, args []string, w io.Writer) error {
			t, err := l.find(args)
			if err != nil {
				return err
			}
			old := t.Done
			t.Done = true
			l.undo = append(l.undo, func() { t.Done = old })
			fmt.Fprintln(w, "done:", t.Title)
			return nil
		}},
		{name: "rm", help: "rm <id>", run: (*TodoList).remove},
		{"list", "list", cmdList},
		{"undo", "undo", func(l *TodoList, _ []string, w io.Writer) error {
			if n := len(l.undo); n > 0 {
				l.undo[n-1]()
				l.undo = l.undo[:n-1]
				return nil
			}
			return errors.New("nothing to undo")
		}},
	}
}
func (l *TodoList) find(args []string) (*Todo, error) {
	if len(args) != 1 {
		return nil, errUsage
	}
	id, err := strconv.Atoi(args[0])
	if err != nil {
		return nil, fmt.Errorf("bad id: %w", err)
	}
	for i := range l.todos {
		if t := &l.todos[i]; t.ID == id {
			return t, nil
		}
	}
	return nil, fmt.Errorf("no todo #%d", id)
}
func (l *TodoList) remove(args []string, w io.Writer) error {
	t, err := l.find(args)
	if err != nil {
		return err
	}
	saved := append([]Todo{}, l.todos...)
	for i := range l.todos {
		if l.todos[i].ID == t.ID {
			fmt.Fprintf(w, "removed %q\n", t.Title)
			l.todos = append(l.todos[:i], l.todos[i+1:]...)
			break
		}
	}
	l.undo = append(l.undo, func() { l.todos = saved })
	return nil
}
func cmdAdd(l *TodoList, args []string, w io.Writer) error {
	fs := flag.NewFlagSet("add", flag.ContinueOnError)
	fs.SetOutput(w)
	pri := Medium
	fs.Var(&pri, "p", "priority")
	tags := fs.String("t", "", "comma separated `tags`")
	n := fs.Int("n", 1, "copies")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if fs.NArg() == 0 {
		return errUsage
	}
	for ; *n > 0; *n-- {
		l.nextID++
		t := Todo{ID: l.nextID, Title: strings.Join(fs.Args(), " "), Pri: pri}
		if *tags != "" {
			t.Tags = strings.Split(*tags, ",")
		}
		l.todos = append(l.todos, t)
	}
	return nil
}
func cmdList(l *TodoList, args []string, w io.Writer) error {
	ts := make([]*Todo, len(l.todos))
	for i := range l.todos {
		ts[i] = &l.todos[i]
	}
	sort.SliceStable(ts, func(i, j int) bool { return ts[i].Pri > ts[j].Pri })
	for _, t := range ts {
		mark := ' '
		if t.Done {
			mark = 'x'
		}
		fmt.Fprintf(w, "[%c] #%-2d %-12.12s %-6s %v\n", mark, t.ID, t.Title, t.Pri, t.Tags)
	}
	return nil
}

func dispatch(l *TodoList, line string, w io.Writer) (err error) {
	f := strings.Fields(line)
	if len(f) == 0 {
		return nil
	}
	for _, c := range commands {
		if c.name != f[0] {
			continue
		}
		if err = c.run(l, f[1:], w); errors.Is(err, errUsage) {
			return fmt.Errorf("%w: %s", errUsage, c.help)
		}
		return
	}
	return fmt.Errorf("unknown command %q", f[0])
}

const script = `add -p high -t home,work write the report now
add buy milk
add -p urgent x
add -n 2 dup
add
done 2
done two
done 99
list
rm 1
rm
undo
undo
undo
undo
fly

list
add -zz`

func main() {
	l := new(TodoList)
	out := bufio.NewWriter(os.Stdout)
	defer out.Flush()
	r := bufio.NewReader(strings.NewReader(script))
	for no := 1; ; no++ {
		line, err := r.ReadString('\n')
		if e := dispatch(l, strings.TrimSpace(line), out); e != nil {
			fmt.Fprintf(out, "%d: error: %v\n", no, e)
		}
		if err != nil {
			if err != io.EOF {
				panic(err)
			}
			break
		}
	}
}
