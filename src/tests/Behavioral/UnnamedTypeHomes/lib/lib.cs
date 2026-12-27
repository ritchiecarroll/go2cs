global using Num = nint;

namespace go.UnnamedTypeHomes;

using io = io_package;
using atomic = sync.atomic_package;
using sync;
using ꓸꓸꓸValues_x = variadic<lib_package.Values_x>;

partial class lib_package {

partial struct Point {
    public nint X, Y;
}

partial struct hidden {
    internal nint n;
}

public partial struct FaceR0 /*dyn*/ {
public nint A;
}

partial interface Face {
    FaceR0 Get();
}

partial struct P {
    public nint N;
}

internal static FaceR0 Get⁔(/*this*/ P p) { return new FaceR0(p.N); }

public partial struct Add_by /*dyn*/ {
    public nint By;
}

internal static nint Add⁔(/*this*/ P p, Add_by by) { return p.N + by.By; }

// Hoisted @string literals (single allocation; Go keeps these in RODATA)
private static readonly object anyˢ = (@string)"any"u8;

public partial struct Values_x /*dyn*/ {
    public nint X;
}

public partial struct Values_tagged /*dyn*/ {
    public nint X; /*`json:"x"`*/
}

public partial struct Values_nested_In /*dyn*/ {
    public slice<byte> Y;
}

public partial struct Values_nested /*dyn*/ {
    public Values_nested_In In;
}

public partial interface Values_closer /*dyn*/ {
    error Close();
}

public partial struct Values_type /*dyn*/ {
    /*embed*/ public Point Point;
}

public partial struct Values_typeᴛ1 /*dyn*/ {
    /*embed*/ public Num Num;
}

public partial struct Values_typeᴛ2 /*dyn*/ {
    /*embed*/ public ж<sync.atomic_package.Int32> Int32;
}

public partial struct Values_typeᴛ3 /*dyn*/ {
    public array<nint> A = new(2);
}

public partial struct Values_typeᴛ4 /*dyn*/ {
    public any X;
}

public partial struct Values_typeᴛ5 /*dyn*/ {
    public io.Reader R;
}

public partial struct Values_typeᴛ6 /*dyn*/ {
    public Func<nint, error> F;
}

public static slice<any> Values() {
    ref var x = ref heap<Values_x>(new Values_x(1), out var Ꮡx);
    ref var tagged = ref heap<Values_tagged>(new Values_tagged(2), out var Ꮡtagged);
    var nested = Ꮡ(new Values_nested());
    nested.Value.In.Y = slice<byte>("in"u8);
    ref var closer = ref heap<Values_closer>(out var Ꮡcloser);
    Funcꓸꓸꓸ<Values_x, nint> count = [GoFunc("Values.func1")] (params ꓸꓸꓸValues_x rowsʗp) => {
        var rows = rowsʗp.sslice();
        return len(rows);
    };
    return slice<any>([
        Ꮡx, slice<Values_x>([new(1), new(2)]), new map<@string, Values_x>{["a"] = new(3)}, new channel<Values_x>(1),
        new Values_x[]{}.array(2), Ꮡtagged, nested.OrTypedNil(), Ꮡ(new Values_type(new Point(4, 5))), Ꮡ(new Values_typeᴛ1(6)), Ꮡ(new Values_typeᴛ2()),
        slice<Values_closer>([default]), Ꮡcloser, (Funcꓸꓸꓸ<Values_x, nint>)((count).OrTypedNilFunc()), Ꮡ(new Values_typeᴛ3(array<nint>([7, 8]))),
        new Values_typeᴛ4(anyˢ), slice<Values_typeᴛ5>([new()]), slice<Values_typeᴛ6>([new()])
    ]);
}

internal partial struct Unshared_Local /*dyn*/ {
    public nint X;
}

internal partial struct Unshared_type /*dyn*/ {
    internal nint x;
}

internal partial struct Unshared_typeᴛ1 /*dyn*/ {
    public hidden H;
}

internal partial struct Unshared_typeᴛ2 /*dyn*/ {
    public Unshared_Local L;
}

public static slice<any> Unshared() {
    return [Ꮡ(new Unshared_type(1)), slice<Unshared_typeᴛ1>([new()]), Ꮡ(new Unshared_typeᴛ2())];
}

public static nint Rows(slice<Values_x> rows) { return len(rows); }

internal partial struct Of_type<T> /*dyn*/ {
    public T V;
}

public static any Of<T>(T v) { return Ꮡ(new Of_type<T>(v.ΔCopy())); }

} // end lib_package
