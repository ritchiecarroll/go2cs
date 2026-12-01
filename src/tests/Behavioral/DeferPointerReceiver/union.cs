namespace go;

using fmt = fmt_package;

partial class main_package {

partial struct List /*[]nint*/;

public static void Push(this ref List l, nint k) { l = append(l, k); }

partial struct Mid {
    internal Inner @in;
}

partial struct Deep {
    internal Mid mid;
}

internal static void clauseSlice(any x) {
    GoFrame ᒐ = default;
    try {
        switch (x.type()) {
        case List vᴛ1: {
            ref var v = ref heap(vᴛ1, out var Ꮡv);
            defer([GoFunc("clauseSlice.func1")] () => {
                fmt.Println("clause slice end", len(Ꮡv.ValueSlot), Ꮡv.ValueSlot);
            }, ref ᒐ);
            defer(Ꮡv.Push, (nint)1, ref ᒐ);
            break;
        }}
    }
    catch (Exception ᒐex) when (GoFrame.IsPanic(ᒐex, out PanicException? ᒐp)) { GoFrame.Capture(ᒐp); }
    finally { ᒐ.Run(); }
}

internal static Deep /*v*/ deepResult() {
    heap<Deep>(out var Ꮡv);
    GoFrame ᒐ = default;
    try {
        ref var v = ref Ꮡv.Value;

        defer([GoFunc("deepResult.func1")] () => {
            fmt.Println("deep result end", Ꮡv.Value.mid.@in.hits);
        }, ref ᒐ);
        defer(Ꮡv.Ꮡmid.Ꮡin.Add, (nint)7, ref ᒐ);
    }
    catch (Exception ᒐex) when (GoFrame.IsPanic(ᒐex, out PanicException? ᒐp)) { GoFrame.Capture(ᒐp); }
    finally { ᒐ.Run(); }
    return Ꮡv.Value;
}

internal static void loopLocal() {
    GoFrame ᒐ = default;
    try {
        for ((Count cᴛ1, nint i) = ((Count)1, 0); i < 2; i++) {
            ref var c = ref heap<Count>(out var Ꮡc);
            c = cᴛ1;
            defer([GoFunc("loopLocal.func1")] () => {
                fmt.Println("loop local end", (nint)Ꮡc.Value);
            }, ref ᒐ);
            defer(Ꮡc.Inc, ref ᒐ);
            cᴛ1 = c;
        }
    }
    catch (Exception ᒐex) when (GoFrame.IsPanic(ᒐex, out PanicException? ᒐp)) { GoFrame.Capture(ᒐp); }
    finally { ᒐ.Run(); }
}

internal static void unionRows() {
    clauseSlice(new List(new nint[]{1}.slice()));
    fmt.Println("deep result", deepResult().mid.@in.hits);
    loopLocal();
}

} // end main_package
