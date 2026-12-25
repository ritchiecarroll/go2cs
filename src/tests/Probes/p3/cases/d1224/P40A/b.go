package main

import (
	"fmt"

	"P40A/other/ersatz"
	e3 "P40A/third/ersatz"
)

func other(x any) (ersatz.Return, bool) { r, ok := x.(ersatz.Return); return r, ok }

func third(x any) (e3.Return, bool) { r, ok := x.(e3.Return); return r, ok }

func b() {
	r, ok := other(8)
	r3, ok3 := third(nil)
	var rt e3.Ret = impl{}
	_, isRet := any(impl{}).(e3.Ret)
	_, notRet := any(1).(e3.Ret)
	var any1 ersatz.Ret = 9
	var mk e3.Mark = 10
	fmt.Println(5, r, ok, r3, ok3, rt.Ret(), isRet, notRet, any1, mk+1, ersatz.Of(1), e3.Of(1), []ersatz.Return{1, "a"}, e3.Rows{2}, ersatz.Rows{3}, ersatz.Text("x")+"y", e3.Text("z"))
}
