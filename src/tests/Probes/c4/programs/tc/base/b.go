package base

type impl struct{ N int }

func (i impl) Get() int { return i.N }

type Server = impl

func Make(n int) Server { return impl{n} }
