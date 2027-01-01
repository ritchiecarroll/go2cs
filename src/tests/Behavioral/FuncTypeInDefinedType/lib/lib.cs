namespace go.FuncTypeInDefinedType;

partial class lib_package {

public partial struct Hooksᴛ1 /*dyn*/ {
    public nint ID;
}

partial struct Hooks /*[]Func<Hooksᴛ1, @string>*/;
public partial struct Tableᴛ1 /*dyn*/ {
    public @string Name;
}

partial struct Table /*map[@string, Func<@string, (Tableᴛ1, error)>]*/;
partial struct hiddenᴛ1 /*dyn*/ {
    internal nint h;
}

partial struct hidden /*[]Func<hiddenᴛ1, nint>*/;
partial struct Point {
    public nint X;
}
public partial struct Moversᴛ1 /*dyn*/ {
    public nint DX;
}

public partial struct Moversᴛ2 /*dyn*/ {
    public Point P;
}

partial struct Movers /*[2]Func<ж<Point>, Moversᴛ1, Moversᴛ2>*/;
public partial struct Doneᴛ1 /*dyn*/ {
    public bool OK;
}

partial struct Done /*chan Func<Doneᴛ1>*/;
partial struct Ptrᴛ1 /*dyn*/ {
    public nint Q;
}

partial struct Ptr /*ж<Func<Ptrᴛ1, nint>>*/;

internal static partial slice<@string> /*out*/ Run⁔(/*this*/ Hooks h, nint id) {
    slice<@string> @out = default;

    foreach (var (_, f) in range<Func<Hooksᴛ1, @string>>(h)) {
        @out = append(@out, f(new Hooksᴛ1(id)));
    }
    return @out;
}

public static partial nint Hidden(nint n) { return new hidden(new Func<hiddenᴛ1, nint>[]{[GoFunc("Hidden.func1")] (hiddenᴛ1 s) => s.h + 1}.slice())[0](new hiddenᴛ1(n)); }

public static partial @string Lookup(Table t, @string k) {
    var (s, err) = t[k](k);
    if (err != nil) {
        return err.Error();
    }
    return s.Name;
}

public partial struct Genᴛ1 /*dyn*/ {
    public nint N;
}

partial struct Gen<T> /*[]Func<T, Genᴛ1, T>*/;

} // end lib_package
