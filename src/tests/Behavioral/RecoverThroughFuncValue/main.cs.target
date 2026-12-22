namespace go;

using fmt = fmt_package;
using time = time_package;
using System.Runtime.CompilerServices;

partial class main_package {

internal delegate void hook();

partial struct holder {
    internal Action f;
    internal hook h;
}

partial struct box<T> {
    internal T v;
}

internal static any inner;

internal static Action stored;

internal static void called() { GoFrame ᒐ = default; try {
    [GoFunc("called.func1")] void f() { GoFrame ᒐ = default; try {
        inner = builtin.recoverChecked();
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }
    var fʗ1 = f;
    defer([GoFunc("called.func2")] () => {
        fʗ1();
    }, ref ᒐ);
    throw panic("called");
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static void deferred() { GoFrame ᒐ = default; try {
    [GoFunc("deferred.func1")] void f() { GoFrame ᒐ = default; try {
        inner = builtin.recoverChecked();
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }
    var fʗ1 = f;
    defer(fʗ1, ref ᒐ);
    throw panic("deferred");
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static void twoLevels() { GoFrame ᒐ = default; try {
    [GoFunc("twoLevels.func1")] void f() { GoFrame ᒐ = default; try {
        inner = builtin.recoverChecked();
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }
    var fʗ1 = f;
    [GoFunc("twoLevels.func2")] void g() {
        fʗ1();
    }
    var gʗ1 = g;
    defer(gʗ1, ref ᒐ);
    throw panic("two levels");
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static void fieldCalled() { GoFrame ᒐ = default; try {
    ref var s = ref heap<holder>(new holder(f: [GoFunc("fieldCalled.func1")] () => { GoFrame ᒐ = default; try {
        inner = builtin.recoverChecked();
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }), out var Ꮡs);
    var sʗ1 = s;
    defer([GoFunc("fieldCalled.func2")] () => {
        sʗ1.f();
    }, ref ᒐ);
    throw panic("field called");
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static void fieldDeferred() { GoFrame ᒐ = default; try {
    ref var s = ref heap<holder>(new holder(f: [GoFunc("fieldDeferred.func1")] () => { GoFrame ᒐ = default; try {
        inner = builtin.recoverChecked();
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }), out var Ꮡs);
    var sʗ1 = s;
    defer(sʗ1.f, ref ᒐ);
    throw panic("field deferred");
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static void definedCalled() { GoFrame ᒐ = default; try {
    hook f = [GoFunc("definedCalled.func1")] () => { GoFrame ᒐ = default; try {
        inner = builtin.recoverChecked();
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } };
    var fʗ1 = f;
    defer([GoFunc("definedCalled.func2")] () => {
        fʗ1();
    }, ref ᒐ);
    throw panic("defined type called");
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static void definedDeferred() { GoFrame ᒐ = default; try {
    hook f = [GoFunc("definedDeferred.func1")] () => { GoFrame ᒐ = default; try {
        inner = builtin.recoverChecked();
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } };
    var fʗ1 = f;
    defer(() => fʗ1(), ref ᒐ);
    throw panic("defined type deferred");
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static void definedFieldDeferred() { GoFrame ᒐ = default; try {
    ref var s = ref heap<holder>(new holder(h: [GoFunc("definedFieldDeferred.func1")] () => { GoFrame ᒐ = default; try {
        inner = builtin.recoverChecked();
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }), out var Ꮡs);
    var sʗ1 = s;
    defer(ᴛ0 => ᴛ0(), sʗ1.h, ref ᒐ);
    throw panic("defined type field deferred");
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static void convertedDeferred() { GoFrame ᒐ = default; try {
    var f = [GoFunc("convertedDeferred.func1")] () => { GoFrame ᒐ = default; try {
        inner = builtin.recoverChecked();
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } };
    var fʗ1 = f;
    defer(ᴛ0 => ᴛ0(), (fʗ1 is {} fnᴛ1 ? new hook(fnᴛ1) : null), ref ᒐ);
    throw panic("converted deferred");
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static void resultCalled() { GoFrame ᒐ = default; try {
    [GoFunc("resultCalled.func1")] any f() { GoFrame ᒐ = default; try {
        return builtin.recoverChecked();
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); return default; } finally { ᒐ.Run(); } }
    var fʗ1 = f;
    defer([GoFunc("resultCalled.func2")] () => {
        inner = fʗ1();
    }, ref ᒐ);
    throw panic("result called");
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static void resultDeferred() { GoFrame ᒐ = default; try {
    [GoFunc("resultDeferred.func1")] any f() { GoFrame ᒐ = default; try {
        inner = builtin.recoverChecked();
        return inner;
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); return default; } finally { ᒐ.Run(); } }
    var fʗ1 = f;
    defer(() => fʗ1(), ref ᒐ);
    throw panic("result deferred");
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static void resultReturned() { GoFrame ᒐ = default; try {
    [GoFunc("resultReturned.func1")] any f() { GoFrame ᒐ = default; try {
        return builtin.recoverChecked();
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); return default; } finally { ᒐ.Run(); } }
    var fʗ1 = f;
    defer(() => fʗ1(), ref ᒐ);
    throw panic("result returned");
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static void argumentsCalled() { GoFrame ᒐ = default; try {
    [GoFunc("argumentsCalled.func1")] void f(nint n, @string s) { GoFrame ᒐ = default; try {
        inner = fmt.Sprint(n, s, builtin.recoverChecked());
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }
    var fʗ1 = f;
    defer([GoFunc("argumentsCalled.func2")] () => {
        fʗ1(1, "x");
    }, ref ᒐ);
    throw panic("arguments called");
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static void argumentsDeferred() { GoFrame ᒐ = default; try {
    [GoFunc("argumentsDeferred.func1")] void f(nint n, @string s) { GoFrame ᒐ = default; try {
        inner = fmt.Sprint(n, s, builtin.recoverChecked());
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }
    var fʗ1 = f;
    defer(fʗ1, (nint)1, (@string)"x", ref ᒐ);
    throw panic("arguments deferred");
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static void genericCalled<T>(T v) { GoFrame ᒐ = default; try {
    v = v.ΔCopy();

    [GoFunc("genericCalled[...].func1")] void f() { GoFrame ᒐ = default; try {
        inner = builtin.recoverChecked();
        _ = v;
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }
    var fʗ1 = f;
    defer([GoFunc("genericCalled[...].func2")] () => {
        fʗ1();
    }, ref ᒐ);
    throw panic(fmt.Sprintf("generic called %v"u8, (v.ΔCopy()).OrTypedNilOf()));
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static void genericDeferred<T>(T v) { GoFrame ᒐ = default; try {
    v = v.ΔCopy();

    [GoFunc("genericDeferred[...].func1")] void f() { GoFrame ᒐ = default; try {
        inner = builtin.recoverChecked();
        _ = v;
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }
    var fʗ1 = f;
    defer(fʗ1, ref ᒐ);
    throw panic(fmt.Sprintf("generic deferred %v"u8, (v.ΔCopy()).OrTypedNilOf()));
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static void called⁔<T>(/*this*/ box<T> b) { GoFrame ᒐ = default; try {
    b = b.ΔClone();

    var bʗ1 = b;
    [GoFunc("box[...].called.func1")] void f() { GoFrame ᒐ = default; try {
        inner = builtin.recoverChecked();
        _ = bʗ1.v;
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }
    var fʗ1 = f;
    defer([GoFunc("box[...].called.func2")] () => {
        fʗ1();
    }, ref ᒐ);
    throw panic("generic method called");
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static partial void pass(Action f) { f(); }

internal static void throughNamed() { GoFrame ᒐ = default; try {
    var f = [GoFunc("throughNamed.func1")] () => { GoFrame ᒐ = default; try {
        inner = builtin.recoverChecked();
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } };
    var fʗ1 = f;
    defer([MethodImpl(MethodImplOptions.NoInlining), GoFunc("throughNamed.func2")] () => {
        pass(fʗ1);
    }, ref ᒐ);
    throw panic("through a named function");
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static void storedCalled() { GoFrame ᒐ = default; try {
    stored = [GoFunc("storedCalled.func1")] () => { GoFrame ᒐ = default; try {
        inner = builtin.recoverChecked();
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } };
    defer([GoFunc("storedCalled.func2")] () => {
        stored();
    }, ref ᒐ);
    throw panic("stored called");
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static void storedDeferred() { GoFrame ᒐ = default; try {
    stored = [GoFunc("storedDeferred.func1")] () => { GoFrame ᒐ = default; try {
        inner = builtin.recoverChecked();
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } };
    defer(stored, ref ᒐ);
    throw panic("stored deferred");
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static void deferRecoverCalled() { GoFrame ᒐ = default; try {
    [GoFunc("deferRecoverCalled.func1")] void f() { GoFrame ᒐ = default; try {
        defer(builtin.deferredRecoverChecked(), ref ᒐ);
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }
    var fʗ1 = f;
    defer([GoFunc("deferRecoverCalled.func2")] () => {
        fʗ1();
    }, ref ᒐ);
    throw panic("defer recover called");
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static void deferRecoverDeferred() { GoFrame ᒐ = default; try {
    [GoFunc("deferRecoverDeferred.func1")] void f() { GoFrame ᒐ = default; try {
        defer(builtin.deferredRecoverChecked(), ref ᒐ);
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }
    var fʗ1 = f;
    defer(fʗ1, ref ᒐ);
    throw panic("defer recover deferred");
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static void nested() { GoFrame ᒐ = default; try {
    [GoFunc("nested.func1")] void f() { GoFrame ᒐ = default; try {
        inner = builtin.recoverChecked();
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }
    var fʗ1 = f;
    defer(fʗ1, ref ᒐ);
    defer([GoFunc("nested.func2")] () => { GoFrame ᒐ = default; try {
        [GoFunc("nested.func2.1")] void g() { GoFrame ᒐ = default; try {
            builtin.recoverChecked();
        } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }
        var gʗ1 = g;
        defer(gʗ1, ref ᒐ);
        throw panic("nested");
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }, ref ᒐ);
    throw panic("outer of nested");
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static void second() { GoFrame ᒐ = default; try {
    [GoFunc("second.func1")] void f() { GoFrame ᒐ = default; try {
        inner = builtin.recoverChecked();
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }
    var fʗ1 = f;
    defer(fʗ1, ref ᒐ);
    defer([GoFunc("second.func2")] () => {
        throw panic("second");
    }, ref ᒐ);
    throw panic("first");
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static @string /*s*/ answer(Action f) { @string s = default; GoFrame ᒐ = default; try {
    inner = default;
    defer([GoFunc("answer.func1")] () => {
        s = fmt.Sprintf("inner %v, outer %v"u8, inner, recover());
    }, ref ᒐ);
    f();
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } return s; }

internal partial struct main_cases /*dyn*/ {
    internal @string name;
    internal Action f;
}

internal static void main() {
    var cases = new main_cases[]{
        new("called", called), new("deferred", deferred), new("twoLevels", twoLevels),
        new("fieldCalled", fieldCalled), new("fieldDeferred", fieldDeferred),
        new("definedCalled", definedCalled), new("definedDeferred", definedDeferred),
        new("definedFieldDeferred", definedFieldDeferred), new("convertedDeferred", convertedDeferred),
        new("resultCalled", resultCalled), new("resultDeferred", resultDeferred), new("resultReturned", resultReturned),
        new("argumentsCalled", argumentsCalled), new("argumentsDeferred", argumentsDeferred),
        new("genericCalled int", [GoFunc("main.func1")] () => {
            genericCalled<nint>(1);
        }), new("genericCalled string", [GoFunc("main.func2")] () => {
        genericCalled((@string)"s");
    }),
        new("genericCalled pointer", [GoFunc("main.func3")] () => {
            genericCalled((ж<nint>)nil);
        }),
        new("genericDeferred int", [GoFunc("main.func4")] () => {
            genericDeferred<nint>(1);
        }), new("genericDeferred pointer", [GoFunc("main.func5")] () => {
        genericDeferred((ж<nint>)nil);
    }),
        new("box int called", () => new box<nint>(1).called()), new("box pointer called", () => new box<ж<nint>>().called()),
        new("throughNamed", throughNamed), new("storedCalled", storedCalled), new("storedDeferred", storedDeferred),
        new("deferRecoverCalled", deferRecoverCalled), new("deferRecoverDeferred", deferRecoverDeferred),
        new("nested", nested), new("second", second)
    }.slice();
    const nint rounds = 4;
    const nint each = 40;
    var answers = new slice<map<@string, nint>>(len(cases));
    foreach (var i in range(len(answers))) {
        answers[i] = new map<@string, nint>{};
    }
    foreach (var _ᴛ1 in range(rounds)) {
        foreach (var (i, c) in range(cases)) {
            foreach (var _ᴛ2 in range(each)) {
                var evalᴛ1 = answer(c.f);
                answers[i][evalᴛ1]++;
            }
        }
        time.Sleep(200 * time.Millisecond);
    }
    foreach (var (i, c) in range(cases)) {
        fmt.Println(c.name + ":", answers[i]);
    }
}

} // end main_package
