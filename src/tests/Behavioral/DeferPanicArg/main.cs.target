namespace go;

using fmt = fmt_package;

partial class main_package {

partial struct myErr {
    internal @string msg;
}

internal static @string Error(this ref myErr e) {
    return e.msg;
}

internal static void valueCapture() { GoFrame ᒐ = default; try {
    defer([GoFunc("valueCapture.func1")] () => {
        fmt.Println("valueCapture recovered:", recover());
    }, ref ᒐ);
    defer([GoFunc("valueCapture.deferwrap1")] (ᴛ1) => throw panic(ᴛ1), (nint)42, ref ᒐ);
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static void reassignedAfterDefer() { GoFrame ᒐ = default; try {
    defer([GoFunc("reassignedAfterDefer.func1")] () => {
        fmt.Println("reassignedAfterDefer recovered:", recover());
    }, ref ᒐ);
    var err = fmt.Errorf("first"u8);
    defer([GoFunc("reassignedAfterDefer.deferwrap1")] (ᴛ1) => throw panic(ᴛ1), err, ref ᒐ);
    err = fmt.Errorf("second"u8);
    _ = err;
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static void computedExpr() { GoFrame ᒐ = default; try {
    defer([GoFunc("computedExpr.func1")] () => {
        fmt.Println("computedExpr recovered:", recover());
    }, ref ᒐ);
    nint n = 3;
    defer([GoFunc("computedExpr.deferwrap1")] (ᴛ1) => throw panic(ᴛ1), n * 7 + 1, ref ᒐ);
    n = 100;
    _ = n;
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static void pointerValue() { GoFrame ᒐ = default; try {
    defer([GoFunc("pointerValue.func1")] () => {
        var r = recover();
        var (e, ok) = r._<ж<myErr>>(ᐧ); if (ok) {
            fmt.Println("pointerValue recovered typed:", e.msg);
        } else {
            fmt.Println("pointerValue recovered UNTYPED:", r);
        }
    }, ref ᒐ);
    var p = Ꮡ(new myErr(msg: "boxed"));
    defer([GoFunc("pointerValue.deferwrap1")] (ᴛ1) => throw panic(ᴛ1), p.OrTypedNil(), ref ᒐ);
    p = Ꮡ(new myErr(msg: "replaced"));
    _ = p;
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static void replacesInFlight() { GoFrame ᒐ = default; try {
    defer([GoFunc("replacesInFlight.func1")] () => {
        fmt.Println("replacesInFlight recovered:", recover());
    }, ref ᒐ);
    func([GoFunc("replacesInFlight.func2")] () => { GoFrame ᒐ = default; try {
        defer([GoFunc("replacesInFlight.func2.deferwrap1")] (ᴛ1) => throw panic(ᴛ1), (@string)"from defer", ref ᒐ);
        throw panic("original");
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } })();
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static void multiple() { GoFrame ᒐ = default; try {
    defer([GoFunc("multiple.func1")] () => {
        fmt.Println("multiple recovered:", recover());
    }, ref ᒐ);
    @string a = "A";
    @string b = "B";
    defer([GoFunc("multiple.deferwrap1")] (ᴛ1) => throw panic(ᴛ1), a, ref ᒐ);
    defer([GoFunc("multiple.deferwrap2")] (ᴛ1) => throw panic(ᴛ1), b, ref ᒐ);
    a = "A-changed";
    b = "B-changed";
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static void nilValue() { GoFrame ᒐ = default; try {
    defer([GoFunc("nilValue.func1")] () => {
        fmt.Println("nilValue recovered:", recover());
    }, ref ᒐ);
    defer([GoFunc("nilValue.deferwrap1")] (ᴛ1) => throw panic(ᴛ1), (any)(default), ref ᒐ);
    fmt.Println("nilValue body");
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static partial void nilInGoroutine() {
    var done = new channel<bool>(0);
    var doneʗ1 = done;
    goǃ([GoFunc("nilInGoroutine.func1")] () => { GoFrame ᒐ = default; try {
        var doneʗ2 = doneʗ1;
        defer([GoFunc("nilInGoroutine.func1.1")] () => {
            fmt.Println("nilInGoroutine recovered:", recover());
            doneʗ2.ᐸꟷ(true);
        }, ref ᒐ);
        defer([GoFunc("nilInGoroutine.func1.deferwrap1")] (ᴛ1) => throw panic(ᴛ1), (any)(default), ref ᒐ);
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } });
    ᐸꟷ(done);
}

internal static void main() {
    valueCapture();
    reassignedAfterDefer();
    computedExpr();
    pointerValue();
    replacesInFlight();
    multiple();
    nilValue();
    nilInGoroutine();
}

} // end main_package
