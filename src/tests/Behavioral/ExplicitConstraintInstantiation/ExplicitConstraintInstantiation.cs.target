namespace go;

using fmt = fmt_package;
using lib = ExplicitConstraintInstantiation.lib_package;
using ExplicitConstraintInstantiation;

partial class main_package {

partial struct item {
    internal @string s;
}

internal static @string Name(this ref item i) { return i.s; }

internal static @string viaGeneric<T, TΔNamer>()
    where TΔNamer : struct, lib.NamerΔshape<T>
{
    slice<T> z = default;
    return lib.Walk<lib.Namer>(builtin.widen<T, lib.Namer>(z, elemᴛ0 => ((any)(elemᴛ0).OrTypedNilOf())?._<lib.Namer>())) + "|via|"u8 + fmt.Sprintf("%T"u8, z);
}

public partial struct Anon_R0 /*dyn*/ {
    public nint X;
}

public static Anon_R0 Anon() { return new Anon_R0(7); }

public static slice<ExplicitConstraintInstantiation.lib_package.Rows_R0> Rows() { return [new(8)]; }

public partial struct Nested_R0_In /*dyn*/ {
    public nint N;
}

public partial struct Nested_R0 /*dyn*/ {
    public Nested_R0_In In;
}

public static Nested_R0 Nested() {
    Nested_R0 v = default;
    v.In.N = 9;
    return v;
}

internal static partial void main() {
    var xs = slice<ж<item>>([Ꮡ(new item("a")), Ꮡ(new item("b"))]);

    fmt.Println(lib.Walk<lib.Namer>(default));
    fmt.Println(lib.Walk<lib.Namer>(builtin.widen<ж<item>, lib.Namer>(xs, elemᴛ0 => new itemжNamer(elemᴛ0))));
    fmt.Println(lib.Walk(builtin.widen<ж<item>, lib.Namer>(xs, elemᴛ0 => new itemжNamer(elemᴛ0))));

    fmt.Println(lib.One<itemжNamerᴾ>(xs[0]));

    fmt.Println(viaGeneric<ж<item>, lib.NamerΔshapeDyn<ж<item>>>());
    var f = viaGeneric<ж<item>, lib.NamerΔshapeDyn<ж<item>>>;
    fmt.Println(f());

    fmt.Println(Anon().X);
    var evalᴛ1 = Rows();
    var evalᴛ2 = Nested();
    fmt.Println(evalᴛ1[0].R, evalᴛ2.In.N);
    var (b, _) = lib.Both();
    var evalᴛ3 = lib.Pair();
    var evalᴛ4 = lib.Rows();
    var evalᴛ5 = lib.Ptr();
    var evalᴛ6 = lib.Keyed();
    var evalᴛ7 = lib.Shared();
    var evalᴛ8 = lib.Mentions();
    fmt.Println(evalᴛ3.A, evalᴛ4[0].R, (~evalᴛ5).P, evalᴛ6["k"].K, b.B, evalᴛ7.Q, evalᴛ8.In);

    widened();
    zeroValues();
}

} // end main_package
