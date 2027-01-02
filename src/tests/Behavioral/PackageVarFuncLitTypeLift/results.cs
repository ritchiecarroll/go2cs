namespace go;

using fmt = fmt_package;

partial class main_package {


partial struct tableᴛ1 /*dyn*/ {
    internal @string name;
    internal nint n;
}
internal static tableᴛ1 table = func([GoFunc("init.func3")] tableᴛ1 () => {
    return new tableᴛ1("a", 1);
})();


partial struct listᴛ1 /*dyn*/ {
    internal @string k, v;
}
internal static slice<listᴛ1> list = func([GoFunc("init.func4")] slice<listᴛ1> () => {
    return slice<listᴛ1>([new("k", "v")]);
})();


partial struct ptrᴛ1 /*dyn*/ {
    internal nint m;
}
internal static ж<ptrᴛ1> ptr = func([GoFunc("init.func5")] ж<ptrᴛ1> () => {
    return Ꮡ(new ptrᴛ1(3));
})();


partial struct byNameᴛ1 /*dyn*/ {
    internal nint a, b;
}
internal static map<@string, byNameᴛ1> byName = func([GoFunc("init.func6")] map<@string, byNameᴛ1> (nint n) => {
    return new map<@string, byNameᴛ1>{["k"] = new(n, 2)};
})(5);


partial interface faceᴛ1 /*dyn*/ {
    @string String();
}
internal static faceᴛ1 face = func([GoFunc("init.func7")] faceᴛ1 () => {
    return ((stringer)7);
})();

partial struct stringer /*num:nint*/;

internal static @string String(this stringer s) { return fmt.Sprint("s", (nint)s); }


partial struct makerᴛ1 /*dyn*/ {
    internal nint z;
}
internal static Func<makerᴛ1> maker = func([GoFunc("init.func8")] Func<makerᴛ1> () => {
    return [GoFunc("init.func8.1")] () => new makerᴛ1(9);
})();


partial struct namedᴛ1 /*dyn*/ {
    internal nint q;
}
internal static namedᴛ1 named = func([GoFunc("init.func9")] namedᴛ1 () => {
    namedᴛ1 r = default;
    r.q = 8;
    return r;
})();


partial struct firstᴛ1 /*dyn*/ {
    internal nint f;
}
internal static firstᴛ1 first = func([GoFunc("init.func10")] firstᴛ1 () => {
    return new firstᴛ1(1);
})();

partial struct secondᴛ1 /*dyn*/ {
    internal @string s;
}
internal static slice<secondᴛ1> second = func([GoFunc("init.func11")] slice<secondᴛ1> () => {
    return slice<secondᴛ1>([new("two")]);
})();

internal static ж<addressedᴛ1> pointed;
internal static void initᴛpointed() { pointed = Ꮡaddressed; }


partial struct addressedᴛ1 /*dyn*/ {
    internal array<nint> v = new(2);
}
internal static readonly ж<addressedᴛ1> Ꮡaddressed = new StaticBox<addressedᴛ1>(func([GoFunc("init.func12")] addressedᴛ1 () => {
    return new addressedᴛ1(array<nint>([table.n, 6]));
})());
internal static ref addressedᴛ1 addressed => ref ((StaticBox<addressedᴛ1>)Ꮡaddressed).ValueSlot;


partial struct derefedᴛ1 /*dyn*/ {
    internal nint h;
}
internal static derefedᴛ1 derefed;
internal static void initᴛderefed() { derefed = func([GoFunc("init.func13")] ж<derefedᴛ1> () => {
    return Ꮡ(new derefedᴛ1(6));
})().Value; }


partial struct passedᴛ1 /*dyn*/ {
    internal nint s;
}
internal static passedᴛ1 passed;
internal static void initᴛpassed() { passed = same(func([GoFunc("init.func14")] passedᴛ1 () => {
    return new passedᴛ1(14);
})()); }


partial struct chosenᴛ1 /*dyn*/ {
    internal nint w;
}
internal static ж<chosenᴛ1> chosen;
internal static void initᴛchosen() { chosen = new map<@string, ж<chosenᴛ1>>{["a"] = func([GoFunc("init.func15")] ж<chosenᴛ1> () => {
    return Ꮡ(new chosenᴛ1(18));
})()}["a"]; }


partial struct twiceᴛ1 /*dyn*/ {
    internal nint q2;
}
internal static slice<twiceᴛ1> twice;
internal static void initᴛtwice() { twice = new twiceᴛ1[]{func([GoFunc("init.func16")] twiceᴛ1 () => {
    return new twiceᴛ1(1);
})(), func([GoFunc("init.func17")] twiceᴛ1 () => {
    return new twiceᴛ1(2);
})()}.slice(); }

internal static T same<T>(T v) {
    v = v.ΔCopy();

    return v;
}


partial struct uncalledᴛ1 /*dyn*/ {
    internal nint u;
}
internal static Func<uncalledᴛ1> uncalled = [GoFunc("init.func18")] () => new uncalledᴛ1(11);


internal partial struct uncalled_func_R0 /*dyn*/ {
    internal nint x, y;
}
internal static uncalled_func_R0 pair;
internal static nint size;
internal static void initᴛpair() { var tupleᴛ1ʗ = func([GoFunc("init.func19")] (uncalled_func_R0, nint) () => {
    return (new uncalled_func_R0(1, 2), 2);
})(); pair = tupleᴛ1ʗ.Item1; size = tupleᴛ1ʗ.Item2; }

internal static map<@string, EmptyStruct> set;
internal static void initᴛset() { set = func([GoFunc("init.func20")] map<@string, EmptyStruct> () => {
    return new map<@string, EmptyStruct>{["a"] = new()};
})(); }


partial struct takingᴛ1 /*dyn*/ {
    internal nint t;
}
internal static Func<takingᴛ1, nint> taking = [GoFunc("init.func21")] (takingᴛ1 p) => p.t;

internal static partial void showResults() {
    pointed.Value.v[0]++;
    var evalᴛ1 = face.String();
    var evalᴛ2 = maker();
    fmt.Println(table, list[0].v, (~ptr).m, byName["k"].a, evalᴛ1, evalᴛ2.z, named, first.f, second[0].s, addressed.ΔClone());
    var evalᴛ3 = len(set);
    var evalᴛ4 = uncalled();
    var evalᴛ5 = taking(new takingᴛ1(12));
    fmt.Println(derefed, passed.s, (~chosen).w, twice, pair.y, size, evalᴛ3, evalᴛ4.u, evalᴛ5);

    table = new tableᴛ1("b", 2);
    var other = table;
    other.n++;
    fmt.Println(table == other, table, other);
}

} // end main_package
