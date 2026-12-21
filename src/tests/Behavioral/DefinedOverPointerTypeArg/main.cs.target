namespace go;

using fmt = fmt_package;
using lib = DefinedOverPointerTypeArg.lib_package;
using DefinedOverPointerTypeArg;

partial class main_package {

partial struct Tl {
    public nint N;
}

public partial struct own<T> {
    public T Val;
    public @string Tag;
}

partial struct Defined /*global::go.DefinedOverPointerTypeArg.lib_package.Box<ж<Tl>>*/;

partial struct OverOwn /*own<ж<Tl>>*/;

partial struct OverInt /*global::go.DefinedOverPointerTypeArg.lib_package.Box<nint>*/;

partial struct OverValue /*own<Tl>*/;

partial struct OverSlice /*global::go.DefinedOverPointerTypeArg.lib_package.Box<slice<ж<Tl>>>*/;

internal static void main() {
    Defined d = default;
    d.Tag = "l";
    d.Val = Ꮡ(new Tl(3));
    d.Val.N++;
    fmt.Println(d.Tag, d.Val.N);

    ref var o = ref heap(new OverOwn(), out var Ꮡo);
    o.Tag = "o";
    o.Val = Ꮡ(new Tl(4));
    var p = Ꮡo;
    p.Value.Val.N += 10;
    fmt.Println(o.Tag, o.Val.N, (~p).Tag);

    OverInt oi = default;
    oi.Tag = "i";
    oi.Val = 5;
    OverValue ov = default;
    ov.Val.N = 6;
    ov.Tag = "v";
    OverSlice os = default;
    os.Val = append(os.Val, Ꮡ(new Tl(7)));
    os.Tag = "s";
    fmt.Println(oi.Tag, oi.Val, ov.Tag, ov.Val.N, os.Tag, os.Val[0].N);

    var b = (lib.Box<ж<Tl>>)d;
    fmt.Println(b.Tag, b.Val.N);
}

} // end main_package
