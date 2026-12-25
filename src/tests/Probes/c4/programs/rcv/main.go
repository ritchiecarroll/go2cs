package main

func n() {}

type HF func()

func use(f func())           { f() }
func use2(f func() func())   { f()() }
func use3(f func(HF) HF)     { f(n)() }

func a() {
	use(func() {
		defer func() { panic(1) }()
	})
}

func b() func() {
	return func() {
		defer func() { panic(2) }()
	}
}

func c() {
	use2(func() func() {
		return func() {
			defer func() { panic(3) }()
		}
	})
}

func d() {
	use3(func(next HF) HF {
		return HF(func() {
			defer func() { panic(4) }()
			next()
		})
	})
}

func e() {
	x := func() {
		defer func() { panic(5) }()
	}
	x()
}

func f() {
	use3(func(next HF) HF {
		return func() {
			defer func() { panic(6) }()
			next()
		}
	})
}

func g() HF {
	return HF(func() {
		defer func() { panic(7) }()
	})
}

func h() {
	use(func() {
		func() {
			defer func() { panic(8) }()
		}()
	})
}

func main() { a(); b(); c(); d(); e(); f(); g(); h() }
