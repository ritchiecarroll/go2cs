namespace go;

using fmt = fmt_package;
using reflect = reflect_package;
using Δsync = sync_package;
using @unsafe = unsafe_package;
using System.Runtime.CompilerServices;

partial class main_package {

partial struct iface {
    internal @unsafe.Pointer typ;
    internal @unsafe.Pointer ptr;
}

partial struct Δslice {
    internal @unsafe.Pointer data;
    internal nint len;
    internal nint cap;
}

public partial struct empty {
}
public partial struct pointer /*ж<nint>*/;
public partial struct pointerToEmpty /*ж<empty>*/;
partial struct labels /*map[@string, nint]*/;
partial struct raw /*[]byte*/;

public partial struct one {
    public ж<nint> P;
}

partial struct words {
    public ж<nint> Count;
    public ж<empty> Empty;
    public ж<EmptyStruct> Unit;
    public /*[0]*/ ж<array<nint>> None;
    public /*[3]*/ ж<array<EmptyStruct>> Units;
    public pointer Named;
    public pointerToEmpty NamedE;
    public ж<one> Nested;
}

internal static @unsafe.Pointer noescape(@unsafe.Pointer p) {
    return p;
}

internal static ж<T> noescapeOf<T>(ж<T> p) {
    return p;
}

internal static @unsafe.Pointer wordOf(ж<reflect.Value> v) {
    return (v.Reinterpret<reflect.Value, iface>()).ptr;
}

internal static partial Δslice grow(reflect.Type t, ж<Δslice> Ꮡs, nint n) {
    ref var s = ref Ꮡs.DerefOrNull();

    var Δarray = reflect.New(reflect.ArrayOf(n, t.Elem()));
    reflect.Copy(Δarray.Elem(), reflect.NewAt(t, @unsafe.Pointer.FromPinnedBox(Ꮡs)).Elem());
    return new Δslice(data: (@unsafe.Pointer)Δarray.Pointer(), len: s.len, cap: n);
}

internal static @string text(@unsafe.Pointer p) {
    return ~@unsafe.Pointer.To<@string>(p);
}

internal static void store(@unsafe.Pointer p, @unsafe.Pointer v) {
    @unsafe.Pointer.StoreWord(@unsafe.Pointer.To<@unsafe.Pointer>(p), v);
}

internal static partial (bool stored, any err) setNew(reflect.Value v) { bool stored = default; any err = default; GoFrame ᒐ = default; try {
    defer([GoFunc("setNew.func1")] () => {
        err = recover();
    }, ref ᒐ);
    @unsafe.Pointer p = v.Addr().UnsafePointer();
    @unsafe.Pointer n = (@unsafe.Pointer)reflect.New(v.Type().Elem()).Pointer();
    @unsafe.Pointer.StoreWord(@unsafe.Pointer.To<@unsafe.Pointer>(p), n);
    (stored, err) = (@unsafe.Pointer.LoadWord(@unsafe.Pointer.To<@unsafe.Pointer>(p)) == n && !v.IsNil(), default);
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } return (stored, err); }

internal static void noescapes() {
    ref var n = ref heap<nint>(out var Ꮡn);
    n = 5;
    ref var p = ref heap<ж<nint>>(out var Ꮡp);
    p = (ж<nint>)nil;
    var evalᴛ1 = noescape(@unsafe.Pointer.FromPinnedBox(Ꮡn));
    var evalᴛ2 = noescape(nil);
    fmt.Println(~Ꮡn, evalᴛ2 == nil);
    global::go.golib.HeaderStore.StoreSlot(Ꮡp, Ꮡn);
    p.Value = 6;
    ref var m = ref heap<map<@string, nint>>(new map<@string, nint>{["a"] = 1}, out var Ꮡm);
    (Ꮡm).Value["b"] = 2;
    noescapeOf(Ꮡn).Value++;
    var evalᴛ3 = p == Ꮡn;
    var evalᴛ4 = len(m);
    var evalᴛ5 = noescapeOf(Ꮡp);
    fmt.Println(n, evalᴛ3, evalᴛ4, evalᴛ5.ValueSlot == p);
}

internal static void values() {
    var m = new map<@string, slice<nint>>{["k"] = [1, 2]};

    for (var it = reflect.ValueOf(m).MapRange(); it.Next(); ) {
        ref var k = ref heap<reflect.Value>(out var Ꮡk);
        k = it.Key();
        ref var vΔ1 = ref heap<reflect.Value>(out var ᏑvΔ1);
        vΔ1 = it.Value();
        var evalᴛ1 = wordOf(Ꮡk);
        var evalᴛ2 = wordOf(ᏑvΔ1);
        fmt.Println(~@unsafe.Pointer.To<@string>(evalᴛ1), ~@unsafe.Pointer.To<slice<nint>>(evalᴛ2));
    }

    ref var n = ref heap<nint>(7, out var Ꮡn);
    ref var v = ref heap<reflect.Value>(reflect.ValueOf(Ꮡn), out var Ꮡv);
    fmt.Println(~@unsafe.Pointer.To<nint>(wordOf(Ꮡv)));
}

internal static void containers() {
    ref var m = ref heap<map<@string, nint>>(new map<@string, nint>{["a"] = 1}, out var Ꮡm);
    ref var word = ref heap<@unsafe.Pointer>(~Ꮡ(@unsafe.Pointer.OfWordValue(m)), out var Ꮡword);
    fmt.Println(~Ꮡword.Reinterpret<@unsafe.Pointer, map<@string, nint>>(), ~Ꮡword.Reinterpret<@unsafe.Pointer, labels>());
    reflect.NewAt(reflect.TypeFor<map<@string, nint>>(), @unsafe.Pointer.FromBox(Ꮡword)).Elem().SetMapIndex(reflect.ValueOf("b"), reflect.ValueOf((nint)2));
    fmt.Println(len(m), m["b"]);

    ref var n = ref heap<nint>(9, out var Ꮡn);
    ref var o = ref heap<one>(new one(Ꮡn), out var Ꮡo);
    word = @unsafe.Pointer.LoadWord(@unsafe.Pointer.To<@unsafe.Pointer>(@unsafe.Pointer.FromPinnedBox(Ꮡo)));
    var held = reflect.NewAt(reflect.TypeFor<one>(), @unsafe.Pointer.FromBox(Ꮡword)).Elem().Interface()._<one>();
    fmt.Println(held.P == Ꮡn, held.P.Value);

    word = default;
    fmt.Println(~Ꮡword.Reinterpret<@unsafe.Pointer, map<@string, nint>>() == nil, reflect.NewAt(reflect.TypeFor<one>(), @unsafe.Pointer.FromBox(Ꮡword)).Elem().Field(0).IsNil());
}

internal static void slices() {
    ref var s = ref heap<slice<@string>>(slice<@string>(["a", "b"]), out var Ꮡs);
    var h = Ꮡs.Reinterpret<slice<@string>, Δslice>();
    global::go.golib.HeaderStore.Store(h, grow(reflect.TypeOf(s), h, 5));
    h.len++;
    s[2] = "c";
    fmt.Println(s, len(s), cap(s));

    ref var none = ref heap<slice<one>>(out var Ꮡnone);
    h = Ꮡnone.Reinterpret<slice<one>, Δslice>();
    global::go.golib.HeaderStore.Store(h, grow(reflect.TypeOf(none), h, 2));
    fmt.Println(len(none), cap(none), none == nil);

    ref var b = ref heap<slice<byte>>(out var Ꮡb);
    b = slice<byte>("bytes"u8);
    ref var r = ref heap<raw>(out var Ꮡr);
    r = (raw)slice<byte>((@string)"raw text"u8);
    fmt.Println(text(@unsafe.Pointer.FromPinnedBox(Ꮡb)), text(@unsafe.Pointer.FromPinnedBox(Ꮡr)), len(text(@unsafe.Pointer.FromPinnedBox(@new<slice<byte>>()))));
}

internal static partial void pointers() {
    ref var w = ref heap(new words(), out var Ꮡw);
    var v = reflect.ValueOf(Ꮡw).Elem();

    foreach (var i in range(v.NumField())) {
        var (stored, err) = setNew(v.Field(i));
        fmt.Println(v.Type().Field(i).Name, stored, err);
    }

    (w.Count.Value, w.Named.Value) = (3, 4);
    w.Nested.P = w.Count;
    fmt.Println(w.Count.Value, w.Named.Value, w.Nested.P.Value, w.Empty.Value, /* len(*w.None) */ (nint)0, /* len(w.Units) */ (nint)3);
    @unsafe.Pointer word = ~Ꮡ(@unsafe.Pointer.FromPinnedBox<nint>(w.Named));
    fmt.Println(~@unsafe.Pointer.To<nint>(word), word == @unsafe.Pointer.FromPinnedBox<nint>(w.Named));
    store(@unsafe.Pointer.FromBox(Ꮡw.ᏑNamed), @unsafe.Pointer.FromPinnedBox(w.Count));
    fmt.Println(w.Named.Value, (ж<nint>)(w.Named) == w.Count);
    store(@unsafe.Pointer.FromBox(Ꮡw.ᏑNamed), nil);
    fmt.Println(w.Named == nil);
}

internal partial struct firstWords_two /*dyn*/ {
    public ж<nint> P;
    public nint N;
}

internal partial struct firstWords_nested /*dyn*/ {
    public one O;
}

internal partial struct firstWords_count /*dyn*/ {
    public nint N;
}

internal partial struct firstWords_pair /*dyn*/ {
    public int32 A, B;
}

internal partial struct firstWords_labels /*dyn*/ {
    public map<@string, nint> M;
}

internal partial struct firstWords_text /*dyn*/ {
    public @string S;
    public nint N;
}

internal static void firstWords() {
    ref var n = ref heap<nint>(9, out var Ꮡn);
    @unsafe.Pointer p = @unsafe.Pointer.FromPinnedBox(Ꮡn);
    ref var two = ref heap<firstWords_two>(new firstWords_two(Ꮡn, 1), out var Ꮡtwo);
    ref var nested = ref heap<firstWords_nested>(new firstWords_nested(new one(Ꮡn)), out var Ꮡnested);
    ref var Δarray = ref heap<array<ж<nint>>>(array<ж<nint>>([Ꮡn, default]), out var Ꮡarray);
    ref var count = ref heap<firstWords_count>(new firstWords_count(5), out var Ꮡcount);
    ref var pair = ref heap<firstWords_pair>(new firstWords_pair(1, 2), out var Ꮡpair);
    ref var bytes = ref heap<array<byte>>(array<byte>(8, [1, 2]), out var Ꮡbytes);
    ref var labels = ref heap<firstWords_labels>(new firstWords_labels(new map<@string, nint>{["a"] = 1}), out var Ꮡlabels);
    ref var text = ref heap<firstWords_text>(new firstWords_text("abc", 1), out var Ꮡtext);
    fmt.Println(@unsafe.Pointer.LoadWord(@unsafe.Pointer.To<@unsafe.Pointer>(@unsafe.Pointer.FromPinnedBox(Ꮡtwo))) == p, @unsafe.Pointer.LoadWord(@unsafe.Pointer.To<@unsafe.Pointer>(@unsafe.Pointer.FromPinnedBox(Ꮡnested))) == p, @unsafe.Pointer.LoadWord(@unsafe.Pointer.To<@unsafe.Pointer>(@unsafe.Pointer.FromPinnedBox(Ꮡarray))) == p);
    fmt.Println((uintptr)(@unsafe.Pointer.LoadWord(@unsafe.Pointer.To<@unsafe.Pointer>(@unsafe.Pointer.FromPinnedBox(Ꮡcount)))), (uintptr)(@unsafe.Pointer.LoadWord(@unsafe.Pointer.To<@unsafe.Pointer>(@unsafe.Pointer.FromPinnedBox(Ꮡpair)))), (uintptr)(@unsafe.Pointer.LoadWord(@unsafe.Pointer.To<@unsafe.Pointer>(@unsafe.Pointer.FromPinnedBox(Ꮡbytes)))));
    fmt.Println(@unsafe.Pointer.LoadWord(@unsafe.Pointer.To<@unsafe.Pointer>(@unsafe.Pointer.FromPinnedBox(Ꮡlabels))) == ~Ꮡ(@unsafe.Pointer.OfWordValue(labels.M)), ~@unsafe.Pointer.To<byte>(@unsafe.Pointer.LoadWord(@unsafe.Pointer.To<@unsafe.Pointer>(@unsafe.Pointer.FromPinnedBox(Ꮡtext)))));
    (two.P, labels.M) = (default, default);
    fmt.Println(@unsafe.Pointer.LoadWord(@unsafe.Pointer.To<@unsafe.Pointer>(@unsafe.Pointer.FromPinnedBox(Ꮡtwo))) == nil, @unsafe.Pointer.LoadWord(@unsafe.Pointer.To<@unsafe.Pointer>(@unsafe.Pointer.FromPinnedBox(Ꮡlabels))) == nil);
}

partial struct counted_Nest /*dyn*/ {
    public nuint K;
    public map<@string, nint> M;
}

partial struct counted {
    public nint N;
    public ж<nint> P;
    public @string Text;
    public float64 F;
    public array<int64> Two = new(2);
    public int32 A, B;
    public counted_Nest Nest;
}

internal static @unsafe.Pointer word<T>(ж<T> v) { return ~Ꮡ(@unsafe.Pointer.LoadWord(@unsafe.Pointer.To<@unsafe.Pointer>(@unsafe.Pointer.FromPinnedBox(v)))); }

internal static uintptr load(@unsafe.Pointer p) { return (uintptr)(@unsafe.Pointer.LoadWord(@unsafe.Pointer.To<@unsafe.Pointer>(p))); }

internal static void numbers() {
    ref var i = ref heap<nint>(out var Ꮡi);
    i = 54;
    ref var u = ref heap<uint64>(out var Ꮡu);
    u = (uint64)55;
    ref var f = ref heap<float64>(out var Ꮡf);
    f = 1.5D;
    var list = slice<nint>([56, 57]);
    var bytes = slice<byte>([1, 0, 0, 0, 0, 0, 0, 0, 2, 0, 0, 0, 0, 0, 0, 0]);
    fmt.Println((uintptr)(~Ꮡ(@unsafe.Pointer.LoadWord(@unsafe.Pointer.To<@unsafe.Pointer>(@unsafe.Pointer.FromPinnedBox(Ꮡi))))), (uintptr)(~Ꮡ(@unsafe.Pointer.LoadWord(@unsafe.Pointer.To<@unsafe.Pointer>(@unsafe.Pointer.FromPinnedBox(Ꮡu))))), (uintptr)(~Ꮡ(@unsafe.Pointer.LoadWord(@unsafe.Pointer.To<@unsafe.Pointer>(@unsafe.Pointer.FromPinnedBox(Ꮡf))))));
    fmt.Println((uintptr)(~Ꮡ(@unsafe.Pointer.LoadWord(@unsafe.Pointer.To<@unsafe.Pointer>(@unsafe.Pointer.FromPinnedBox(Ꮡ(list, 1)))))), (uintptr)(~Ꮡ(@unsafe.Pointer.LoadWord(@unsafe.Pointer.To<@unsafe.Pointer>(@unsafe.Pointer.FromPinnedBox(Ꮡ(bytes, 8)))))));

    var c = Ꮡ(new counted(N: 61, P: Ꮡi, Text: "t", F: 2.5D, Two: array<int64>([62, 63]), A: 1, B: 2));
    c.Nest.K = 64;
    fmt.Println((uintptr)(@unsafe.Pointer.LoadWord(@unsafe.Pointer.To<@unsafe.Pointer>(@unsafe.Pointer.FromPinnedBox(c)))), (uintptr)(~Ꮡ(@unsafe.Pointer.LoadWord(@unsafe.Pointer.To<@unsafe.Pointer>(@unsafe.Pointer.FromPinnedBox(c.ᏑN))))), (uintptr)(~Ꮡ(@unsafe.Pointer.LoadWord(@unsafe.Pointer.To<@unsafe.Pointer>(@unsafe.Pointer.FromPinnedBox(c.ᏑF))))));
    fmt.Println((uintptr)(@unsafe.Pointer.LoadWord(@unsafe.Pointer.To<@unsafe.Pointer>(@unsafe.Pointer.FromPinnedBox(c.ᏑTwo)))), (uintptr)(~Ꮡ(@unsafe.Pointer.LoadWord(@unsafe.Pointer.To<@unsafe.Pointer>(@unsafe.Pointer.FromPinnedBox(c.at(counted.ᏑTwo, 1)))))), (uintptr)(@unsafe.Pointer.LoadWord(@unsafe.Pointer.To<@unsafe.Pointer>(@unsafe.Pointer.FromPinnedBox(c.ᏑNest)))));
    fmt.Println(load(@unsafe.Pointer.FromPinnedBox(c)), load(@unsafe.Pointer.FromPinnedBox(c.ᏑF)), load(@unsafe.Pointer.FromPinnedBox(c.ᏑTwo)), load(@unsafe.Pointer.FromPinnedBox(c.ᏑNest)));
    fmt.Println(load(@unsafe.Add(@unsafe.Pointer.FromPinnedBox(c), /* unsafe.Offsetof(c.F) */ (uintptr)32)), load(@unsafe.Add(@unsafe.Pointer.FromPinnedBox(c), /* unsafe.Offsetof(c.A) */ (uintptr)56)), load(@unsafe.Add(@unsafe.Pointer.FromPinnedBox(c), /* unsafe.Offsetof(c.P) */ (uintptr)8)) == (uintptr)Ꮡi);
    fmt.Println((uintptr)word(Ꮡi), (uintptr)word(c.ᏑF), (uintptr)word(c), word(c.ᏑP) == @unsafe.Pointer.FromPinnedBox(Ꮡi));
}

internal partial struct oneMap_inner /*dyn*/ {
    public map<@string, nint> M;
}

internal partial struct oneMap_outer /*dyn*/ {
    public oneMap_inner I;
}

internal static void oneMap() {
    foreach (var (_, vᴛ1) in range(slice<any>([new oneMap_inner(new map<@string, nint>{["a"] = 1}), new oneMap_outer(new oneMap_inner(new map<@string, nint>{["b"] = 2})), array<map<@string, nint>>([new map<@string, nint>{["c"] = 3}]), new oneMap_inner()]))) {
        ref var v = ref heap<any>(out var Ꮡv);
        v = vᴛ1;

        ref var p = ref heap<@unsafe.Pointer>((Ꮡv.Reinterpret<any, iface>()).ptr, out var Ꮡp);
        var m = ~Ꮡp.Reinterpret<@unsafe.Pointer, map<@string, nint>>();
        fmt.Println(m, m == nil, ~Ꮡp.Reinterpret<@unsafe.Pointer, labels>());
    }
}

partial struct numbered {
    internal uintptr typ;
    internal @unsafe.Pointer word;
}

internal static partial void four(@string name, Func<bool> right) {
    ref var group = ref heap(new Δsync.WaitGroup(), out var Ꮡgroup);
    ref var counts = ref heap(new array<nint>(4), out var Ꮡcounts);
    var start = new channel<EmptyStruct>(0);

    foreach (var g in range(len(counts))) {
        Ꮡgroup.Add(1);
        var startʗ1 = start;
        goǃ([MethodImpl(MethodImplOptions.NoInlining), GoFunc("four.func1")] () => { GoFrame ᒐ = default; try {
            defer(Ꮡgroup.Done, ref ᒐ);
            ᐸꟷ(startʗ1);
            foreach (var _ᴛ1 in range(5000)) {
                if (right()) {
                    Ꮡcounts.Value[g]++;
                }
            }
        } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } });
    }

    close(start);
    Ꮡgroup.Wait();
    fmt.Println(name, counts);
}

internal static Func<uintptr> hasher<K>(K key) {
    key = key.ΔCopy();

    ref var k = ref heap<any>(out var Ꮡk);

    k = (key).OrTypedNilOf();
    var i = Ꮡk.Reinterpret<any, numbered>();
    var iʗ1 = i;
    return [GoFunc("hasher[...].func1")] () => iʗ1.typ;
}

// Hoisted @string literals (single allocation; Go keeps these in RODATA)
private static readonly @string keyˢ = "key"u8;

internal partial struct readers_header /*dyn*/ {
    internal ж<byte> data;
    internal nint len, cap;
}

internal static partial void readers() {
    var hash = hasher(keyˢ);
    var want = hash();
    var hashʗ1 = hash;
    four("xsync", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("readers.func1")] () => hashʗ1() == want && want != 0);

    ref var v = ref heap<any>(out var Ꮡv);
    v = (nint)42;
    var words = Ꮡv.Reinterpret<any, iface>();
    var wordsʗ1 = words;
    four("interface", [GoFunc("readers.func2")] () => wordsʗ1.typ != nil && ~@unsafe.Pointer.To<nint>(wordsʗ1.ptr) == 42);
    var pair = @unsafe.Pointer.ToArrayOf<@unsafe.Pointer>(@unsafe.Pointer.FromPinnedBox(Ꮡv), 2);
    var pairʗ1 = pair;
    var wordsʗ2 = words;
    four("two words", [GoFunc("readers.func3")] () => pairʗ1.Value[0] == wordsʗ2.typ && ~@unsafe.Pointer.To<nint>(pairʗ1.Value[1]) == 42);
    fmt.Println(words.ptr == words.ptr, pair.Value[1] == pair.Value[1]);

    ref var value = ref heap<reflect.Value>(reflect.ValueOf("text"), out var Ꮡvalue);
    four("Value", [GoFunc("readers.func4")] () => ~@unsafe.Pointer.To<@string>(wordOf(Ꮡvalue)) == "text"u8);
    var ofValue = Ꮡvalue.Reinterpret<reflect.Value, iface>();
    var ofValueʗ1 = ofValue;
    four("one view of a Value", [GoFunc("readers.func5")] () => ofValueʗ1.typ != nil && ~@unsafe.Pointer.To<@string>(ofValueʗ1.ptr) == "text"u8);

    ref var b = ref heap<slice<byte>>(out var Ꮡb);
    b = slice<byte>("0123456789"u8);
    ref var s = ref heap<@string>(out var Ꮡs);
    s = "0123456789";
    foreach (var i in range(3)) {
        (b, s) = (b[1..], s[1..]);
        var (data, textΔ1) = ((uintptr)Ꮡ(b, 0), (uintptr)@unsafe.StringData(s));
        var ofSlice = Ꮡb.Reinterpret<slice<byte>, reflect.SliceHeader>();
        var ofSliceʗ1 = ofSlice;
        four("slice", [GoFunc("readers.func6")] () => ofSliceʗ1.Data == data && ofSliceʗ1.Len == 9 - i);
        var first = Ꮡb.Reinterpret<slice<byte>, reflect.StringHeader>();
        var firstʗ1 = first;
        four("slice's first words", [GoFunc("readers.func7")] () => firstʗ1.Data == data && firstʗ1.Len == 9 - i);
        var ofString = Ꮡs.Reinterpret<@string, reflect.StringHeader>();
        var ofStringʗ1 = ofString;
        four("string", [GoFunc("readers.func8")] () => ofStringʗ1.Data == textΔ1 && ofStringʗ1.Len == 9 - i);
    }

    ref var header = ref heap<readers_header>(new readers_header(Ꮡ(b, 0), 3, 5), out var Ꮡheader);
    var of = Ꮡheader.Reinterpret<readers_header, slice<byte>>();
    var ofʗ1 = of;
    four("slice of a header", [GoFunc("readers.func9")] () => len(ofʗ1.ValueSlot) == 3 && cap(ofʗ1.ValueSlot) == 5 && (ofʗ1.ValueSlot)[2] == '5');
    four("string of a slice", [GoFunc("readers.func10")] () => text(@unsafe.Pointer.FromPinnedBox(Ꮡb)) == "3456789"u8);
}

internal static void main() {
    firstWords();
    numbers();
    oneMap();
    noescapes();
    values();
    containers();
    slices();
    pointers();
    readers();
}

} // end main_package
