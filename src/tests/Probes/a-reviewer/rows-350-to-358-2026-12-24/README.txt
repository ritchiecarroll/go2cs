Programs for the rows of the night of 2026-12-23 to 24. Each folder is one Go module; go-output.txt is what `go run .`
prints (three equal runs); train-output.txt, where present, is what the converted program printed at the train.

ri2  reflect between two interface types (Implements, AssignableTo, ConvertibleTo, Set, Convert, Call, Append,
     SetMapIndex, Send, errors.As). 57 lines. Train: 6 off. Lines A3/A4, R3/R4, ChBoth/ChSend, ChSend/ChRecv say true
     where Go says false: the method comparison does not see an array's length or a channel's direction.
ri3  encoders and templates over interface-typed fields, elements and keys (json, xml, gob, text/template). 39 lines.
     Train: all as Go. Before the row: the three omitzero lines off.
ns1  p := new(T) with *p = x on the next line: 22 forms for 12 type arguments. 264 lines. Train: all as Go.
     go2cs 1.26.11.1: 198 off (every form for the nine type arguments that hold an array).
lt1  unnamed structs over a function's own type. 17 lines. Train: all as Go. go2cs 1.26.11.1 does not build it.
fd2  defined func types over arrays, %T and reflect. 37 lines. Train: 19 off (26 before the rows, 32 at 1.26.11.1);
     what stays is the length of an unnamed array that reaches reflect through a type argument, a generic instance
     or a method value, printed [?].
