namespace go;

using System.Runtime.CompilerServices;

partial class main_package {

partial struct list {
    internal slice<nint> items;
}

partial struct wide {
    internal nint n;
    internal slice<nint> items;
}

partial interface runtimeError :
    error
{
    void RuntimeError();
}

partial interface stringer {
    @string String();
}

internal static @string kind(any v) {
    switch (v.type()) {
    case null: {
        return "nil";
    }
    case @string: {
        return "string";
    }
    case {} ᴛ0 when ᴛ0._<error>(out var _): {
        return "error";
    }}

    return "other";
}

internal static partial void check(@string want, Action f) { GoFrame ᒐ = default; try {
    defer([MethodImpl(MethodImplOptions.NoInlining), GoFunc("check.func1")] () => {
        var v = recover();

        @string k = kind(v); if (k != "error"u8) {
            throw panic("want an error for \"" + want + "\", have a value of kind " + k);
        }

        var (err, ok) = v._<error>(ᐧ);

        if (!ok || err.Error() != want) {
            throw panic("want \"" + want + "\", have \"" + err.Error() + "\"");
        }

        var (r, okΔ1) = v._<runtimeError>(ᐧ); if (!okΔ1 || r.Error() != want) {
            throw panic("not a runtime error: " + want);
        }

        var (_, okΔ2) = v._<stringer>(ᐧ); if (okΔ2) {
            throw panic("a runtime error has no String method: " + want);
        }
    }, ref ᒐ);

    f();
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static partial bool same(Action f) {
    [MethodImpl(MethodImplOptions.NoInlining), GoFunc("same.func1")] any /*v*/ get() { any v = default; GoFrame ᒐ = default; try {
        defer([GoFunc("same.func1.1")] () => {
            v = recover();
        }, ref ᒐ);
        f();
        v = default; goto ᒐdone;
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } ᒐdone: return v; }

    return AreEqual(get(), get());
}

internal static partial error /*err*/ guarded(Action f) { error err = default; GoFrame ᒐ = default; try {
    defer([GoFunc("guarded.func1")] () => {
        var r = recover(); if (r != nil) {
            var (e, ok) = r._<error>(ᐧ);

            if (!ok) {
                throw panic(r);
            }

            err = e;
        }
    }, ref ᒐ);

    f();
    err = default;
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } return err; }

internal static void main() { GoFrame ᒐ = default; try {
    var s = slice<nint>([1, 2]);
    nint five = 5;
    nint zero = 0;
    nint negative = -1;
    any number = (nint)3;
    any none = default;
    map<@string, nint> m = default;
    ж<list> p = default;
    channel<nint> c = default;
    error e = default;
    Action f = default;

    var sʗ1 = s;
    check("runtime error: index out of range [5] with length 2", [GoFunc("main.func1")] () => {
        _ = sʗ1[five];
    });
    var sʗ2 = s;
    check("runtime error: index out of range [-1]", [GoFunc("main.func2")] () => {
        _ = sʗ2[negative];
    });
    var sʗ3 = s;
    check("runtime error: slice bounds out of range [5:2]", [GoFunc("main.func3")] () => {
        _ = sʗ3.slice(five);
    });
    var sʗ4 = s;
    check("runtime error: slice bounds out of range [:5] with capacity 2", [GoFunc("main.func4")] () => {
        _ = sʗ4.slice(0, five);
    });
    var sʗ5 = s;
    check("runtime error: cannot convert slice with length 2 to array or pointer to array with length 4", [GoFunc("main.func5")] () => {
        _ = new array<nint>(sʗ5, 4);
    });
    check("runtime error: integer divide by zero", [GoFunc("main.func6")] () => {
        _ = quo(five, zero);
    });
    check("runtime error: negative shift amount", [GoFunc("main.func7")] () => {
        _ = ((nint)1).Lsh((int64)(negative));
    });
    var pʗ1 = p;
    check("runtime error: invalid memory address or nil pointer dereference", [GoFunc("main.func8")] () => {
        _ = pʗ1.items;
    });
    var fʗ1 = f;
    check("runtime error: invalid memory address or nil pointer dereference", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func9")] () => {
        fʗ1();
    });
    var eʗ1 = e;
    check("runtime error: invalid memory address or nil pointer dereference", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func10")] () => {
        _ = eʗ1.Error();
    });
    var sʗ6 = s;
    check("runtime error: hash of unhashable type []int", [GoFunc("main.func11")] () => {
        new map<any, nint>{[(nint)1] = 1}[sʗ6] = 1;
    });
    check("runtime error: hash of unhashable type main.wide", [GoFunc("main.func12")] () => {
        new map<any, nint>{[(nint)1] = 1}[new wide()] = 1;
    });
    check("hash of unhashable type: main.wide", [GoFunc("main.func13")] () => {
        _ = new map<any, nint>{}[new wide()];
    });
    var sʗ7 = s;
    check("runtime error: comparing uncomparable type []int", [GoFunc("main.func14")] () => {
        any x = sʗ7;
        _ = AreEqual(x, x);
    });
    check("runtime error: makeslice: len out of range", [GoFunc("main.func15")] () => {
        _ = new slice<nint>(negative);
    });
    check("makechan: size out of range", [GoFunc("main.func16")] () => {
        _ = new channel<nint>(negative);
    });
    var mʗ1 = m;
    check("assignment to entry in nil map", [GoFunc("main.func17")] () => {
        mʗ1["a"] = 1;
    });
    var cʗ1 = c;
    check("close of nil channel", [GoFunc("main.func18")] () => {
        close(cʗ1);
    });
    check("close of closed channel", [GoFunc("main.func19")] () => {
        var cΔ1 = new channel<nint>(0);
        close(cΔ1);
        close(cΔ1);
    });
    check("send on closed channel", [GoFunc("main.func20")] () => {
        var cΔ2 = new channel<nint>(1);
        close(cΔ2);
        cΔ2.ᐸꟷ(1);
    });
    var numberʗ1 = number;
    check("interface conversion: interface {} is int, not string", [GoFunc("main.func21")] () => {
        _ = numberʗ1._<@string>();
    });
    var noneʗ1 = none;
    check("interface conversion: interface {} is nil, not string", [GoFunc("main.func22")] () => {
        _ = noneʗ1._<@string>();
    });
    var numberʗ2 = number;
    check("interface conversion: int is not main.stringer: missing method String", [GoFunc("main.func23")] () => {
        _ = numberʗ2._<stringer>();
    });
    check("panic called with nil argument", [GoFunc("main.func24")] () => {
        throw panic(default);
    });

    {
        var sʗ8 = s;
        var err = guarded([GoFunc("main.func25")] () => {
            _ = sʗ8[five];
        }); if (err == nil) {
            throw panic("guarded lost the error");
        }
    }

    var sʗ9 = s;

    var mʗ2 = m;

    var numberʗ3 = number;
    if (!same([GoFunc("main.func26")] () => {
        _ = sʗ9[five];
    }) || !same([GoFunc("main.func27")] () => {
        mʗ2["a"] = 1;
    }) || same([GoFunc("main.func28")] () => {
        _ = numberʗ3._<@string>();
    })) {
        throw panic("wrong equality of two recovered values");
    }

    defer([GoFunc("main.func29")] () => {
        var v = recover(); if (!AreEqual(v, (@string)("mine"))) {
            throw panic("a string panic is a string");
        }
    }, ref ᒐ);

    throw panic("mine");
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

} // end main_package
