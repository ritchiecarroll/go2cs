namespace go;

using fmt = fmt_package;
using reflect = reflect_package;
using runtime = runtime_package;

partial class main_package {

public delegate nint Wrapper(nint _);

partial struct Holder {
    public Wrapper W;
}

internal static Func<nint, nint> lit = [GoFunc("init.func1")] (nint x) => x + 1;

internal static nint decl(nint x) { return x + 2; }

internal static uintptr pointerOf(any fn) { return reflect.ValueOf(fn).Pointer(); }

internal static partial void main() {
    fmt.Println("literal verb p:", fmt.Sprintf("%p"u8, ((lit is {} fnᴛ1 ? new Wrapper(fnᴛ1) : null)).OrTypedNilFunc()) == fmt.Sprintf("%p"u8, (lit).OrTypedNilFunc()));
    fmt.Println("literal Pointer:", pointerOf(((lit is {} fnᴛ2 ? new Wrapper(fnᴛ2) : null)).OrTypedNilFunc()) == pointerOf((lit).OrTypedNilFunc()));
    fmt.Println("field verb v:", fmt.Sprintf("%v"u8, new Holder(W: (lit is {} fnᴛ3 ? new Wrapper(fnᴛ3) : null))) == fmt.Sprintf("{%p}"u8, (lit).OrTypedNilFunc()));
    @string litName = runtime.FuncForPC(pointerOf((lit).OrTypedNilFunc())).Name();
    fmt.Println("literal name kept:", runtime.FuncForPC(pointerOf(((lit is {} fnᴛ4 ? new Wrapper(fnᴛ4) : null)).OrTypedNilFunc())).Name() == litName);

    fmt.Println("declared verb p:", fmt.Sprintf("%p"u8, new Wrapper(decl)) == fmt.Sprintf("%p"u8, decl));
    fmt.Println("declared Pointer:", pointerOf(new Wrapper(decl)) == pointerOf(decl));
    fmt.Println("declared name:", runtime.FuncForPC(pointerOf(new Wrapper(decl))).Name());

    fmt.Println("calls:", (lit is {} fnᴛ5 ? new Wrapper(fnᴛ5) : null)(1), new Wrapper(decl)(1));
}

} // end main_package
