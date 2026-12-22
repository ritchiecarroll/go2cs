namespace go.DotImportVariableAssign;

using sync = sync_package;

partial class lib_package {

partial struct Pt {
    public nint X, Y;
}

internal static void Reset⁔(/*this*/ ref Pt p) { p = new Pt(); }

public static readonly ж<nint> ᏑCount = new StaticBox<nint>(default(nint));
public static ref nint Count => ref ((StaticBox<nint>)ᏑCount).ValueSlot;
public static readonly ж<slice<@string>> ᏑNames = new StaticBox<slice<@string>>(default(slice<@string>));
public static ref slice<@string> Names => ref ((StaticBox<slice<@string>>)ᏑNames).ValueSlot;
public static readonly ж<Pt> ᏑWhere = new StaticBox<Pt>(default(Pt));
public static ref Pt Where => ref ((StaticBox<Pt>)ᏑWhere).ValueSlot;
public static readonly ж<map<@string, nint>> ᏑTab = new StaticBox<map<@string, nint>>(new map<@string, nint>{});
public static ref map<@string, nint> Tab => ref ((StaticBox<map<@string, nint>>)ᏑTab).ValueSlot;
public static readonly ж<array<nint>> ᏑArr = new StaticBox<array<nint>>(new array<nint>(3));
public static ref array<nint> Arr => ref ((StaticBox<array<nint>>)ᏑArr).ValueSlot;
public static readonly ж<Func<@string>> ᏑHook = new StaticBox<Func<@string>>([GoFunc("init.func1")] () => "default");
public static ref Func<@string> Hook => ref ((StaticBox<Func<@string>>)ᏑHook).ValueSlot;
public static error Err;
public static ж<Pt> Ptr = ᏑWhere;
public static readonly ж<nint> ᏑReset = new StaticBox<nint>(default(nint));
public static ref nint Reset => ref ((StaticBox<nint>)ᏑReset).ValueSlot;
public static readonly ж<Line> ᏑRoute = new StaticBox<Line>(default(Line));
public static ref Line Route => ref ((StaticBox<Line>)ᏑRoute).ValueSlot;
public static readonly ж<array<Pt>> ᏑCells = new StaticBox<array<Pt>>(new array<Pt>(2));
public static ref array<Pt> Cells => ref ((StaticBox<array<Pt>>)ᏑCells).ValueSlot;
public static readonly ж<sync.Mutex> ᏑGuard = new StaticBox<sync.Mutex>(default(sync.Mutex));
public static ref sync.Mutex Guard => ref ((StaticBox<sync.Mutex>)ᏑGuard).ValueSlot;

partial struct Line {
    public Pt From, To;
}

public static ж<nint> CountAddress() { return ᏑCount; }

public static (nint, slice<@string>, Pt, /*[3]*/ array<nint>, nint, Line, /*[2]*/ array<Pt>, bool) ShowAddressed() {
    var free = ᏑGuard.TryLock();
    if (free) {
        ᏑGuard.Unlock();
    }
    return (Count, Names, Where, Arr.Clone(), Reset, Route, Cells.Clone(), free);
}

public static partial (nint, slice<@string>, Pt, nint, /*[3]*/ array<nint>, @string, error, nint) Show() {
    var evalᴛ1 = len(Tab);
    var evalᴛ2 = Hook();
    return (Count, Names, Where, evalᴛ1, Arr.Clone(), evalᴛ2, Err, Reset);
}

} // end lib_package
