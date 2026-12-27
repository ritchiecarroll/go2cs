namespace go.InterfaceAsTypeArgument;

using context = context_package;
using fmt = fmt_package;

partial class errsink_package {

partial interface Interface {
    void Put(context.Context _Δp0, error _Δp1);
}

partial struct Nop {
}

internal static void Put⁔(/*this*/ Nop _Δp0, context.Context _Δp1, error _Δp2) { }

public static Interface NewNop() { return new Nop(); }

partial struct printer {
    internal nint n;
}

public static Interface NewPrinter() { return new printerжInterface(Ꮡ(new printer())); }

internal static void Put⁔(/*this*/ ref printer p, context.Context _, error err) {
    p.n++;
    fmt.Println("err", p.n, err);
}

} // end errsink_package
