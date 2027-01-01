namespace go;

using errors = errors_package;
using fmt = fmt_package;
using alias = DelegateNames.alias_package;
using lib = DelegateNames.lib_package;
using DelegateNames;
using System.Runtime.CompilerServices;
using ꓸꓸꓸnint = variadic<nint>;

partial class main_package {

public delegate @string Handler(@string _);

public static partial @string ΔInvoke(this Handler h, @string s) { return "["u8 + h(s) + "]"u8; }

partial interface Invoker {
    @string Invoke(@string _);
}

partial struct Middle {
    /*embed*/ public Handler Handler;
    internal nint n;
}

internal delegate void guard();

internal static partial error /*err*/ ΔInvoke(this guard g) { error err = default; GoFrame ᒐ = default; try {
    defer([GoFunc("guard.Invoke.func1")] () => {
        var r = recover(); if (r != nil) {
            err = errors.New(fmt.Sprint("recovered ", r));
        }
    }, ref ᒐ);
    g();
    err = default;
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } return err; }

internal delegate nint bits();

internal static bits ΔClone(this bits b) { return [MethodImpl(MethodImplOptions.NoInlining), GoFunc("bits.Clone.func1")] () => b() + 1; }

internal static partial nint ΔDynamicInvoke(this bits b, params ꓸꓸꓸnint nʗp) {
    var n = nʗp.sslice();

    return b() + len(n);
}

internal static partial slice<nint> ΔGetInvocationList(this bits b) { return slice<nint>([b()]); }
internal static partial @string ΔMethod(this bits b) { return fmt.Sprint("method ", b()); }
internal static partial nint ΔTarget(this bits b) { return b() * 2; }
internal static partial bool ΔHasSingleTarget(this bits b) { return b() > 100; }
internal static partial nint ΔBeginInvoke(this bits b, nint n) { return b() - n; }
internal static partial nint ΔEndInvoke(this bits b, nint n) { return b() + n; }
internal static partial nint ΔCombine(this bits b, bits c) { return b() + c(); }
internal static partial nint ΔRemove(this bits b, bits c) { return b() - c(); }
internal static partial nint ΔRemoveAll(this bits b, bits c) { return -c(); }
internal static nint ΔCreateDelegate(this bits b, nint n) { return n; }
internal static nint ΔEnumerateInvocationList(this bits b) { return 7; }
internal static nint ΔGetObjectData(this bits b, nint n, nint m) { return n + m; }

internal static void Reset(this ж<bits> Ꮡb) {
    ref var b = ref Ꮡb.DerefOrNull();

    b = [GoFunc("(*bits).Reset.func1")] nint () => 0;
}

internal partial struct main_lm /*dyn*/ {
    /*embed*/ public DelegateNames.lib_package.Handler Handler;
}

internal static partial void main() { GoFrame ᒐ = default; try {
    ref var h = ref heap<Handler>(new Handler([GoFunc("main.func1")] (@string s) => s + s), out var Ꮡh);
    fmt.Println(h.ΔInvoke("a"), h("a"), ((Func<Handler, @string, @string>)(main_package.ΔInvoke))(h, "b"));
    var hʗ2 = h;
    var recvʗ1 = h;
    
    var hʗ1 = h;
    var f = [GoWrapper("Handler.Invoke-fm")] (@string p1) => recvʗ1.ΔInvoke(p1);
    fmt.Println(f("c"));
    Invoker i = new HandlerᴠInvoker(h);
    fmt.Println(i.Invoke("d"));
    
    var iʗ1 = i;
    var g = iʗ1.Invoke;
    fmt.Println(g("e"));
    var p = Ꮡh;
    fmt.Println(p.ΔInvoke("f"), ((Func<ж<Handler>, @string, @string>)([GoWrapper("(*Handler).Invoke")] (p0, p1) => main_package.ΔInvoke(builtin.panicwrapRecv(p0, "value method main.Handler.Invoke called using nil *Handler pointer").ValueSlot, p1)))(p, "g"));

    ref var m = ref heap<Middle>(new Middle(Handler: h), out var Ꮡm);
    fmt.Println(m.ΔInvoke("h"), m.Handler.ΔInvoke("i"), (Ꮡm).ΔInvoke("j"));
    i = m;
    fmt.Println(i.Invoke("k"));
    i = new MiddleжInvoker(Ꮡm);
    fmt.Println(i.Invoke("l"));
    var mʗ1 = m;
    var recvʗ2 = m;
    
    var mv = [GoWrapper("Handler.Invoke-fm")] (@string p1) => recvʗ2.ΔInvoke(p1);
    fmt.Println(mv("m"));

    fmt.Println(new guard([GoFunc("main.func2")] () => {
        throw panic("boom");
    }).ΔInvoke(), new guard([GoFunc("main.func3")] () => {
    }).ΔInvoke());
    defer([GoFunc("main.func4")] () => {
        fmt.Println("deferred");
    }, ref ᒐ);
    func([MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func5")] () => { GoFrame ᒐ = default; try {
        defer((ᴛ0, ᴛ1) => ᴛ0.ΔInvoke(ᴛ1), Ꮡh.ValueSlot, (@string)"n", ref ᒐ);
        defer(ᴛ0 => ᴛ0.ΔInvoke(), new guard([GoFunc("main.func5.1")] () => {
            fmt.Println("in guard");
        }), ref ᒐ);
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } })();

    ref var b = ref heap<bits>(new bits([GoFunc("main.func6")] () => 10), out var Ꮡb);
    fmt.Println(b.ΔClone()(), b.ΔDynamicInvoke(1, 2), b.ΔGetInvocationList(), b.ΔMethod(), b.ΔTarget(), b.ΔHasSingleTarget());
    fmt.Println(b.ΔBeginInvoke(1), b.ΔEndInvoke(1), b.ΔCombine(b), b.ΔRemove(b), b.ΔRemoveAll(b), b.ΔCreateDelegate(3),
        b.ΔEnumerateInvocationList(), b.ΔGetObjectData(1, 2));
    
    var bʗ1 = b;
    var target = [GoWrapper("bits.Target-fm")] () => bʗ1.ΔTarget();
    fmt.Println(target());
    Ꮡb.Reset();
    fmt.Println(b(), b.ΔTarget());

    var lh = new lib.Handler([GoFunc("main.func7")] (@string s) => s + "!"u8);
    fmt.Println(lh.ΔInvoke("a"), lh.ΔTarget());
    i = new lib_HandlerᴠInvoker(lh);
    fmt.Println(i.Invoke("b"));
    lib.Invoker li = new Handlerᴠlib_Invoker(h);
    fmt.Println(li.Invoke("c"));
    var lm = new main_lm(lh);
    fmt.Println(lm.ΔInvoke("d"), lm.ΔTarget());

    more(h);
    alias.Run();
    names();
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

} // end main_package
