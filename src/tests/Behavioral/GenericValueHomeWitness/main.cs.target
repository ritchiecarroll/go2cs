namespace go;

using fmt = fmt_package;
using dirty = GenericValueHomeWitness.dirty_package;
using mid = GenericValueHomeWitness.mid_package;
using GenericValueHomeWitness;

partial class main_package {

partial struct builder {
    internal ж<dirty.Map<@string, dirty.CloneableMap<@string, @string>, dirty.CloneableΔshapeDyn<dirty.CloneableMap<@string, @string>, dirty.CloneableMap<@string, @string>>>> dirs;
    internal ж<dirty.Map<@string, dirty.CloneableMap<@string, nint>, dirty.CloneableΔshapeDyn<dirty.CloneableMap<@string, nint>, dirty.CloneableMap<@string, nint>>>> idx;
}

// Hoisted @string literals (single allocation; Go keeps these in RODATA)
private static readonly @string mainˢ = "main"u8;

internal static partial void main() {
    builder b = default;
    fmt.Println(b.dirs == nil);

    var @base = new map<@string, dirty.CloneableMap<@string, @string>>{["d"] = new map<@string, @string>{["f"] = "old"}};
    b.dirs = dirty.NewMap<@string, dirty.CloneableMap<@string, @string>, dirty.CloneableΔshapeDyn<dirty.CloneableMap<@string, @string>, dirty.CloneableMap<@string, @string>>>(@base);
    b.dirs.Change((@string)"d", [GoFunc("main.func1")] (dirty.CloneableMap<@string, @string> vΔ1) => {
        vΔ1["f"] = "new";
    });
    var (v, ok) = b.dirs.Get((@string)"d");
    fmt.Println(v, ok, @base["d"]);

    b.idx = dirty.Default();
    mid.Bump(b.idx, "a");
    mid.Bump(dirty.Shared, "a");
    var (w, _) = b.idx.Get((@string)"a");
    fmt.Println(w, b.idx == dirty.Shared);

    var l = dirty.Lists();
    var c = l.Copy();
    c[0] = 9;
    fmt.Println(c, l.V.Elems);
    dirty.Holder<dirty.List<@string>, slice<@string>, dirty.CloneableΔshapeDyn<dirty.List<@string>, slice<@string>>> own = default;
    own.V.Elems = ["s"];
    fmt.Println(own.Copy());

    mid.Mark = dirty.Tagged();
    mid.Mark.V = mainˢ;
    var evalᴛ1 = mid.Mark.Name();
    var evalᴛ2 = dirty.Tagged();
    var evalᴛ3 = evalᴛ2.Name();
    fmt.Println(evalᴛ1, mid.Mark.ΔU, evalᴛ3);
    fmt.Printf("%T\n%T\n%T\n"u8, b.idx.OrTypedNil(), own, mid.Mark);
    any a = mid.Mark;
    var (_, same) = a._<dirty.Marked<dirty.Tag, nint, dirty.MarkerΔshapeDyn<dirty.Tag, nint>>>(ᐧ);
    fmt.Println(same);

    dirty.Marker<nint> m = new dirty_TagᴠMarker(((dirty.Tag)(@string)"x"));
    dirty.Marker<nint> n = new dirty_TagᴠMarker(((dirty.Tag)(@string)"x"));
    var seen = new map<dirty.Marker<nint>, nint>{[m] = 1};
    seen[n]++;
    var (t, isTag) = m._<dirty.Tag>(ᐧ);
    var evalᴛ4 = AreEqual(m, n);
    var evalᴛ5 = m.Name();
    fmt.Printf("%T %v %v %v %v %v\n"u8, m, evalᴛ4, seen[m], evalᴛ5, t, isTag);
}

} // end main_package
