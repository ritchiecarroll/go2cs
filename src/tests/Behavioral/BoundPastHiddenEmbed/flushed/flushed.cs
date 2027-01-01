namespace go.BoundPastHiddenEmbed;

using fmt = fmt_package;
using lib = go.BoundPastHiddenEmbed.flushed.lib_package;
using go.BoundPastHiddenEmbed.flushed;

partial class flushed_package {

partial interface sizer {
    nint Size();
}
partial struct defd /*global::go.BoundPastHiddenEmbed.flushed.lib_package.Close*/;

// Go method set entry for 'defd.Close()', which Close promotes from an embedded field; defd is defined over it.
internal static @string Close⁔(/*this*/ defd recvᴛ) => global::System.Runtime.CompilerServices.Unsafe.As<defd, lib.Close>(ref recvᴛ).Close();
partial struct own {
    internal lib.Close c;
}
partial struct emb {
    /*embed*/ public ж<go.BoundPastHiddenEmbed.flushed.lib_package.Close> Close;
    internal nint x;
}

partial struct stringer {
    /*embed*/ public go.BoundPastHiddenEmbed.flushed.lib_package.Get<@string> Get;
}

public static partial void Run() { GoFrame ᒐ = default; try {
    var f = lib.NewFlush();
    var (ᴛ1, ᴛ2) = f.Flush(1, 2);
    fmt.Println(ᴛ1, ᴛ2);
    fmt.Println(f.Size());
    Funcꓸꓸꓸ<nint, (nint, error)> g = Ꮡ(builtin.nonnilEmbed(f, "mid", "flusher")).Flush;
    var (ᴛ3, ᴛ4) = g();
    fmt.Println(ᴛ3, ᴛ4);
    var s = lib.NewSize();
    fmt.Println((~s).Size());
    var (ᴛ5, ᴛ6) = (~s).Flush(9);
    fmt.Println(ᴛ5, ᴛ6);
    sizer z = new lib_Sizeжsizer(s);
    fmt.Println(z.Size());
    z = new lib_Sizeᴠsizer(s.Value);
    fmt.Println(z.Size());
    var h = Ꮡ(builtin.boundEmbed(s.Value, "mid", "flusher")).Size;
    (~s).Flush(1);
    fmt.Println(h());
    var q = lib.NewGet<@string>((@string)"q");
    fmt.Println(q.Get());
    var k = Ꮡ(builtin.nonnilEmbed(q, "getter")).Get;
    fmt.Println(k());
    fmt.Println(new stringer(q).Get.Get());
    var c = lib.NewClose("c");
    fmt.Println((~c).Close(), c.Twice(), lib.Use(new lib_CloseжUse_c(c)), lib.Use(new lib_CloseᴠUse_c(c.Value)), c.Tag);
    var d = (defd)(c.Value);
    fmt.Println(d.Close(), lib.Use(d));
    ref var o = ref heap<own>(new own(c.Value), out var Ꮡo);
    fmt.Println(o.c.Close(), (~new emb(c, 1).Close).Close());
    defer(ᴛ1 => fmt.Println(ᴛ1), o.c.Close(), ref ᒐ);
    deferᶠ(Ꮡ(builtin.nonnilEmbed(c.Value, "closer")).Close, ref ᒐ);
    var x = ((Func<ж<lib.Close>, @string>)([GoWrapper("(*Close).Close", "BoundPastHiddenEmbed/flushed/lib")] (p0) => builtin.wrapperRecv(p0).Value.Close()));
    var y = ((Func<lib.Close, @string>)((p0) => p0.Close()));
    fmt.Println(x(c), y(c.Value));
    any a = c.OrTypedNil();
    var (_, ok) = a._<BoundPastHiddenEmbed.flushed.lib_package.Use_c>(ᐧ);
    fmt.Println(ok);
    lib.Close n = new(nil);
    defer([GoFunc("Run.func1")] () => {
        fmt.Println(recover() != nil);
    }, ref ᒐ);
    var w = builtin.nonnil(Ꮡ(builtin.nonnilEmbed(n, "closer"))).Close;
    fmt.Println("no", w != nil);
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

} // end flushed_package
