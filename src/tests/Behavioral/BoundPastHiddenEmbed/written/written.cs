namespace go.BoundPastHiddenEmbed;

using fmt = fmt_package;
using lib = go.BoundPastHiddenEmbed.written.lib_package;
using go.BoundPastHiddenEmbed.written;

partial class written_package {

partial interface W {
    @string Write(@string _);
}
partial struct own {
    /*embed*/ public go.BoundPastHiddenEmbed.written.lib_package.Write Write;
}

internal partial interface Run_ri /*dyn*/ {
    nint Read();
}

internal partial interface Run_pi /*dyn*/ {
    nint Peek();
}

public static partial void Run() { GoFrame ᒐ = default; try {
    var w = lib.New();
    fmt.Println(w.Write("a"));
    W i = new lib_WriteᴠW(w);
    fmt.Println(i.Write("b"));
    var o = new own(w);
    fmt.Println(o.Write.Write("c"));
    var f = Ꮡ(builtin.nonnilEmbed(w, "writer")).Write;
    fmt.Println(f("d"), ((Func<lib.Write, @string, @string>)((p0, p1) => p0.Write(p1)))(w, "e"));
    ref var r = ref heap(new lib.Read(), out var Ꮡr);
    fmt.Println(r.Read(), r.Read(), r.Peek());
    Run_ri ri = new lib_ReadжRun_ri(Ꮡr);
    fmt.Println(ri.Read());
    var p = lib.NewPeek();
    fmt.Println(p.Peek(), p.Read(), p.Peek());
    Run_pi pi = new lib_PeekᴠRun_pi(p);
    fmt.Println(pi.Peek());
    w = new lib.Write();
    defer([GoFunc("Run.func1")] () => {
        fmt.Println(recover() != nil);
    }, ref ᒐ);
    w.Write("x");
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

} // end written_package
