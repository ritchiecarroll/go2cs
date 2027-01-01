namespace go.BoundPastHiddenEmbed;

using fmt = fmt_package;
using lib = go.BoundPastHiddenEmbed.closers.lib_package;
using System.Runtime.CompilerServices;
using go.BoundPastHiddenEmbed.closers;

partial class closers_package {

partial struct o {
    /*embed*/ public go.BoundPastHiddenEmbed.closers.lib_package.H H;
}

// Go method set entry for the promoted 'H.Close()'
internal static error Close⁔(/*this*/ o recvᴛ) => recvᴛ.H.Close();

// Go method set entry for the promoted 'H.Say()'
internal static @string Say⁔(/*this*/ o recvᴛ, @string s) => recvᴛ.H.Say(s);
partial struct op {
    /*embed*/ public ж<go.BoundPastHiddenEmbed.closers.lib_package.PH> PH;
}

// Go method set entry for the promoted 'PH.Value.Close()'
internal static error Close⁔(/*this*/ op recvᴛ) => recvᴛ.PH.Value.Close();

// Go method set entry for the promoted 'PH.Value.Say()'
internal static @string Say⁔(/*this*/ op recvᴛ, @string s) => recvᴛ.PH.Value.Say(s);

internal static partial void run() { GoFrame ᒐ = default; try {
    var h = lib.NewH("h1");
    ref var ph = ref heap<lib.PH>(out var Ꮡph);
    ph = lib.NewPH("p1");
    var d = lib.NewD("d1");
    var s = lib.NewSay("s1");
    var x = new o(h);
    ref var y = ref heap<op>(out var Ꮡy);
    y = new op(Ꮡph);
    deferᶠ(builtin.nonnilEmbed(h, "hold", "closer").Close, ref ᒐ);
    deferᶠ(builtin.boundEmbed(ph, "hold", "closer").Close, ref ᒐ);
    deferᶠ(builtin.nonnilEmbed(d.Value, "closer").Close, ref ᒐ);
    deferᶠ(builtin.nonnilEmbed(s.Value, "closer").Close, ref ᒐ);
    var sʗ1 = s;
    defer(Ꮡ(builtin.nonnilEmbed(sʗ1.Value, "closer")).Say, (@string)"1", ref ᒐ);
    var xʗ1 = x;
    defer(builtin.nonnilEmbed(xʗ1.H, "hold", "closer").Say, (@string)"2", ref ᒐ);
    var yʗ1 = y;
    defer(builtin.boundEmbed(yʗ1.PH.Value, "hold", "closer").Say, (@string)"3", ref ᒐ);
    var dʗ1 = d;
    defer(builtin.nonnilEmbed(dʗ1.Value, "closer").Say, (@string)"4", ref ᒐ);
    var f1 = builtin.nonnilEmbed(h, "hold", "closer").Say;
    var f2 = builtin.boundEmbed(ph, "hold", "closer").Say;
    var f3 = builtin.nonnilEmbed(d.Value, "closer").Say;
    var f4 = Ꮡ(builtin.nonnilEmbed(s.Value, "closer")).Say;
    var f5 = builtin.nonnilEmbed(x.H, "hold", "closer").Say;
    var f6 = builtin.boundEmbed(y.PH.Value, "hold", "closer").Say;
    h.Set("h2");
    ph.Set("p2");
    d.Set("d2");
    s.Set("s2");
    x.H.Set("x2");
    foreach (var (_, f) in range(slice<Func<@string, @string>>([f1, f2, f3, f4, f5, f6, builtin.nonnilEmbed(h, "hold", "closer").Say, builtin.boundEmbed(ph, "hold", "closer").Say, builtin.nonnilEmbed(d.Value, "closer").Say, Ꮡ(builtin.nonnilEmbed(s.Value, "closer")).Say, builtin.nonnilEmbed(x.H, "hold", "closer").Say, builtin.boundEmbed(y.PH.Value, "hold", "closer").Say]))) {
        fmt.Println(f("!"));
    }
    fmt.Println((~s).Say("a"), (s.Value).Say("b"));
    var done = new channel<bool>(0);
    var doneʗ1 = done;
    var sʗ2 = s;
    goǃ([MethodImpl(MethodImplOptions.NoInlining), GoFunc("run.func1")] () => { GoFrame ᒐ = default; try {
        defer(ᴛ1 => close(ᴛ1), doneʗ1, ref ᒐ);
        deferᶠ(builtin.nonnilEmbed(sʗ2.Value, "closer").Close, ref ᒐ);
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } });
    ᐸꟷ(done);
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static partial void param(ж<lib.Say> Ꮡs, lib.Say h, ж<lib.D> d) { GoFrame ᒐ = default; try {
    ref var s = ref Ꮡs.DerefOrNull();

    defer(Ꮡ(builtin.nonnilEmbed(Ꮡs.Value, "closer")).Say, (@string)"p", ref ᒐ);
    var hʗ1 = h;
    defer(Ꮡ(builtin.nonnilEmbed(hʗ1, "closer")).Say, (@string)"q", ref ᒐ);
    defer(builtin.nonnilEmbed(d.Value, "closer").Say, (@string)"r", ref ᒐ);
    var f = Ꮡ(builtin.nonnilEmbed(s, "closer")).Say;
    var g = Ꮡ(builtin.nonnilEmbed(h, "closer")).Say;
    fmt.Println(f("1"), g("2"), s.Say("3"), h.Say("4"));
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static partial void @try(@string n, Action f) { GoFrame ᒐ = default; try {
    defer([GoFunc("try.func1")] () => {
        fmt.Println(n, recover());
    }, ref ᒐ);
    f();
    fmt.Println(n, "after");
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

public static void Run() {
    run();
    var s = lib.NewSay("P");
    var evalᴛ1 = lib.NewD("Q");
    param(s, s.Value, evalᴛ1);
    @try("a", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("Run.func1")] () => { GoFrame ᒐ = default; try {
        ref var h = ref heap(new lib.H(), out var Ꮡh);
        deferᶠ(builtin.nonnilEmbed(h, "hold", "closer").Close, ref ᒐ);
        fmt.Println("in");
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } });
    @try("b", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("Run.func2")] () => { GoFrame ᒐ = default; try {
        ref var h = ref heap(new lib.PH(), out var Ꮡh);
        deferᶠ(builtin.boundEmbed(h, "hold", "closer").Close, ref ᒐ);
        fmt.Println("in");
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } });
    @try("c", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("Run.func3")] () => { GoFrame ᒐ = default; try {
        ref var h = ref heap(new lib.Say(), out var Ꮡh);
        deferᶠ(builtin.nonnilEmbed(h, "closer").Close, ref ᒐ);
        fmt.Println("in");
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } });
    @try("d", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("Run.func4")] () => { GoFrame ᒐ = default; try {
        ж<lib.Say> h = default;
        var hʗ1 = h;
        defer(Ꮡ(builtin.nonnilEmbed(hʗ1.Value, "closer")).Say, (@string)"x", ref ᒐ);
        fmt.Println("in");
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } });
    @try("e", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("Run.func5")] () => { GoFrame ᒐ = default; try {
        ref var h = ref heap(new o(), out var Ꮡh);
        deferᶠ(builtin.nonnilEmbed(h.H, "hold", "closer").Close, ref ᒐ);
        fmt.Println("in");
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } });
    @try("f", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("Run.func6")] () => { GoFrame ᒐ = default; try {
        ref var h = ref heap<op>(new op(Ꮡ(new lib.PH())), out var Ꮡh);
        deferᶠ(builtin.boundEmbed(h.PH.Value, "hold", "closer").Close, ref ᒐ);
        fmt.Println("in");
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } });
    @try("g", [GoFunc("Run.func7")] () => {
        lib.Say h = new(nil);
        var f = builtin.nonnil(Ꮡ(builtin.nonnilEmbed(h, "closer"))).Say;
        fmt.Println("in", f != nil);
    });
    @try("h", [GoFunc("Run.func8")] () => {
        op h = new(nil);
        var f = builtin.nonnil(builtin.boundEmbed(h.PH.Value, "hold", "closer")).Say;
        fmt.Println("in", f != nil);
    });
}

} // end closers_package
