package main

import "fmt"

func askPtr(a any) bool { _, ok := a.(*struct{ W [2]int }); return ok }
func makePtr() any      { return &struct{ W [2]int }{[2]int{1, 2}} }

func askVal(a any) bool { _, ok := a.(struct{ V [2]int }); return ok }
func makeVal() any      { return struct{ V [2]int }{[2]int{1, 2}} }

func askPlain(a any) bool { _, ok := a.(struct{ N int }); return ok }
func makePlain() any      { return struct{ N int }{1} }

func askPlainPtr(a any) bool { _, ok := a.(*struct{ P int }); return ok }
func makePlainPtr() any      { return &struct{ P int }{1} }

func askSwitch(a any) string {
	switch a.(type) {
	case struct{ S [2]string }:
		return "val"
	case *struct{ S [2]string }:
		return "ptr"
	}
	return "none"
}
func makeSwitch() any    { return struct{ S [2]string }{} }
func makeSwitchPtr() any { return &struct{ S [2]string }{} }

func askSlice(a any) bool { _, ok := a.([]struct{ L [2]int }); return ok }
func makeSlice() any      { return []struct{ L [2]int }{{}} }

func askMap(a any) bool { _, ok := a.(map[string]struct{ M [3]int }); return ok }
func makeMap() any      { return map[string]struct{ M [3]int }{} }

type T struct{}

func (T) Do([2]int) {}

func askIface(a any) bool { _, ok := a.(*interface{ Do([2]int) }); return ok }
func makeIface() any      { var x interface{ Do([2]int) } = T{}; return &x }

func askIfaceVal(a any) bool { _, ok := a.(interface{ Do([2]int) }); return ok }

func askPkg(a any) bool { _, ok := a.(struct{ G [2]int }); return ok }

var pkgVar = struct{ G [2]int }{[2]int{4, 5}}

func askPkgPtr(a any) bool { _, ok := a.(*struct{ H [2]int }); return ok }

var pkgPtr = &struct{ H [2]int }{}

func askNested(a any) bool { _, ok := a.(struct{ In struct{ Q [2]int } }); return ok }
func makeNested() any      { return struct{ In struct{ Q [2]int } }{} }

func askOther(a any) bool { _, ok := a.(*struct{ O [2]int }); return ok }

func askEmpty(a any) bool { _, ok := a.(struct{ E [2]struct{} }); return ok }
func makeEmpty() any      { return struct{ E [2]struct{} }{} }

func makeFirst() any       { return &struct{ F [2]int }{} }
func askSecond(a any) bool { _, ok := a.(*struct{ F [2]int }); return ok }

func functions() {
	fmt.Println("ptr", askPtr(makePtr()), "val", askVal(makeVal()))
	fmt.Println("plain", askPlain(makePlain()), "plainptr", askPlainPtr(makePlainPtr()))
	fmt.Println("switch", askSwitch(makeSwitch()), askSwitch(makeSwitchPtr()))
	fmt.Println("slice", askSlice(makeSlice()), "map", askMap(makeMap()))
	fmt.Println("iface", askIface(makeIface()), "ifaceval", askIfaceVal(T{}))
	fmt.Println("pkg", askPkg(pkgVar), "pkgptr", askPkgPtr(pkgPtr))
	fmt.Println("nested", askNested(makeNested()), "other file", askOther(makeOther()), "empty", askEmpty(makeEmpty()))
	fmt.Println("make first", askSecond(makeFirst()), "other file first", askEarlier(makeEarlier()))
	fmt.Println(func() (r any) {
		defer func() {
			if e := recover(); e != nil {
				r = "panic"
			}
		}()
		return *makePtr().(*struct{ W [2]int })
	}())
}

func makeEarlier() any { return &struct{ B [2]int }{} }
