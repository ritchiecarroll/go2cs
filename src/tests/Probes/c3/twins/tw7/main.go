package main

import (
	"fmt"
	"os"
	"strings"
	"sync"
	"sync/atomic"
	"time"
	"tw7/lib"
)

var (
	wg  sync.WaitGroup
	sum atomic.Int64
)

func dosleep()            { defer wg.Done(); sum.Add(int64(lib.Sleep())) }
func dochanRecv()         { defer wg.Done(); sum.Add(int64(lib.ChanRecv())) }
func dochanRecvOK()       { defer wg.Done(); sum.Add(int64(lib.ChanRecvOK())) }
func dochanSend()         { defer wg.Done(); sum.Add(int64(lib.ChanSend())) }
func dochanRange()        { defer wg.Done(); sum.Add(int64(lib.ChanRange())) }
func dosel()              { defer wg.Done(); sum.Add(int64(lib.Sel())) }
func doselTimeout()       { defer wg.Done(); sum.Add(int64(lib.SelTimeout())) }
func doselSend()          { defer wg.Done(); sum.Add(int64(lib.SelSend())) }
func domutex()            { defer wg.Done(); sum.Add(int64(lib.Mutex())) }
func dorwmutex()          { defer wg.Done(); sum.Add(int64(lib.Rwmutex())) }
func docond()             { defer wg.Done(); sum.Add(int64(lib.Cond())) }
func dowaitgroup()        { defer wg.Done(); sum.Add(int64(lib.Waitgroup())) }
func dowgGo()             { defer wg.Done(); sum.Add(int64(lib.WgGo())) }
func doonce()             { defer wg.Done(); sum.Add(int64(lib.Once())) }
func doctx()              { defer wg.Done(); sum.Add(int64(lib.Ctx())) }
func dotimer()            { defer wg.Done(); sum.Add(int64(lib.Timer())) }
func doticker()           { defer wg.Done(); sum.Add(int64(lib.Ticker())) }
func doclosure()          { defer wg.Done(); sum.Add(int64(lib.Closure())) }
func doclosureNow()       { defer wg.Done(); sum.Add(int64(lib.ClosureNow())) }
func doclosureCapture()   { defer wg.Done(); sum.Add(int64(lib.ClosureCapture())) }
func dofuncParam()        { defer wg.Done(); sum.Add(int64(lib.FuncParam())) }
func dofuncField()        { defer wg.Done(); sum.Add(int64(lib.FuncField())) }
func dofuncMap()          { defer wg.Done(); sum.Add(int64(lib.FuncMap())) }
func dofuncNamed()        { defer wg.Done(); sum.Add(int64(lib.FuncNamed())) }
func dofuncReturned()     { defer wg.Done(); sum.Add(int64(lib.FuncReturned())) }
func domethodValue()      { defer wg.Done(); sum.Add(int64(lib.MethodValue())) }
func domethodExpr()       { defer wg.Done(); sum.Add(int64(lib.MethodExpr())) }
func doptrMethod()        { defer wg.Done(); sum.Add(int64(lib.PtrMethod())) }
func dovalMethod()        { defer wg.Done(); sum.Add(int64(lib.ValMethod())) }
func doiface()            { defer wg.Done(); sum.Add(int64(lib.Iface())) }
func doifaceVal()         { defer wg.Done(); sum.Add(int64(lib.IfaceVal())) }
func doifacePtrVal()      { defer wg.Done(); sum.Add(int64(lib.IfacePtrVal())) }
func doifaceEmbed()       { defer wg.Done(); sum.Add(int64(lib.IfaceEmbed())) }
func doifaceWide()        { defer wg.Done(); sum.Add(int64(lib.IfaceWide())) }
func doifaceMarked()      { defer wg.Done(); sum.Add(int64(lib.IfaceMarked())) }
func doifaceMarkedVal()   { defer wg.Done(); sum.Add(int64(lib.IfaceMarkedVal())) }
func doifaceGo()          { defer wg.Done(); sum.Add(int64(lib.IfaceGo())) }
func doifaceFunc()        { defer wg.Done(); sum.Add(int64(lib.IfaceFunc())) }
func dopromoted()         { defer wg.Done(); sum.Add(int64(lib.Promoted())) }
func dopromotedPtr()      { defer wg.Done(); sum.Add(int64(lib.PromotedPtr())) }
func doifacePromoted()    { defer wg.Done(); sum.Add(int64(lib.IfacePromoted())) }
func doifacePromotedPtr() { defer wg.Done(); sum.Add(int64(lib.IfacePromotedPtr())) }
func doifaceArg()         { defer wg.Done(); sum.Add(int64(lib.IfaceArg())) }
func dotypeSwitch()       { defer wg.Done(); sum.Add(int64(lib.TypeSwitch())) }
func doassert()           { defer wg.Done(); sum.Add(int64(lib.Assert())) }
func dogeneric()          { defer wg.Done(); sum.Add(int64(lib.Generic())) }
func dogenericIface()     { defer wg.Done(); sum.Add(int64(lib.GenericIface())) }
func dogenericMethod()    { defer wg.Done(); sum.Add(int64(lib.GenericMethod())) }
func dogenericIfaceOf()   { defer wg.Done(); sum.Add(int64(lib.GenericIfaceOf())) }
func dodeferWait()        { defer wg.Done(); sum.Add(int64(lib.DeferWait())) }
func dodeferClosure()     { defer wg.Done(); sum.Add(int64(lib.DeferClosure())) }
func dorecovered()        { defer wg.Done(); sum.Add(int64(lib.Recovered())) }
func donamed()            { defer wg.Done(); sum.Add(int64(lib.Named())) }
func dotuple()            { defer wg.Done(); sum.Add(int64(lib.Tuple())) }
func doargOrder()         { defer wg.Done(); sum.Add(int64(lib.ArgOrder())) }
func docond2()            { defer wg.Done(); sum.Add(int64(lib.Cond2())) }
func doforCond()          { defer wg.Done(); sum.Add(int64(lib.ForCond())) }
func doswitchInit()       { defer wg.Done(); sum.Add(int64(lib.SwitchInit())) }
func dolabel()            { defer wg.Done(); sum.Add(int64(lib.Label())) }
func dorangeInt()         { defer wg.Done(); sum.Add(int64(lib.RangeInt())) }
func dorangeSlice()       { defer wg.Done(); sum.Add(int64(lib.RangeSlice())) }
func dorangeMap()         { defer wg.Done(); sum.Add(int64(lib.RangeMap())) }
func dorangeFuncBody()    { defer wg.Done(); sum.Add(int64(lib.RangeFuncBody())) }
func dovariadic()         { defer wg.Done(); sum.Add(int64(lib.Variadic())) }
func dorecursive()        { defer wg.Done(); sum.Add(int64(lib.Recursive())) }
func dopipe()             { defer wg.Done(); sum.Add(int64(lib.Pipe())) }
func dobufio()            { defer wg.Done(); sum.Add(int64(lib.Bufio())) }
func doscanner()          { defer wg.Done(); sum.Add(int64(lib.Scanner())) }
func docopy()             { defer wg.Done(); sum.Add(int64(lib.Copy())) }
func donetPipe()          { defer wg.Done(); sum.Add(int64(lib.NetPipe())) }
func dofprintf()          { defer wg.Done(); sum.Add(int64(lib.Fprintf())) }
func doarray()            { defer wg.Done(); sum.Add(int64(lib.Array())) }
func dostructLit()        { defer wg.Done(); sum.Add(int64(lib.StructLit())) }
func domapLit()           { defer wg.Done(); sum.Add(int64(lib.MapLit())) }
func docompound()         { defer wg.Done(); sum.Add(int64(lib.Compound())) }
func doindex()            { defer wg.Done(); sum.Add(int64(lib.Index())) }
func doptrParam()         { defer wg.Done(); sum.Add(int64(lib.PtrParam())) }
func dosortLess()         { defer wg.Done(); sum.Add(int64(lib.SortLess())) }
func domapFunc()          { defer wg.Done(); sum.Add(int64(lib.MapFunc())) }
func doafterFunc()        { defer wg.Done(); sum.Add(int64(lib.AfterFunc())) }
func dogoClosure()        { defer wg.Done(); sum.Add(int64(lib.GoClosure())) }
func dobytesView()        { defer wg.Done(); sum.Add(int64(lib.BytesView())) }

func threads() string {
	b, _ := os.ReadFile("/proc/self/status")
	_, t, _ := strings.Cut(string(b), "Threads:\t")
	t, _, _ = strings.Cut(t, "\n")
	return t
}
func main() {
	for _, name := range os.Args[1:] {
		sum.Store(0)
		for range 1000 {
			wg.Add(1)
			switch name {
			case "sleep":
				go dosleep()
			case "chanRecv":
				go dochanRecv()
			case "chanRecvOK":
				go dochanRecvOK()
			case "chanSend":
				go dochanSend()
			case "chanRange":
				go dochanRange()
			case "sel":
				go dosel()
			case "selTimeout":
				go doselTimeout()
			case "selSend":
				go doselSend()
			case "mutex":
				go domutex()
			case "rwmutex":
				go dorwmutex()
			case "cond":
				go docond()
			case "waitgroup":
				go dowaitgroup()
			case "wgGo":
				go dowgGo()
			case "once":
				go doonce()
			case "ctx":
				go doctx()
			case "timer":
				go dotimer()
			case "ticker":
				go doticker()
			case "closure":
				go doclosure()
			case "closureNow":
				go doclosureNow()
			case "closureCapture":
				go doclosureCapture()
			case "funcParam":
				go dofuncParam()
			case "funcField":
				go dofuncField()
			case "funcMap":
				go dofuncMap()
			case "funcNamed":
				go dofuncNamed()
			case "funcReturned":
				go dofuncReturned()
			case "methodValue":
				go domethodValue()
			case "methodExpr":
				go domethodExpr()
			case "ptrMethod":
				go doptrMethod()
			case "valMethod":
				go dovalMethod()
			case "iface":
				go doiface()
			case "ifaceVal":
				go doifaceVal()
			case "ifacePtrVal":
				go doifacePtrVal()
			case "ifaceEmbed":
				go doifaceEmbed()
			case "ifaceWide":
				go doifaceWide()
			case "ifaceMarked":
				go doifaceMarked()
			case "ifaceMarkedVal":
				go doifaceMarkedVal()
			case "ifaceGo":
				go doifaceGo()
			case "ifaceFunc":
				go doifaceFunc()
			case "promoted":
				go dopromoted()
			case "promotedPtr":
				go dopromotedPtr()
			case "ifacePromoted":
				go doifacePromoted()
			case "ifacePromotedPtr":
				go doifacePromotedPtr()
			case "ifaceArg":
				go doifaceArg()
			case "typeSwitch":
				go dotypeSwitch()
			case "assert":
				go doassert()
			case "generic":
				go dogeneric()
			case "genericIface":
				go dogenericIface()
			case "genericMethod":
				go dogenericMethod()
			case "genericIfaceOf":
				go dogenericIfaceOf()
			case "deferWait":
				go dodeferWait()
			case "deferClosure":
				go dodeferClosure()
			case "recovered":
				go dorecovered()
			case "named":
				go donamed()
			case "tuple":
				go dotuple()
			case "argOrder":
				go doargOrder()
			case "cond2":
				go docond2()
			case "forCond":
				go doforCond()
			case "switchInit":
				go doswitchInit()
			case "label":
				go dolabel()
			case "rangeInt":
				go dorangeInt()
			case "rangeSlice":
				go dorangeSlice()
			case "rangeMap":
				go dorangeMap()
			case "rangeFuncBody":
				go dorangeFuncBody()
			case "variadic":
				go dovariadic()
			case "recursive":
				go dorecursive()
			case "pipe":
				go dopipe()
			case "bufio":
				go dobufio()
			case "scanner":
				go doscanner()
			case "copy":
				go docopy()
			case "netPipe":
				go donetPipe()
			case "fprintf":
				go dofprintf()
			case "array":
				go doarray()
			case "structLit":
				go dostructLit()
			case "mapLit":
				go domapLit()
			case "compound":
				go docompound()
			case "index":
				go doindex()
			case "ptrParam":
				go doptrParam()
			case "sortLess":
				go dosortLess()
			case "mapFunc":
				go domapFunc()
			case "afterFunc":
				go doafterFunc()
			case "goClosure":
				go dogoClosure()
			case "bytesView":
				go dobytesView()
			}
		}
		time.Sleep(400 * time.Millisecond)
		t := threads()
		wg.Wait()
		fmt.Println(name, sum.Load())
		fmt.Fprintln(os.Stderr, name, t)
	}
}
