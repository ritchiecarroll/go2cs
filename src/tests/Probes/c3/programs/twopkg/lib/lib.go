package lib

func Ptr() any { return &struct{ X int }{1} }

func IsPtr(a any) bool { _, ok := a.(*struct{ X int }); return ok }

func Val() any { return struct{ X int }{1} }

var Pub = &struct{ Y int }{1}

func Slice() any { return []struct{ S int }{{1}} }

func Map() any { return map[string]struct{ M int }{} }

func Named() any { return &N{1} }

type N struct{ X int }

func Rows() []struct{ R int } { return nil }
