namespace go;

using fmt = fmt_package;
using strings = strings_package;
using Δsync = sync_package;
using System.Runtime.CompilerServices;
using ꓸꓸꓸnint = variadic<nint>;

partial class main_package {

partial struct table {
    internal slice<nint> rows;
    internal array<nint> line = new(5);
    internal nint n;
}

internal static nint at(nint i) {
    fmt.Print("at", i, " ");
    return i;
}

internal static @string kind(this ref table t) { return "table"; }

internal static nint quiet(this ref table t, nint i) {
    fmt.Print("quiet ");
    return i;
}

internal static nint row(this ref table t, nint i) {
    fmt.Print("row ");
    return t.rows[i];
}

internal static /*[5]*/ ж<array<nint>> one(this ж<table> Ꮡt, nint i) {
    fmt.Print("one ");
    return Ꮡt.Ꮡline;
}

internal static /*[2]*/ ж<array<nint>> fresh(this ref table t, nint i) {
    ref var r = ref heap<array<nint>>(array<nint>([t.n, i]), out var Ꮡr);
    return Ꮡr;
}

internal static bool isNil(this ж<table> Ꮡt, nint i) { return Ꮡt == nil; }

internal static ж<table> self(this ж<table> Ꮡt, nint i) {
    fmt.Print("self ");
    return Ꮡt;
}

internal static nint copied(this ref table t, nint i) {
    fmt.Print("copied ");
    var u = t.ΔClone();
    return u.n + i;
}

internal static ж<table> add(this ж<table> Ꮡt, nint i) {
    ref var t = ref Ꮡt.DerefOrNull();

    t.n += i;
    return Ꮡt;
}

internal static nint sum(this ref table t, params ꓸꓸꓸnint @isʗp) {
    var @is = @isʗp.sslice();

    return len(@is);
}

partial struct list<T> {
    internal T v;
    internal ж<list<T>> next;
}

internal static bool empty⁔<T>(/*this*/ ж<list<T>> Ꮡl, nint i) {
    fmt.Print("empty ");
    return Ꮡl == nil;
}

internal static @string name⁔<T>(/*this*/ ref list<T> l, nint i) {
    fmt.Print("name ");
    return "list";
}

internal static T get⁔<T>(/*this*/ ref list<T> l, nint i) {
    fmt.Print("get ");
    return l.v.ΔCopy();
}

internal static partial void @in(@string name, Action f) { GoFrame ᒐ = default; try {
    defer([GoFunc("in.func1")] () => {
        fmt.Println(name, recover());
    }, ref ᒐ);
    f();
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static void literal(ж<table> t) {
    @in("kind", [GoFunc("literal.func1")] () => {
        fmt.Print(t.kind(), " ");
    });
    @in("quiet", [GoFunc("literal.func2")] () => {
        fmt.Print(t.quiet(at(1)), " ");
    });
    @in("row", [GoFunc("literal.func3")] () => {
        fmt.Print(t.row(at(1)), " ");
    });
    @in("one", [GoFunc("literal.func4")] () => {
        fmt.Print(len(t.one(at(1)), 5), " ");
    });
    @in("fresh", [GoFunc("literal.func5")] () => {
        fmt.Print(len(t.fresh(at(1)), 2), len(t.fresh(at(2)).Value), " ");
    });
    @in("range", [GoFunc("literal.func6")] () => {
        foreach (var i in range(t.fresh(at(1)), 2)) {
            fmt.Print(i, " ");
        }
    });
    @in("isNil", [GoFunc("literal.func7")] () => {
        fmt.Print(t.isNil(at(1)), " ");
    });
    @in("self", [GoFunc("literal.func8")] () => {
        fmt.Print(t.self(at(1)).quiet(at(2)), " ");
    });
    @in("copied", [GoFunc("literal.func9")] () => {
        fmt.Print(t.copied(at(1)), " ");
    });
    @in("add", [GoFunc("literal.func10")] () => {
        fmt.Print(t.add(at(1)).add(at(2)).n, " ");
    });
    @in("sum", [GoFunc("literal.func11")] () => {
        fmt.Print(t.sum(at(1), at(2)), " ");
    });
    @in("paren", [GoFunc("literal.func12")] () => {
        fmt.Print(t.quiet(at(1)), " ");
    });
    @in("nested", [GoFunc("literal.func13")] () => {
        func([GoFunc("literal.func13.1")] () => {
            fmt.Print(t.quiet(at(1)), " ");
        })();
    });
    @in("statement", [GoFunc("literal.func14")] () => {
        t.quiet(at(1));
    });
    @in("condition", [GoFunc("literal.func15")] () => {
        if (t.quiet(at(1)) == 1 && t.quiet(at(2)) == 2) {
            fmt.Print("both ");
        }
    });
    @in("value", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("literal.func16")] () => {
        var f = [GoWrapper("(*table).quiet-fm")] (nint p1) => t.quiet(p1);
        fmt.Print(f(at(1)), " ");
    });
    @in("defer", [GoFunc("literal.func17")] () => { GoFrame ᒐ = default; try {
        defer(t.quiet, at(1), ref ᒐ);
        fmt.Print("body ");
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } });
    @in("go", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("literal.func18")] () => {
        ref var g = ref heap(new Δsync.WaitGroup(), out var Ꮡg);
        Ꮡg.Add(1);
        goǃ([GoFunc("literal.func18.1")] () => { GoFrame ᒐ = default; try {
            defer(Ꮡg.Done, ref ᒐ);
            fmt.Print(t.quiet(at(1)), " ");
        } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } });
        Ꮡg.Wait();
    });
    @in("shadow", [GoFunc("literal.func19")] () => {
        var tΔ1 = t;
        fmt.Print(tΔ1.quiet(at(1)), " ");
        func([GoFunc("literal.func19.1")] (ж<table> tΔ2) => {
            fmt.Print(tΔ2.quiet(at(2)), " ");
            func([GoFunc("literal.func19.1.1")] () => {
                fmt.Print(tΔ2.quiet(at(3)), " ");
            })();
        })(nil);
    });
}

internal static @string /*r*/ around(this ж<table> Ꮡt) { @string r = default; GoFrame ᒐ = default; try {
    @in("receiver", [GoFunc("(*table).around.func1")] () => {
        fmt.Print(Ꮡt.quiet(at(1)), " ");
    });
    @in("receiver row", [GoFunc("(*table).around.func2")] () => {
        fmt.Print(Ꮡt.row(at(1)), " ");
    });
    defer([GoFunc("(*table).around.func3")] () => {
        var evalᴛ1 = Ꮡt.kind();
        r += evalᴛ1;
    }, ref ᒐ);
    r = "around ";
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } return r; }

internal static void repointed(ж<table> t) {
    @in("repointed", [GoFunc("repointed.func1")] () => {
        t = default;
        var evalᴛ1 = at(1);
        fmt.Print(t.DerefOrNull().quiet(evalᴛ1), " ");
    });
    @in("repointed row", [GoFunc("repointed.func2")] () => {
        var evalᴛ2 = at(1);
        fmt.Print(t.DerefOrNull().row(evalᴛ2), " ");
    });
    fmt.Println(t == nil);
}

internal static void addressed(ж<table> tʗp) {
    ref var t = ref heap(tʗp, out var Ꮡt);

    var p = Ꮡt;
    var pʗ1 = p;
    @in("addressed", [GoFunc("addressed.func1")] () => {
        var evalᴛ1 = at(1);
        fmt.Print(Ꮡt.ValueSlot.quiet(evalᴛ1), pʗ1.ValueSlot == Ꮡt.ValueSlot, " ");
    });
}

internal static void generic<T>(ж<list<T>> l) {
    @in("empty", [GoFunc("generic[...].func1")] () => {
        fmt.Print(l.empty(at(1)), " ");
    });
    @in("name", [GoFunc("generic[...].func2")] () => {
        fmt.Print(l.name(at(1)), " ");
    });
    @in("get", [GoFunc("generic[...].func3")] () => {
        fmt.Print((l.get(at(1))).OrTypedNilOf(), " ");
    });
}

internal static void library(ж<strings.Builder> b, ж<Δsync.Mutex> m) {
    @in("builder", [GoFunc("library.func1")] () => {
        b.WriteString(fmt.Sprint(at(1)));
        fmt.Print(b.String(), " ");
    });
    @in("mutex", [GoFunc("library.func2")] () => { GoFrame ᒐ = default; try {
        m.Lock();
        defer(m.Unlock, ref ᒐ);
        fmt.Print("locked ");
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } });
}

internal static void literals() {
    foreach (var (_, t) in range(slice<ж<table>>([default, Ꮡ(new table(rows: slice<nint>([4, 5]), n: 3))]))) {
        literal(t);
        fmt.Println(t.around());
        repointed(t);
        addressed(t);
    }
    literal(nil);
    generic<nint>(nil);
    generic(Ꮡ(new list<@string>(v: "s")));
    library(nil, nil);
    library(@new<strings.Builder>(), @new<Δsync.Mutex>());
}

} // end main_package
