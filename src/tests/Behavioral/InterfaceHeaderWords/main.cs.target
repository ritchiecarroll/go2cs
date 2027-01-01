namespace go;

using fmt = fmt_package;
using Δmath = math_package;
using reflect = reflect_package;
using @unsafe = unsafe_package;

partial class main_package {

partial struct eface {
    internal @unsafe.Pointer rtype;
    internal @unsafe.Pointer data;
}

internal static ж<eface> unpackEFace(any objʗp) {
    ref var obj = ref heap(objʗp, out var Ꮡobj);

    return Ꮡobj.Reinterpret<any, eface>();
}

internal static any /*i*/ packEFace(@unsafe.Pointer rtype, @unsafe.Pointer data) {
    ref var i = ref heap<any>(out var Ꮡi);

    global::go.golib.HeaderStore.Store(Ꮡi.Reinterpret<any, eface>(), new eface(rtype: rtype, data: data));
    return i;
}

partial struct ifaceHeader {
    internal array<any> _ = new(0);
    public @unsafe.Pointer Type;
    public @unsafe.Pointer Data;
}

internal static @unsafe.Pointer typeOf(any tʗp) {
    ref var t = ref heap(tʗp, out var Ꮡt);

    return (Ꮡt.Reinterpret<any, ifaceHeader>()).Type;
}

partial struct value {
    internal @unsafe.Pointer typ;
    internal @unsafe.Pointer ptr;
}

internal static value valueOfIface(any vʗp) {
    ref var v = ref heap(vʗp, out var Ꮡv);

    var p = Ꮡv.Reinterpret<any, ifaceHeader>();
    return new value(typ: p.Type, ptr: p.Data);
}

internal static any /*x*/ getIface(this value v) {
    ref var x = ref heap<any>(out var Ꮡx);

    global::go.golib.HeaderStore.Store(Ꮡx.Reinterpret<any, ifaceHeader>(), new ifaceHeader(Type: v.typ, Data: v.ptr));
    return x;
}

partial struct point {
    public nint X, Y;
}

partial struct info {
    internal @string name;
}

partial struct MessageState {
    internal ж<info> atomicMessageInfo;
}

partial struct messageState /*MessageState*/;

partial struct message {
    internal MessageState state;
    internal int32 sizeCache;
    internal @string name;
}

internal static ж<messageState> messageStateOf(ж<message> m) {
    return m.Reinterpret<message, messageState>();
}

internal static ж<message> message⁔(/*this*/ ж<messageState> Ꮡms) {
    return Ꮡms.Reinterpret<messageState, message>();
}

partial interface stringer {
    @string String();
}

partial struct number /*num:float64*/;

internal static @string String(this number n) { return fmt.Sprint("number ", (float64)n); }

partial struct itabHeader {
    internal @unsafe.Pointer itab;
    internal @unsafe.Pointer word;
}

partial struct pool {
    internal slice<float64> page;
    internal stringer scratch;
    internal ж<itabHeader> scratchP;
}

internal static stringer box(this ref pool p, number n) {
    if (cap(p.page) == len(p.page)) {
        p.page = new slice<float64>(0, 2);
    }

    p.page = append(p.page, (float64)n);
    var headerᴛ1 = p.scratchP;
    headerᴛ1.word = @unsafe.Pointer.FromPinnedBox(Ꮡ(p.page, len(p.page) - 1));
    global::go.golib.HeaderStore.Commit(headerᴛ1);
    return p.scratch;
}

partial struct small /*num:int32*/;

partial struct name /*@string*/;

partial struct list /*[]nint*/;

partial struct open /*bool*/;

internal static any swapped(any vʗp, @unsafe.Pointer data) {
    ref var v = ref heap(vʗp, out var Ꮡv);

    var headerᴛ1 = Ꮡv.Reinterpret<any, eface>();
    headerᴛ1.data = data;
    global::go.golib.HeaderStore.Commit(headerᴛ1);
    return v;
}

internal static void sameKinds() {
    var p = Ꮡ(new pool(scratch: ((number)0D)));
    p.scratchP = p.Ꮡscratch.Reinterpret<stringer, itabHeader>();
    var (a, b, c) = (p.box(2584D), p.box(-1D), p.box(3.25D));
    fmt.Println("pool", a, b, c, AreEqual(a, ((stringer)((number)2584D))), b._<stringer, number>() + 1D);

    ref var n = ref heap<int32>(out var Ꮡn);
    n = (int32)(-7);
    ref var s = ref heap<@string>(out var Ꮡs);
    s = "text";
    ref var l = ref heap<slice<nint>>(out var Ꮡl);
    l = slice<nint>([1, 2, 3]);
    ref var t = ref heap<bool>(out var Ꮡt);
    t = true;
    fmt.Printf("%#v %#v\n"u8, swapped((small)1, @unsafe.Pointer.FromPinnedBox(Ꮡn)), swapped((name)(@string)"a", @unsafe.Pointer.FromPinnedBox(Ꮡs)));
    fmt.Printf("%#v %#v\n"u8, swapped(new list(new nint[]{9}.slice()), @unsafe.Pointer.FromPinnedBox(Ꮡl)), swapped((open)false, @unsafe.Pointer.FromPinnedBox(Ꮡt)));

    ref var d = ref heap<small>(out var Ꮡd);
    d = (small)11;
    ref var e = ref heap<number>(out var Ꮡe);
    e = (number)1.5D;
    fmt.Printf("%#v %#v\n"u8, swapped((int32)1, @unsafe.Pointer.FromPinnedBox(Ꮡd)), swapped((float64)0D, @unsafe.Pointer.FromPinnedBox(Ꮡe)));
    var page = slice<float64>([0D, 8D, 9D]);
    fmt.Printf("%#v\n"u8, packEFace(unpackEFace((number)0D).rtype, @unsafe.Pointer.FromPinnedBox(Ꮡ(page, 1))));
    fmt.Printf("%#v\n"u8, swapped((number)0D, @unsafe.Add(@unsafe.Pointer.FromPinnedBox(Ꮡ(page, 0)), 16)));

    ref var bits = ref heap<uint64>(Δmath.Float64bits(2.5D), out var Ꮡbits);
    fmt.Printf("%#v %#v\n"u8, swapped((number)0D, @unsafe.Pointer.FromPinnedBox(Ꮡbits)), swapped((int64)0, @unsafe.Pointer.FromPinnedBox(Ꮡ(page, 1))));
}

internal static /*[2]*/ ж<array<@unsafe.Pointer>> words(ж<any> v) { return @unsafe.Pointer.ToArrayOf<@unsafe.Pointer>(@unsafe.Pointer.FromPinnedBox(v), 2); }

internal static void set<T>(ж<T> p, T v) { assign(p, v); }

internal static readonly ж<any> Ꮡn8 = new StaticBox<any>((int8)8);
internal static ref any n8 => ref ((StaticBox<any>)Ꮡn8).ValueSlot;

internal static void setWords(/*[2]*/ ж<array<@unsafe.Pointer>> p, /*[2]*/ array<@unsafe.Pointer> v) {
    v = v.Clone();

    p.Assign(v);
}

internal static void swap<T>(ж<T> a, ж<T> b) { builtin.swap(a, b); }

// Hoisted @string literals (single allocation; Go keeps these in RODATA)
private static readonly object twoˢ = (@string)"two"u8;

internal static void bothWords() {
    ref var n = ref heap<nint>(7, out var Ꮡn);
    ref var x = ref heap<any>(out var Ꮡx);
    x = (nint)1;
    ref var y = ref heap<any>(out var Ꮡy);
    y = twoˢ;
    words(Ꮡx).Assign(words(Ꮡy).Value);
    fmt.Println(x, y);

    x = 1.5D;
    swap(words(Ꮡx), words(Ꮡy));
    fmt.Println(x, y);

    y = Ꮡn;
    set(words(Ꮡx), words(Ꮡy).Value);
    fmt.Println(AreEqual(x, ((any)(Ꮡn))), x._<ж<nint>>().Value);

    setWords(words(Ꮡx), words(Ꮡn8).Value);
    fmt.Println(x);

    y = default;
    var (hx, hy) = (words(Ꮡx), words(Ꮡy));
    hx.Assign(hy.Value);
    fmt.Println(x, hx.Value[0] == nil, hx.Value[1] == nil);

    var hxᴛ1 = hx;
    var hyᴛ1 = hy;
    (var hxᴛ2, var hyᴛ2) = (new array<@unsafe.Pointer>(unpackWords((number)3D), 2), hx.Value.Clone());
    hxᴛ1.Assign(hxᴛ2);
    hyᴛ1.Assign(hyᴛ2);
    fmt.Println(x, y);

    stringer s = ((number)4D);
    var evalᴛ1 = unpackEFace(s);
    var evalᴛ2 = unpackEFace(s);
    (@unsafe.Pointer.ToArrayOf<@unsafe.Pointer>(@unsafe.Pointer.FromPinnedBox(Ꮡx), 2)).Assign(array<@unsafe.Pointer>([evalᴛ1.rtype, evalᴛ2.data]));
    fmt.Println(x);
}

internal static slice<@unsafe.Pointer> unpackWords(any vʗp) {
    ref var v = ref heap(vʗp, out var Ꮡv);

    return words(Ꮡv).slice();
}

internal static void main() {
    var p = Ꮡ(new point(1, 2));
    var m = new map<@string, nint>{["a"] = 1};

    foreach (var (_, x) in range(slice<any>([(int32)1, (@string)"s", new point(3, 4), p.OrTypedNil(), m, default]))) {
        var evalᴛ1 = unpackEFace(x);
        var evalᴛ2 = reflect.TypeOf(x);
        var evalᴛ3 = unpackEFace(evalᴛ2);
        var agree = evalᴛ1.rtype == evalᴛ3.data;
        fmt.Printf("%T reflect agrees %v\n"u8, x, agree);
    }

    fmt.Println("typeOf same type", typeOf((int32)1) == typeOf((int32)2));
    fmt.Println("typeOf other type", typeOf((int32)1) == typeOf((int64)1));
    fmt.Println("typeOf pointer vs value", typeOf(p.OrTypedNil()) == typeOf(new point()));
    fmt.Println("typeOf nil", typeOf(default) == nil);

    fmt.Println("round trip int32", AreEqual(valueOfIface((int32)7).getIface(), ((any)(int32)7)));
    fmt.Println("round trip string", AreEqual(valueOfIface("str").getIface(), ((any)(@string)("str"u8))));
    fmt.Println("round trip struct", AreEqual(valueOfIface(new point(5, 6)).getIface(), ((any)new point(5, 6))));
    fmt.Println("round trip pointer", AreEqual(valueOfIface(p.OrTypedNil()).getIface(), ((any)p.OrTypedNil())));
    fmt.Println("round trip map", valueOfIface(m).getIface()._<map<@string, nint>>()["a"]);
    fmt.Println("round trip nil", valueOfIface(default).getIface() == nil);

    var packed = packEFace(unpackEFace(p.OrTypedNil()).rtype, @unsafe.Pointer.FromPinnedBox(p));
    fmt.Println("pack pointer", AreEqual(packed, ((any)p.OrTypedNil())), packed._<ж<point>>().Y);

    var mm = Ꮡ(new message(name: "m"));
    var ms = messageStateOf(mm);
    ms.Value.atomicMessageInfo = Ꮡ(new info("mi"));
    global::go.golib.HeaderStore.Commit(ms);
    var evalᴛ4 = ms.message();
    var evalᴛ5 = evalᴛ4 == mm;
    var evalᴛ6 = ms.message();
    fmt.Println("message state", mm.state.atomicMessageInfo.name, evalᴛ5, evalᴛ6.name);

    sameKinds();
    bothWords();
}

} // end main_package
