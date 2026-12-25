# Common Go text of a generated module: show, guard, the hit channel.
HEAD='''package main

import (
	"fmt"
	"reflect"
	"strings"
)

var hits = make(chan string, 1024)

func hit(s string) { hits <- s }

func nop() {}

func drain() {
	for len(hits) > 0 {
		<-hits
	}
}

func str(v any) string {
	rv := reflect.ValueOf(v)
	if !rv.IsValid() {
		return "nil"
	}
	switch rv.Kind() {
	case reflect.Func:
		s := fmt.Sprintf("%T", v)
		if rv.Type().NumIn() == 0 {
			for _, o := range rv.Call(nil) {
				s += " => " + str(o.Interface())
			}
		}
		return s
	case reflect.Chan:
		s := fmt.Sprintf("%T", v)
		if rv.Len() > 0 {
			if o, ok := rv.Recv(); ok {
				s += " <- " + str(o.Interface())
			}
		}
		return s
	}
	return fmt.Sprintf("%T %v", v, v)
}

func show(id string, vs ...any) {
	s := id
	for _, v := range vs {
		s += " | " + str(v)
	}
	fmt.Println(s)
}

func arrays(t reflect.Type, depth int) string {
	if depth > 4 {
		return ""
	}
	s := ""
	switch t.Kind() {
	case reflect.Array:
		s = fmt.Sprint("[", t.Len(), "]") + arrays(t.Elem(), depth+1)
	case reflect.Slice, reflect.Pointer, reflect.Chan:
		s = arrays(t.Elem(), depth+1)
	case reflect.Map:
		s = arrays(t.Key(), depth+1) + arrays(t.Elem(), depth+1)
	case reflect.Func:
		var p []string
		for i := range t.NumIn() {
			p = append(p, arrays(t.In(i), depth+1))
		}
		p = append(p, ">")
		for i := range t.NumOut() {
			p = append(p, arrays(t.Out(i), depth+1))
		}
		s = "(" + strings.Join(p, ",") + ")"
	}
	return s
}

func step(id string, f func() string) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println(id, "PANIC", r)
		}
	}()
	fmt.Println(id, f())
}

func guard(id string, f func()) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println(id, "PANIC", r)
		}
	}()
	drain()
	f()
}
'''
import os,sys
def write(dirn,name,chunks,calls,extra=None):
  """chunks: list of Go declarations text; calls: list of (id, func)"""
  os.makedirs(dirn,exist_ok=True)
  for f in os.listdir(dirn):
    if f.endswith('.go'): os.remove(f'{dirn}/{f}')
  open(f'{dirn}/go.mod','w').write(f'module example.com/{name}\n\ngo 1.26\n')
  open(f'{dirn}/main.go','w').write(HEAD+'\nfunc main() {\n'+''.join(f'\trun{i}()\n' for i in range(0,len(calls),200))+'}\n'+''.join(f'\nfunc run{i}() {{\n'+''.join(f'\tguard("{a}", {b})\n' for a,b in calls[i:i+200])+'}\n' for i in range(0,len(calls),200)))
  for i in range(0,len(chunks),40):
    t='\n'.join(chunks[i:i+40]); imp=[p for p in ('fmt','reflect','strings','sort','errors') if p+'.' in t]
    open(f'{dirn}/c{i:04d}.go','w').write('package main\n\n'+('import (\n'+''.join(f'\t"{p}"\n' for p in imp)+')\n\n' if imp else '')+t)
def excluded(path):
  return set(open(path).read().split()) if path and os.path.exists(path) else set()
