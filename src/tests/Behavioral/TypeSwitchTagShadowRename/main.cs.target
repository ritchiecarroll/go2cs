namespace go;

using fmt = fmt_package;
using System.Runtime.CompilerServices;

partial class main_package {

partial struct node {
    internal any inner;
}

internal static @string inspect(any n) {
    switch (n.type()) {
    case ж<node> nΔ1: {
        switch (nΔ1.inner.type()) {
        case nint: {
            return "node:int";
        }
        case @string: {
            return "node:string";
        }
        default: {
            return "node:other";
        }}

        break;
    }
    default: {
        var nΔ1 = n;
        _ = nΔ1;
        return "plain";
    }}
}

internal static partial (@string, @string) classifyVia(any v) {
    [GoFunc("classifyVia.func1")] any unwrap(any vΔ1) {
        var (p, ok) = vΔ1._<ж<node>>(ᐧ); if (ok) {
            return p.inner;
        }
        return vΔ1;
    }

    var unwrapʗ1 = unwrap;
    [MethodImpl(MethodImplOptions.NoInlining), GoFunc("classifyVia.func2")] @string pick(any vΔ2) {
        var switchᴛ1 = unwrapʗ1(vΔ2);
        switch (switchᴛ1.type()) {
        case nint vΔ3: {
            return fmt.Sprintf("int:%d"u8, vΔ3);
        }
        case @string vΔ3: {
            return fmt.Sprintf("string:%s"u8, vΔ3);
        }
        default: {
            var vΔ3 = switchᴛ1;
            return fmt.Sprintf("other:%v"u8, vΔ3);
        }}
    }

    @string label = "shadow";
    var other = Ꮡ(new node());
    other.inner = label;

    return (pick(v), pick(other.OrTypedNil()));
}

internal static void main() {
    @string hi = "hi";
    var sn = Ꮡ(new node());
    sn.inner = hi;

    fmt.Println(inspect(Ꮡ(new node(inner: (nint)5))));
    fmt.Println(inspect(sn.OrTypedNil()));
    fmt.Println(inspect(Ꮡ(new node(inner: 1.5D))));
    fmt.Println(inspect((nint)42));

    var (a, b) = classifyVia(Ꮡ(new node(inner: (nint)7)));
    fmt.Println(a, b);

    var (c, d) = classifyVia("direct");
    fmt.Println(c, d);
}

} // end main_package
