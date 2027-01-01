namespace go;

using fmt = fmt_package;
using Δsync = sync_package;
using aliased = SystemTypeNameShadows.aliased_package;
using dotted = SystemTypeNameShadows.dotted_package;
using names = SystemTypeNameShadows.names_package;
using rooted = SystemTypeNameShadows.rooted_package;
using System.Runtime.CompilerServices;
using SystemTypeNameShadows;

partial class main_package {

partial struct Action {
    public @string Name;
    public System.Action Do;
}

public static @string String(this Action a) { return "action "u8 + a.Name; }

public static System.Action Perform(this ж<Action> Ꮡa, System.Action before) {
    return [MethodImpl(MethodImplOptions.NoInlining), GoFunc("(*Action).Perform.func1")] () => {
        before();
        Ꮡa.Value.Do();
    };
}

partial struct Exception {
    public nint Code;
}

public static @string Error(this Exception e) { return fmt.Sprint("exception ", e.Code); }

partial struct Func<T> {
    public System.Func<T> Call;
}

partial struct Named {
    /*embed*/ public Action Action;
    /*embed*/ public ж<Exception> Exception;
    internal map<@string, System.Action> hooks;
}

partial interface runner {
    System.Action Perform(System.Action _);
}

internal delegate error step(Action _);

internal static partial error /*err*/ @try(System.Action f) { error err = default; GoFrame ᒐ = default; try {
    defer([GoFunc("try.func1")] () => {
        ref var e = ref heap<Exception>(out var Ꮡe);
        (e, var ok) = recover()._<Exception>(ᐧ); if (ok) {
            err = e;
        }
    }, ref ᒐ);
    f();
    err = default;
} catch (System.Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } return err; }

internal static partial void deferred(Action a) { GoFrame ᒐ = default; try {
    var aʗ1 = a;
    defer(aʗ1.Do, ref ᒐ);
    fmt.Println("in", a);
} catch (System.Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static partial slice<T> pick<T>(params variadic<System.Func<T>> fsʗp) {
    var fs = fsʗp.sslice();

    slice<T> @out = default;
    foreach (var (_, f) in range(fs)) {
        @out = append(@out, new Func<T>(f).Call());
    }
    return @out;
}

internal static map<@string, System.Action> registry = new map<@string, System.Action>{["zero"] = [GoFunc("init.func1")] () => {
    fmt.Println("zero");
}};

// Hoisted @string literals (single allocation; Go keeps these in RODATA)
private static readonly @string textˢ = "text"u8;

internal static partial void main() {
    ref var a = ref heap<Action>(new Action(Name: "one", Do: [GoFunc("main.func1")] () => {
        fmt.Println("one done");
    }), out var Ꮡa);
    fmt.Println(a);
    a.Do();
    Ꮡa.Perform([GoFunc("main.func2")] () => {
        fmt.Println("before");
    })();
    deferred(a);

    fmt.Println(@try([GoFunc("main.func3")] () => {
        throw panic(new Exception(7));
    }), @try([GoFunc("main.func4")] () => {
    }));

    ref var n = ref heap<Named>(new Named(Action: a, Exception: Ꮡ(new Exception(3)), hooks: new map<@string, System.Action>{["h"] = a.Do}), out var Ꮡn);
    n.hooks["h"]();
    fmt.Println(n.Error(), n.Name);
    Ꮡn.of(Named.ᏑAction).Perform(registry["zero"])();

    runner r = new Namedжrunner(Ꮡn);
    r.Perform([GoFunc("main.func5")] () => {
        fmt.Println("through runner");
    })();

    step s = [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func6")] (Action aΔ1) => @try(aΔ1.Do);
    fmt.Println(s(new Action(Do: [GoFunc("main.func7")] () => {
        throw panic(new Exception(9));
    })));

    fmt.Println(pick([GoFunc("main.func8")] nint () => 1, [GoFunc("main.func9")] nint () => 2));

    var ch = new channel<System.Action>(1);
    ch.ᐸꟷ([GoFunc("main.func10")] () => {
        fmt.Println("from channel");
    });
    (ᐸꟷ(ch))();

    ref var wg = ref heap(new Δsync.WaitGroup(), out var Ꮡwg);
    Ꮡwg.Add(1);
    goǃ([MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func11")] (System.Action f) => { GoFrame ᒐ = default; try {
        defer(Ꮡwg.Done, ref ᒐ);
        f();
    } catch (System.Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }, [GoFunc("main.func12")] () => {
        fmt.Println("in goroutine");
    });
    Ꮡwg.Wait();

    func([MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func13")] () => { GoFrame ᒐ = default; try {
        defer([GoFunc("main.func13.1")] () => {
            fmt.Println("recovered", recover());
        }, ref ᒐ);
        System.Action f = default;
        f();
    } catch (System.Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } })();

    var na = new names.Action(Name: "lib");
    fmt.Println(na.Run([GoFunc("main.func14")] () => {
        fmt.Println("lib run");
    }), names.Guard([GoFunc("main.func15")] () => {
        throw panic("x");
    }), new names.Func<nint>(Value: 5).Get()());
    fmt.Println(dotted.Each(na, [GoFunc("main.func16")] () => {
    }, [GoFunc("main.func17")] () => {
        throw panic("y");
    }));

    var sys = Ꮡ(new rooted.System(Action: new rooted.Action(Do: [GoFunc("main.func18")] () => {
        throw panic("z");
    })));
    fmt.Println(sys.Run(), new rooted.Object(System: sys).System.Run());
    var one = [GoFunc("main.func19")] nint () => 1;
    fmt.Println(rooted.Apply([GoFunc("main.func20")] (nint nΔ1) => nΔ1 * 10, new rooted.Attribute(new map<@string, System.Func<nint>>{["a"] = one}), new rooted.Type(new Action<@string>[]{[GoFunc("main.func21")] (@string sΔ1) => {
        fmt.Println(sΔ1);
    }}.slice()), new rooted.Array(new System.Func<nint>[]{one, one}.array())));
    fmt.Println((rooted.String)(@string)textˢ);
    var grid = new rooted.ICloneable();
    fmt.Println(grid.With(1, 5), grid.ΔClone());

    rootedꓸReporter report = [GoFunc("main.func22")] (nint nΔ2) => {
        fmt.Println("reported", nΔ2);
    };
    rooted.Report(report);

    var checks = new rootedꓸCheck[]{[GoFunc("main.func23")] (@string sΔ2) => (sΔ2 != ""u8, default)}.slice();
    var (ᴛ1, ᴛ2) = checks[0]("x");
    fmt.Println(ᴛ1, ᴛ2);

    rootedꓸDone done = [GoFunc("main.func24")] () => {
        fmt.Println("done");
    };
    done();

    fmt.Println(aliased.Count(2, [GoFunc("main.func25")] () => {
        fmt.Println("counted");
    }), aliased.Count(1, [GoFunc("main.func26")] () => {
        throw panic("c");
    }));
    fmt.Println(aliased.Call((@string)"v", [GoFunc("main.func27")] () => {
        fmt.Println("called");
    }, [GoFunc("main.func28")] @string (@string sΔ3) => sΔ3 + sΔ3));
}

} // end main_package
