package lib

type Any = any

var V = struct{ A any }{1}

var W []struct{ A interface{} }

type Holder struct{ F struct{ B byte } }

func Make() any  { return []struct{ A any }{{2}} }
func MakeI() any { return []struct{ A interface{} }{{3}} }

func Take(x struct{ A interface{} }) any { return x.A }

func Is(v any) bool {
	_, ok := v.([]struct{ A interface{} })
	return ok
}

func One() any { return []struct{ N Any }{{1}} }

func IsOne(v any) bool {
	_, ok := v.([]struct{ N Any })
	return ok
}

func Solo() any { return []struct{ S any }{{1}} }

func IsSolo(v any) bool {
	_, ok := v.([]struct{ S any })
	return ok
}
