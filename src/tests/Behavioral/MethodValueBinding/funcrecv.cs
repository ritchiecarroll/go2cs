namespace go;

using fmt = fmt_package;

partial class main_package {

public delegate int64 NF();

public static partial int64 Peek(this NF f) { return f(); }

internal static partial void show(this NF f, @string label) { fmt.Println(label, f()); }

internal static partial void nfParam(NF v) {
    var recvʗ1 = v;
    var peek = [GoWrapper("NF.Peek-fm")] () => recvʗ1.Peek();
    v = [GoFunc("nfParam.func1")] int64 () => 2;
    fmt.Println("func param", peek(), v());
}

internal static partial void nfRecv(this NF v) {
    var recvʗ1 = v;
    var peek = [GoWrapper("NF.Peek-fm")] () => recvʗ1.Peek();
    v = [GoFunc("NF.nfRecv.func1")] int64 () => 2;
    fmt.Println("func receiver", peek(), v());
}

internal static partial NF /*v*/ nfResult() {
    NF v = default;

    v = [GoFunc("nfResult.func1")] int64 () => 1;
    var recvʗ1 = v;
    var peek = [GoWrapper("NF.Peek-fm")] () => recvʗ1.Peek();
    v = [GoFunc("nfResult.func2")] int64 () => 2;
    fmt.Println("func result", peek(), v());
    return v;
}

internal static void nfDefer(NF v) { GoFrame ᒐ = default; try {
    defer((ᴛ0, ᴛ1) => ᴛ0.show(ᴛ1), v, (@string)"func defer", ref ᒐ);
    v = [GoFunc("nfDefer.func1")] int64 () => 2;
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static void funcReceivers() {
    var one = new NF([GoFunc("funcReceivers.func1")] () => 1);
    nfParam(one);
    one.nfRecv();
    nfResult();
    nfDefer(one);
}

} // end main_package
