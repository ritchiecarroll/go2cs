namespace go.TypeNamedSystem;

using fmt = fmt_package;
using sync = sync_package;
using System.Runtime.CompilerServices;
using ꓸꓸꓸAction = variadic<Action>;

partial class api_package {

partial struct System {
    public @string Name;
    internal nint count;
}

internal static @string GC⁔(/*this*/ ref System s) {
    s.count++;
    return fmt.Sprint("gc ", s.Name, s.count);
}

internal static @string String⁔(/*this*/ System s) { return "system "u8 + s.Name; }

partial struct Client {
    internal nint n;
    internal sync.Mutex mu;
    internal System system;
    internal map<@string, Func<nint, nint>> hooks;
    internal channel<Func<@string>> ch;
}

public static ж<Client> NewClient(nint n) {
    return Ꮡ(new Client(n: n, system: new System(Name: "s"), hooks: new map<@string, Func<nint, nint>>{}, ch: new channel<Func<@string>>(1)));
}

internal static ж<System> System⁔(/*this*/ ж<Client> Ꮡc) { return Ꮡc.Ꮡsystem; }

internal static partial error /*err*/ Watch⁔(/*this*/ ж<Client> Ꮡc, Func<nint, error> f, params variadic<Action<nint>> optsʗp) { error err = default; GoFrame ᒐ = default; try {
    var opts = optsʗp.sslice();
    ref var c = ref Ꮡc.DerefOrNull();

    defer([GoFunc("(*Client).Watch.func1")] () => {
        var r = recover(); if (r != nil) {
            err = fmt.Errorf("recovered: %v"u8, r);
        }
    }, ref ᒐ);

    foreach (var (_, o) in range(opts)) {
        o(c.n);
    }

    err = f(c.n);
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } return err; }

internal static Func<nint> Hook⁔(/*this*/ ж<Client> Ꮡc, @string name, Func<nint, nint> f) { GoFrame ᒐ = default; bool ᒐd1 = false; try {
    ref var c = ref Ꮡc.DerefOrNull();

    c.mu.Lock();
    /* defer c.mu.Unlock() */ ᒐd1 = true;
    c.hooks[name] = f;

    return [MethodImpl(MethodImplOptions.NoInlining), GoFunc("(*Client).Hook.func1")] () => Ꮡc.Value.hooks[name](Ꮡc.Value.n);
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); return default; } finally { if (ᒐd1) Ꮡc.DerefOrNull().mu.Unlock(); ᒐ.Run(); } }

internal static partial /*<-*/channel<Func<@string>> Later⁔(/*this*/ ж<Client> Ꮡc, Func<@string> f) {
    ref var c = ref Ꮡc.DerefOrNull();

    goǃ([GoFunc("(*Client).Later.func1")] () => {
        Ꮡc.Value.ch.ᐸꟷ(f);
    });

    return c.ch.AsRecvOnly();
}

internal static Action Each⁔(/*this*/ System s, Func<@string, bool> f) {
    var sʗ1 = s;
    return [MethodImpl(MethodImplOptions.NoInlining), GoFunc("System.Each.func1")] () => {
        f(sʗ1.Name);
    };
}

partial struct Derived /*System*/;

partial struct Embeds {
    /*embed*/ public ж<System> System;
    public Func<(nint, error)> Extra;
}

public delegate System Op(System _);

internal static partial System Apply⁔(/*this*/ Op o, System s) { return o(s); }

partial struct Grid /*[2]System*/;
partial struct List /*[]System*/;
partial struct Table /*map[@string, System]*/;

partial interface Runner {
    Func<@string> Run(Func<nint, nint> _Δp0, params ꓸꓸꓸAction ʗp);
}

partial struct runner {
    /*embed*/ public System System;
}

internal static partial Func<@string> Run⁔(/*this*/ runner r, Func<nint, nint> f, params ꓸꓸꓸAction gʗp) {
    var g = gʗp.sslice();

    foreach (var (_, each) in range(g)) {
        each();
    }

    var rʗ1 = r;
    return [MethodImpl(MethodImplOptions.NoInlining), GoFunc("runner.Run.func1")] () => fmt.Sprint(rʗ1.Name, f(2));
}

public static Runner NewRunner(@string name) { return new runner(new System(Name: name)); }

} // end api_package
