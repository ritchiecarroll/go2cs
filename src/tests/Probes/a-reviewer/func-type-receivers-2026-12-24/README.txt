Three programs for methods of defined func types, each with Go's output.
fv1 (20 lines): value and pointer methods called through an interface that holds a pointer to a variable whose value is
     nil (func, map, chan, slice), and receivers without a name.
fv2 (12 lines): pointer methods of func types whose receiver has no name, in every way of declaring and calling them
     (blank and unnamed parameters, several results, variadic, generic func types, an alias, method values and
     expressions, defer and go).
fv3 (9 lines): an embedded pointer to a func variable that holds nil, one call a line.
With the seat "a pointer method of a func type may leave its receiver unnamed, and a nil func answers behind an
interface": fv2 12 of 12 as Go, fv1 19 of 20, fv3 5 of 9. What is left is one root: a VALUE method promoted through an
embedded *F whose func is nil (e.IsNil(), the same through an interface of e or &e, and as a method value) panics with a
nil dereference; e.F.IsNil() is right. go2cs 1.26.11.1 does not build fv1 (CS8337 on the unnamed receivers).
