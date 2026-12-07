namespace go;

using fmt = fmt_package;
using time = time_package;

partial class main_package {

partial interface stringer {
    @string String();
}

partial interface area {
    nint Area();
}

partial struct sq {
    internal nint s;
}

internal static nint Area(this ref sq q) { return q.s * q.s; }

partial struct holder {
    public any E;
}

partial struct wide {
    public nint A, B, C, D, E, F, G, H;
    public any X;
}

internal static void main() {
    stringer s = new time_Durationᴠstringer(((time.Duration)5));
    var p = Ꮡ(new sq(2));
    area a = new sqжarea(p);

    var ma = GoReflect.WithMapKeyDims(new map<array<any>, nint>{}, 1);
    ma[array<any>([s])] = 1;
    ma[array<any>([a])] = 2;
    fmt.Println("array element:", ma[array<any>([(time.Duration)5])], ma[array<any>([p.OrTypedNil()])], len(ma));
    ma[array<any>([(time.Duration)5])] = 3;
    ma[array<any>([p.OrTypedNil()])] = 4;
    fmt.Println("array element, stored bare:", ma[array<any>([s])], ma[array<any>([a])], len(ma));

    var mh = new map<holder, nint>{};
    mh[new holder(s)] = 1;
    mh[new holder(a)] = 2;
    fmt.Println("struct field:", mh[new holder((time.Duration)5)], mh[new holder(p.OrTypedNil())], len(mh));

    var mw = new map<wide, nint>{};
    mw[new wide(X: s)] = 1;
    mw[new wide(A: 1, X: a)] = 2;
    fmt.Println("wide struct field:", mw[new wide(X: ((time.Duration)5))], mw[new wide(A: 1, X: p.OrTypedNil())], len(mw));

    var mi = new map<any, nint>{};
    mi[s] = 1;
    mi[a] = 2;
    mi[array<any>([s])] = 3;
    fmt.Println("interface key:", mi[((time.Duration)5)], mi[p.OrTypedNil()], mi[array<any>([(time.Duration)5])], len(mi));

    fmt.Println("equal:", array<any>([s]) == array<any>([(time.Duration)5]), new holder(a) == new holder(p.OrTypedNil()), AreEqual(((any)s), ((any)((time.Duration)5))));
}

} // end main_package
