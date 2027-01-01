// What go2cs writes between a caller and a method is no frame: the shape witness that a call through a type parameter with a
// pointer term takes, and the lambda that reflect hands out for a method. A logger that looks for its caller found main.Info at
// line 1 there, and main.global::go.IGoMethodSet.ᴛMethod.func0. A call through reflect has two frames in Go, Value.call and
// Value.Call, and one from a func of MakeFunc has none.
//
// The frames have names and no lines here, since those of reflect's own code are lines of a file written by hand in C#. The
// program runs itself a second time, where .NET compiles every method optimized from its first call.
package main

import (
	"fmt"
	"os"
	"os/exec"
	"reflect"
	"runtime"
	"strings"
	"text/template"
)

//go:noinline
func who(msg string) {
	pc := make([]uintptr, 40)
	fs := runtime.CallersFrames(pc[:runtime.Callers(2, pc)])
	var s []string
	for {
		f, more := fs.Next()
		if f.Function == "runtime.main" || !more {
			break
		}
		name := f.Function
		if strings.HasPrefix(name, "text/template.") { // one name for the template's own frames
			name = "text/template"
		}
		if len(s) == 0 || s[len(s)-1] != name {
			s = append(s, name)
		}
	}
	fmt.Println(msg, strings.Join(s, " < "))
}

type Sink interface{ Info(msg string) int }

type Ref struct{ n int }

//go:noinline
func (r *Ref) Info(msg string) int { who(msg); return r.n }

//go:noinline
func (r *Ref) Many(msg string, _ ...int) int { who(msg); return r.n }

type Val struct{ n int }

//go:noinline
func (v Val) Info(msg string) int { who(msg); return v.n }

type Emb struct{ *Ref }

//go:noinline
func callP[E any, P interface {
	*E
	Sink
}](p P) int {
	return p.Info("a pointer term") + p.Info("again")
}

//go:noinline
func callT[T Sink](t T) int { return t.Info("a type parameter") }

type List[E any, P interface {
	*E
	Sink
}] struct{ all []P }

//go:noinline
func (l *List[E, P]) each() {
	for _, p := range l.all {
		p.Info("a method of a generic type")
	}
}

//go:noinline
func plain(msg string) { who(msg) }

//go:noinline
func many(msg string, _ ...int) { who(msg) }

func values(s string, more ...any) []reflect.Value {
	v := []reflect.Value{reflect.ValueOf(s)}
	for _, m := range more {
		v = append(v, reflect.ValueOf(m))
	}
	return v
}

func main() {
	r := &Ref{1}
	fmt.Println(callP(r), callT(r), callT(Val{2}))
	(&List[Ref, *Ref]{[]*Ref{r}}).each()

	reflect.ValueOf(r).MethodByName("Info").Call(values("pointer receiver"))
	reflect.ValueOf(Val{2}).MethodByName("Info").Call(values("value receiver"))
	reflect.ValueOf(Emb{r}).MethodByName("Info").Call(values("promoted"))
	reflect.ValueOf(r).MethodByName("Many").Call(values("variadic", 1, 2))
	reflect.ValueOf(r).MethodByName("Many").CallSlice(values("variadic, CallSlice", []int{1, 2}))
	f := reflect.ValueOf(r).MethodByName("Info").Interface().(func(string) int)
	f("a func from Interface")
	m, _ := reflect.TypeOf(r).MethodByName("Info")
	m.Func.Call(append([]reflect.Value{reflect.ValueOf(r)}, values("Type.Method")...))
	var s Sink = r
	reflect.ValueOf(&s).Elem().MethodByName("Info").Call(values("interface"))
	reflect.ValueOf(plain).Call(values("function"))
	reflect.ValueOf(many).Call(values("variadic function", 1))
	reflect.ValueOf(r.Info).Call(values("method value"))
	reflect.ValueOf(func(s string) { who(s) }).Call(values("literal"))
	made := reflect.MakeFunc(reflect.TypeOf(plain), func(a []reflect.Value) []reflect.Value { who(a[0].String()); return nil })
	made.Interface().(func(string))("MakeFunc")
	made.Call(values("MakeFunc, Call"))

	template.Must(template.New("t").Parse("{{.Info \"template\"}}\n")).Execute(os.Stdout, r)

	if os.Getenv("GENERATED_CALLERS") != "" {
		return
	}
	exe, err := os.Executable()
	if err != nil {
		fmt.Println(err)
		return
	}
	cmd := exec.Command(exe)
	cmd.Env = append(os.Environ(), "GENERATED_CALLERS=1", "DOTNET_TieredCompilation=0")
	out, err := cmd.CombinedOutput()
	fmt.Println("optimized", err)
	fmt.Print(string(out))
}
