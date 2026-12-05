global using Ext = go.main_package.Field;
global using Ext2 = go.main_package.Field;
global using IntBox = go.main_package.Box<nint>;
global using Msg = go.main_package.Field;

namespace go;

using fmt = fmt_package;

partial class main_package {

partial interface Field {
    @string Name();
}

partial interface ExtType<ΔT> {
    //  Type constraints: Ext
    // Derived operators: none
    nint New();
}

partial interface Deep<ΔT> {
    //  Type constraints: Ext2
    // Derived operators: none
    @string Kind();
}

partial interface Named {
    //  Type constraints: any
    // Derived operators: none
    @string Name();
}

partial interface Box<T> {
    T Get();
}

partial interface Counter<ΔT> {
    //  Type constraints: IntBox
    // Derived operators: none
    nint Count();
}

partial struct field {
    internal @string n;
}

internal static @string Name(this ref field f) { return f.n; }

public partial interface ValueOrDefault_T<P> /*dyn*/ {
    //  Type constraints: *P
    // Derived operators: none
    //  Type constraints: Msg
    // Derived operators: none
}

public static ж<P> ValueOrDefault<P, TΔValueOrDefault_T>(ж<P> val)
    /* where T : ValueOrDefault_T<P> (erased: T renders as ж<P>) */
    where TΔValueOrDefault_T : struct, ValueOrDefault_TΔshape<ж<P>, P>
{
    if (val == nil) {
        return @new<P>();
    }
    return val;
}

partial struct ext {
    internal @string name;
}

internal static @string Name(this ext e) { return e.name; }
internal static nint New(this ext e) { return len(e.name); }
internal static @string Kind(this ext e) { return "ext"; }
internal static nint Get(this ext e) { return 7; }
internal static nint Count(this ext e) { return 3; }

internal static @string describe(ExtType x) {
    return fmt.Sprintf("%s/%d"u8, x.Name(), x.New());
}

internal static @string asField(Ext f) {
    return f.Name();
}

internal static ExtType pick(bool ok) {
    if (ok) {
        return new ext("picked");
    }
    return default;
}

internal static void main() {
    ExtType x = new ext("abc");
    fmt.Println(describe(x));
    fmt.Println(asField(x));

    Field f = x;
    var (back, ok) = f._<ExtType>(ᐧ); if (ok) {
        fmt.Println("assert", back.New());
    }

    Deep d = new ext("deep");
    fmt.Println(d.Name(), d.Kind());

    Named n = new ext("named");
    fmt.Println(n.Name());

    Counter c = new ext("count");
    fmt.Println(c.Get(), c.Count());

    fmt.Println(pick(true).Name(), pick(false) == nil);

    ж<field> nilField = default;
    var got = ValueOrDefault<field, fieldжValueOrDefault_TΔshape>(nilField);
    fmt.Println(got != nil, got.Name() == ""u8);
    fmt.Println(ValueOrDefault<field, fieldжValueOrDefault_TΔshape>(Ꮡ(new field("set"))).Name());
}

} // end main_package
