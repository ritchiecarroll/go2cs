global using dynamic = object;

namespace go;

using fmt = fmt_package;
using lib = AnonStructAssertFieldTypes.lib_package;
using other = AnonStructAssertFieldTypes.other_package;
using AnonStructAssertFieldTypes;

partial class main_package {

partial struct names /*[]@string*/;

internal partial struct leaf_type_Next /*dyn*/ {
    public nint Val;
}

internal partial struct leaf_type /*dyn*/ {
    public nint Val;
    public ж<leaf_type_Next> Next;
}

internal static any leaf() {
    return new leaf_type(Val: 1);
}

internal partial struct nils_type_S /*dyn*/ {
    public nint A;
}

internal partial struct nils_type_F /*dyn*/ {
    public nint B;
}

internal partial struct nils_type /*dyn*/ {
    public nint N;
    public slice<nils_type_S> S;
    public map<@string, nils_type_S> M;
    public map<nils_type_S, @string> K;
    public channel<nils_type_S> C;
    public Func<nils_type_S, nils_type_F> F;
    public ж<ж<nils_type_S>> P;
    public /*[2]*/ slice<array<nils_type_S>> D;
}

internal static any nils() {
    return new nils_type(N: 2);
}

internal partial struct grid_type_G /*dyn*/ {
    public nint N;
}

internal partial struct grid_type /*dyn*/ {
    public array<array<grid_type_G>> G = new(2, () => new(3));
    public array<names> L = new(2);
}

internal static any grid() {
    return new grid_type(new array<grid_type_G>[]{array<grid_type_G>([new(1), new(2), new(3)]), array<grid_type_G>([new(4), new(5), new(6)])}.array(), array<names>([slice<@string>(["a"]), slice<@string>(["b"])]));
}

internal partial struct nilsInside_type_A_Next /*dyn*/ {
    public nint N;
}

internal partial struct nilsInside_type_A /*dyn*/ {
    public nint N;
    public ж<nilsInside_type_A_Next> Next;
}

internal partial struct nilsInside_type /*dyn*/ {
    public array<nilsInside_type_A> A = new(2);
}

internal static any nilsInside() {
    return new nilsInside_type(array<nilsInside_type_A>([new(N: 1), new(N: 2)])
    );
}

internal partial struct arrayOfSlices_type_A /*dyn*/ {
    public nint N;
}

internal partial struct arrayOfSlices_type /*dyn*/ {
    public array<slice<arrayOfSlices_type_A>> A = new(2);
}

internal static any arrayOfSlices() { return new arrayOfSlices_type(); }
internal partial struct keyed_type /*dyn*/ {
    public map</*[2]*/ array<nint>, @string> M;
}

internal static any keyed() { return new keyed_type(GoReflect.WithMapKeyDims(new map<array<nint>, @string>{[array<nint>([1, 2])] = "k"}, 2)); }
internal partial struct definedAny_type /*dyn*/ {
    public dynamic V;
}

internal static any definedAny() { return new definedAny_type((nint)5); }

internal partial struct main_type_Next /*dyn*/ {
    public nint Val;
}

internal partial struct main_type /*dyn*/ {
    public nint Val;
    public ж<main_type_Next> Next;
}

internal partial struct main_typeᴛ1_Next /*dyn*/ {
    public nint Other;
}

internal partial struct main_typeᴛ1 /*dyn*/ {
    public nint Val;
    public ж<main_typeᴛ1_Next> Next;
}

internal partial struct main_typeᴛ2 /*dyn*/ {
    public nint Val;
    public slice<main_type_Next> Next;
}

internal partial struct main_typeᴛ3_S /*dyn*/ {
    public nint A;
}

internal partial struct main_typeᴛ3 /*dyn*/ {
    public nint N;
    public slice<main_typeᴛ3_S> S;
    public map<@string, main_typeᴛ3_S> M;
    public map<main_typeᴛ3_S, @string> K;
    public channel<main_typeᴛ3_S> C;
    public Func<main_typeᴛ3_S, nils_type_F> F;
    public ж<ж<main_typeᴛ3_S>> P;
    public /*[2]*/ slice<array<main_typeᴛ3_S>> D;
}

internal partial struct main_typeᴛ4_G /*dyn*/ {
    public nint N;
}

internal partial struct main_typeᴛ4 /*dyn*/ {
    public array<array<main_typeᴛ4_G>> G = new(2, () => new(3));
    public array<names> L = new(2);
}

internal partial struct main_typeᴛ5 /*dyn*/ {
    public array<array<main_typeᴛ4_G>> G = new(3, () => new(2));
    public array<names> L = new(2);
}

internal partial struct main_typeᴛ6_A /*dyn*/ {
    public nint N;
    public ж<main_typeᴛ4_G> Next;
}

internal partial struct main_typeᴛ6 /*dyn*/ {
    public array<main_typeᴛ6_A> A = new(2);
}

internal partial struct main_typeᴛ7 /*dyn*/ {
    public array<slice<main_typeᴛ4_G>> A = new(2);
}

internal partial struct main_typeᴛ8 /*dyn*/ {
    public map</*[2]*/ array<nint>, @string> M;
}

internal partial struct main_typeᴛ9 /*dyn*/ {
    public map</*[3]*/ array<nint>, @string> M;
}

internal partial struct main_typeᴛ10 /*dyn*/ {
    public dynamic V;
}

internal partial struct main_typeᴛ11 /*dyn*/ {
    public any V;
}

internal partial struct main_typeᴛ12 /*dyn*/ {
    public nint X, Y;
}

internal partial struct main_typeᴛ13 /*dyn*/ {
    internal nint x;
    public nint Y;
}

internal partial struct main_typeᴛ14 /*dyn*/ {
    public AnonStructAssertFieldTypes.lib_package.Interface_v V;
}

internal partial interface main_x_V /*dyn*/ {
    @string Heft();
}

internal partial struct main_x /*dyn*/ {
    public main_x_V V;
}

internal partial struct main_typeᴛ15_Next /*dyn*/ {
    internal nint val;
}

internal partial struct main_typeᴛ15 /*dyn*/ {
    public nint Val;
    public ж<main_typeᴛ15_Next> Next;
}

internal static void main() {
    var (v, ok) = leaf()._<main_type>(ᐧ);
    fmt.Println("nil pointer", v.Val, v.Next == nil, ok);
    (_, ok) = leaf()._<main_typeᴛ1>(ᐧ);
    fmt.Println("nil pointer to another struct", ok);
    (_, ok) = leaf()._<main_typeᴛ2>(ᐧ);
    fmt.Println("nil pointer as a slice", ok);

    (var n, ok) = nils()._<main_typeᴛ3>(ᐧ);
    fmt.Println("nils", n.N, n.S == nil, n.M == nil, n.K == nil, n.C == nil, n.F == nil, n.P == nil, n.D == nil, ok);
    n.S = append(n.S, new main_typeᴛ3_S(7));
    fmt.Println("appended", n.S, len(n.D));

    var held = grid();
    (var g, ok) = held._<main_typeᴛ4>(ᐧ);
    fmt.Println("array of arrays", g.G, g.L, ok);
    g.G[1][2].N = 60;
    fmt.Println("a copy", g.G.Clone(), held);
    (_, ok) = grid()._<main_typeᴛ5>(ᐧ);
    fmt.Println("other lengths", ok);

    (var i, ok) = nilsInside()._<main_typeᴛ6>(ᐧ);
    fmt.Println("nil inside an array", i.A[1].N, i.A[1].Next == nil, ok);
    (var s, ok) = arrayOfSlices()._<main_typeᴛ7>(ᐧ);
    fmt.Println("array of nil slices", len(s.A), s.A[0] == nil, ok);

    switch (leaf().type()) {
    case {} Δw when Δw._<main_typeᴛ1>(out var w): {
        fmt.Println("case Other", w.Val);
        break;
    }
    case {} Δw when Δw._<main_type>(out var w): {
        fmt.Println("case Val", w.Val, w.Next == nil);
        break;
    }}

    (var k, ok) = keyed()._<main_typeᴛ8>(ᐧ);
    fmt.Println("array key", k.M.OrTypedNilKeyDims([2L]), ok);
    (_, ok) = keyed()._<main_typeᴛ9>(ᐧ);
    fmt.Println("array key of another length", ok);
    (var d, ok) = definedAny()._<main_typeᴛ10>(ᐧ);
    fmt.Println("defined any", d.V, ok);
    (_, ok) = definedAny()._<main_typeᴛ11>(ᐧ);
    fmt.Println("defined any as any", ok);
    (_, ok) = ((any)new main_typeᴛ11((nint)5))._<main_typeᴛ10>(ᐧ);
    fmt.Println("any as defined any", ok);

    (var e, ok) = lib.Exported()._<main_typeᴛ12>(ᐧ);
    fmt.Println("another package", e.X, e.Y, ok);
    (_, ok) = lib.Unexported()._<main_typeᴛ13>(ᐧ);
    fmt.Println("another package's unexported field", ok);
    var (ᴛ3, ᴛ4) = lib.IsUnexported(lib.Unexported());
    fmt.Println(ᴛ3, ᴛ4);
    var (ᴛ5, ᴛ6) = lib.IsUnexported(new main_typeᴛ13(1, 2));
    fmt.Println(ᴛ5, ᴛ6);
    (var q, ok) = lib.NilPointer()._<main_type>(ᐧ);
    fmt.Println("another package's nil pointer", q.Val, q.Next == nil, ok);
    (var m, ok) = lib.Interface(new lib_StoneᴠInterface_v(new lib.Stone(Weight: 6)))._<main_typeᴛ14>(ᐧ);
    fmt.Println("another package's anonymous interface", m.V.Heft(), ok);
    var (ᴛ7, ᴛ8) = other.Heft(lib.Interface(new lib_StoneᴠInterface_v(new lib.Stone(Weight: 7))));
    fmt.Println(ᴛ7, ᴛ8);
    var (ᴛ9, ᴛ10) = other.Heft(lib.Interface(default));
    fmt.Println(ᴛ9, ᴛ10);
    var (ᴛ11, ᴛ12) = other.Heft(new main_x());
    fmt.Println(ᴛ11, ᴛ12);
    var (ᴛ13, ᴛ14, ᴛ15, ᴛ16) = other.Signatures(lib.Signatures());
    fmt.Println(ᴛ13, ᴛ14, ᴛ15, ᴛ16);
    fmt.Println(other.Drop(lib.UnexportedMethod()), lib.Drop(lib.UnexportedMethod()));
    (_, ok) = lib.NilPointerUnexported()._<main_typeᴛ15>(ᐧ);
    fmt.Println("another package's unexported field behind a pointer", ok);
}

} // end main_package
