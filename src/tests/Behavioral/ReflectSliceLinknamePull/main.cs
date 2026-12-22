namespace go;

using fmt = fmt_package;
using reflect = reflect_package;
using @unsafe = unsafe_package;

partial class main_package {

partial struct eface {
    internal @unsafe.Pointer rtype;
    internal @unsafe.Pointer data;
}

partial struct sliceHeader {
    public @unsafe.Pointer Data;
    public nint Len;
    public nint Cap;
}

internal static ж<eface> unpackEFace(any objʗp) {
    ref var obj = ref heap(objʗp, out var Ꮡobj);

    return Ꮡobj.Reinterpret<any, eface>();
}

internal static @unsafe.Pointer rtypeOf(reflect.Type t) {
    return unpackEFace(t).data;
}

internal static any packEFace(@unsafe.Pointer rtype, @unsafe.Pointer data) {
    ref var i = ref heap<any>(out var Ꮡi);
    var e = Ꮡi.Reinterpret<any, eface>();
    e.rtype = rtype;
    global::go.golib.HeaderStore.Commit(e);
    e.data = data;
    global::go.golib.HeaderStore.Commit(e);
    return i;
}

/*linkname*/ internal static partial @unsafe.Pointer unsafe_New(@unsafe.Pointer rtype) {
    return reflect.GoLinknameUnsafeNew(rtype);
}

/*linkname*/ internal static partial void typedmemmove(@unsafe.Pointer rtype, @unsafe.Pointer dst, @unsafe.Pointer src) {
    reflect.GoLinknameTypedmemmove(rtype, dst, src);
}

/*linkname*/ internal static partial @unsafe.Pointer unsafe_NewArray(@unsafe.Pointer rtype, nint length) {
    return reflect.GoLinknameUnsafeNewArray(rtype, length);
}

/*linkname*/ internal static partial nint typedslicecopy(@unsafe.Pointer elemType, sliceHeader dst, sliceHeader src) {
    return reflect.GoLinknameTypedslicecopy(elemType, dst.Data, dst.Len, src.Data, src.Len);
}

partial struct sliceType {
    internal @unsafe.Pointer elemRType;
    internal uintptr elemSize;
}

internal static partial ж<sliceType> typeOfSlice(any s) {
    var elem = reflect.TypeOf(s).Elem();
    return Ꮡ(new sliceType(rtypeOf(elem), elem.Size()));
}

internal static @unsafe.Pointer UnsafeMakeSlice(this ref sliceType t, nint length, nint cap) {
    var header = Ꮡ(new sliceHeader(unsafe_NewArray(t.elemRType, cap), length, cap));
    return @unsafe.Pointer.FromPinnedBox(header);
}

internal static void UnsafeSet(this ref sliceType t, @unsafe.Pointer ptr, @unsafe.Pointer val) {
    global::go.golib.HeaderStore.Copy(@unsafe.Pointer.To<sliceHeader>(ptr), @unsafe.Pointer.To<sliceHeader>(val));
}

internal static void UnsafeSetNil(this ref sliceType t, @unsafe.Pointer ptr) {
    var header = @unsafe.Pointer.To<sliceHeader>(ptr);
    header.Len = 0;
    header.Cap = 0;
    header.Data = default;
}

internal static @unsafe.Pointer UnsafeGetIndex(this ref sliceType t, @unsafe.Pointer obj, nint index) {
    var header = @unsafe.Pointer.To<sliceHeader>(obj);
    return @unsafe.Add(header.Data, (uintptr)index * t.elemSize);
}

internal static void UnsafeGrow(this ref sliceType t, @unsafe.Pointer obj, nint newLength) {
    var header = @unsafe.Pointer.To<sliceHeader>(obj);
    if (newLength <= header.Cap) {
        header.Len = newLength;
        return;
    }
    nint newCap = header.Cap;
    if (newCap == 0) {
        newCap = newLength;
    }
    while (newCap < newLength) {
        newCap += newCap;
    }
    var newHeader = @unsafe.Pointer.To<sliceHeader>(t.UnsafeMakeSlice(header.Len, newCap));
    typedslicecopy(t.elemRType, newHeader.Value, header.Value);
    header.Data = newHeader.Data;
    header.Cap = newHeader.Cap;
    header.Len = newLength;
}

internal static void UnsafeAppend(this ref sliceType t, @unsafe.Pointer obj, @unsafe.Pointer elem) {
    nint oldLen = (@unsafe.Pointer.To<sliceHeader>(obj)).Value.Len;
    t.UnsafeGrow(obj, oldLen + 1);
    var evalᴛ1 = t.UnsafeGetIndex(obj, oldLen);
    typedmemmove(t.elemRType, evalᴛ1, elem);
}

public partial struct pair {
    public @string Name;
    public nint N;
}

partial struct Δrecord {
    public nint ID;
    public slice<@string> Tags;
    public slice<pair> Pairs;
    public rawA Raw;
    public nint End;
}

public partial struct rawA /*[]byte*/;
partial struct rawB /*[]byte*/;

partial struct named /*num:nint*/;

internal static @string String(this named n) { return fmt.Sprintf("named(%d)"u8, (nint)n); }

internal static void slices() {
    ref var ints = ref heap<slice<nint>>(out var Ꮡints);
    var t = typeOfSlice(ints);
    for (nint i = 1; i <= 5; i++) {
        ref var v = ref heap<nint>(i * 10, out var Ꮡv);
        t.UnsafeAppend(@unsafe.Pointer.FromPinnedBox(Ꮡints), @unsafe.Pointer.FromPinnedBox(Ꮡv));
    }
    fmt.Println("ints:", ints, len(ints), cap(ints));

    ref var three = ref heap<slice<nint>>(new slice<nint>(3, 3), out var Ꮡthree);
    three[0] = 7;
    var old = three;
    t.UnsafeGrow(@unsafe.Pointer.FromPinnedBox(Ꮡthree), 4);
    three[0] = 8;
    fmt.Println("grown:", three, "old:", old);

    ref var r = ref heap<Δrecord>(new Δrecord(ID: 1, End: 9), out var Ꮡr);
    var ts = typeOfSlice(r.Tags);
    foreach (var (_, vᴛ1) in range(slice<@string>(["a", "bc", "def"]))) {
        ref var s = ref heap(new @string(), out var Ꮡs);
        s = vᴛ1;

        ts.UnsafeAppend(@unsafe.Pointer.FromPinnedBox(Ꮡr.ᏑTags), @unsafe.Pointer.FromPinnedBox(Ꮡs));
    }
    var tp = typeOfSlice(r.Pairs);
    foreach (var (i, s) in range(slice<@string>(["x", "y", "z"]))) {
        ref var p = ref heap<pair>(new pair(s, i), out var Ꮡp);
        tp.UnsafeAppend(@unsafe.Pointer.FromPinnedBox(Ꮡr.ᏑPairs), @unsafe.Pointer.FromPinnedBox(Ꮡp));
    }
    fmt.Printf("record: %+v\n"u8, r);

    ts.UnsafeSet(@unsafe.Pointer.FromPinnedBox(Ꮡr.ᏑTags), ts.UnsafeMakeSlice(0, 0));
    fmt.Println("empty:", r.Tags == nil, len(r.Tags), cap(r.Tags));
    tp.UnsafeSetNil(@unsafe.Pointer.FromPinnedBox(Ꮡr.ᏑPairs));
    fmt.Println("nil:", r.Pairs == nil, r.ID, r.End);

    ref var arrays = ref heap<slice<array<byte>>>(out var Ꮡarrays, 2L);
    var ta = typeOfSlice(arrays.OrTypedNil(2L));
    ref var next = ref heap<array<byte>>(array<byte>([3, 4]), out var Ꮡnext);
    foreach (var _ᴛ1 in range(3)) {
        ta.UnsafeAppend(@unsafe.Pointer.FromPinnedBox(Ꮡarrays), @unsafe.Pointer.FromPinnedBox(Ꮡnext));
        next[0]++;
    }
    arrays[0][0] = 9;
    fmt.Println("arrays:", arrays.OrTypedNil(2L), next);

    ref var pointers = ref heap<slice<ж<pair>>>(slice<ж<pair>>(default), out var Ꮡpointers);
    var tq = typeOfSlice(pointers);
    ref var target = ref heap<ж<pair>>(Ꮡ(new pair("p", 1)), out var Ꮡtarget);
    tq.UnsafeAppend(@unsafe.Pointer.FromPinnedBox(Ꮡpointers), @unsafe.Pointer.FromBox(Ꮡtarget));
    target.N = 2;
    fmt.Println("pointers:", len(pointers), pointers[0].Value);

    ref var a = ref heap<slice<nint>>(out var Ꮡa);
    a = slice<nint>([1, 2, 3]);
    ref var b = ref heap<slice<nint>>(out var Ꮡb);
    b = slice<nint>([4, 5]);
    nint n = typedslicecopy(t.elemRType, ~Ꮡa.Reinterpret<slice<nint>, sliceHeader>(), ~Ꮡb.Reinterpret<slice<nint>, sliceHeader>());
    fmt.Println("copy:", n, a);
    n = typedslicecopy(t.elemRType, ~Ꮡa.Reinterpret<slice<nint>, sliceHeader>(), new sliceHeader());
    fmt.Println("copy of none:", n, a);

    var words = slice<@string>(["a", "b", "c", "d"]);
    fmt.Println("overlap:", reflect.Copy(reflect.ValueOf(words[1..]), reflect.ValueOf(words)), words);
    var grid = GoReflect.WithElemDims(new array<byte>[]{array<byte>([1, 2]), array<byte>([3, 4])}.slice(), 2);
    var at = reflect.SliceAt(reflect.TypeOf(next.Clone()), @unsafe.Pointer.FromPinnedBox(Ꮡ(grid, 0)), 2);
    fmt.Println("slice at:", at.Type(), at.Interface());

    var tʗ1 = t;
    func([GoFunc("slices.func1")] () => { GoFrame ᒐ = default; try {
        defer([GoFunc("slices.func1.1")] () => {
            fmt.Println("negative:", recover());
        }, ref ᒐ);
        unsafe_NewArray(tʗ1.elemRType, -1);
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } })();
}

internal static void interfaces() {
    ref var n = ref heap<nint>(42, out var Ꮡn);
    var p = packEFace(rtypeOf(reflect.TypeOf(Ꮡn)), @unsafe.Pointer.FromPinnedBox(Ꮡn));
    p._<ж<nint>>().Value = 43;
    fmt.Println("pointer:", n);

    var made = packEFace(rtypeOf(reflect.TypeOf((ж<pair>)nil)), unsafe_New(rtypeOf(reflect.TypeOf(new pair()))));
    made._<ж<pair>>().Name = "new";
    fmt.Printf("new: %+v\n"u8, made);

    ref var s = ref heap<@string>("text", out var Ꮡs);
    fmt.Println("string:", packEFace(rtypeOf(reflect.TypeOf("")), @unsafe.Pointer.FromPinnedBox(Ꮡs)));
    ref var v = ref heap<named>((named)5, out var Ꮡv);
    fmt.Println("named:", packEFace(rtypeOf(reflect.TypeOf(v)), @unsafe.Pointer.FromPinnedBox(Ꮡv)));
    fmt.Println("nil pointer:", packEFace(rtypeOf(reflect.TypeOf(Ꮡn)), nil)._<ж<nint>>() == nil);

    ref var i = ref heap<any>(out var Ꮡi);
    var e = Ꮡi.Reinterpret<any, eface>();
    e.data = @unsafe.Pointer.FromPinnedBox(Ꮡs);
    global::go.golib.HeaderStore.Commit(e);
    e.rtype = rtypeOf(reflect.TypeOf(""));
    global::go.golib.HeaderStore.Commit(e);
    fmt.Println("data first:", i);

    e.rtype = rtypeOf(reflect.TypeOf(v));
    global::go.golib.HeaderStore.Commit(e);
    e.data = @unsafe.Pointer.FromPinnedBox(Ꮡv);
    global::go.golib.HeaderStore.Commit(e);
    fmt.Println("replaced:", i);

    (e.rtype, e.data) = (rtypeOf(reflect.TypeOf("")), @unsafe.Pointer.FromPinnedBox(Ꮡs));
    global::go.golib.HeaderStore.Commit(e);
    fmt.Println("both:", i);
    ref var other = ref heap<@string>("other", out var Ꮡother);
    var headerᴛ1 = Ꮡi.Reinterpret<any, eface>();
    headerᴛ1.data = @unsafe.Pointer.FromPinnedBox(Ꮡother);
    global::go.golib.HeaderStore.Commit(headerᴛ1);
    fmt.Println("data alone:", i);
    setData(e, @unsafe.Pointer.FromPinnedBox(Ꮡs));
    fmt.Println("through a parameter:", i);

    global::go.golib.HeaderStore.Store(e, new eface(rtypeOf(reflect.TypeOf(v)), @unsafe.Pointer.FromPinnedBox(Ꮡv)));
    fmt.Println("whole:", i);
    e.rtype = default;
    global::go.golib.HeaderStore.Commit(e);
    fmt.Println("nil:", i == nil);
}

internal static void setData(ж<eface> eʗp, @unsafe.Pointer data) {
    ref var e = ref heap(eʗp, out var Ꮡe);

    e.data = data;
    global::go.golib.HeaderStore.Commit(e);
}

internal static void raws() {
    ref var r = ref heap<Δrecord>(new Δrecord(Raw: ((rawA)slice<byte>((@string)"raw"u8)), End: 5), out var Ꮡr);
    @unsafe.Pointer @base = @unsafe.Pointer.FromPinnedBox(Ꮡr);
    @unsafe.Pointer field = @unsafe.Add(@base, /* unsafe.Offsetof(r.Raw) */ (uintptr)56);
    var b = ~@unsafe.Pointer.To<rawB>(field);
    fmt.Println("raw:", (@string)(slice<byte>)b, len(b), cap(b) >= 3);
    (@unsafe.Pointer.To<rawB>(field)).ValueSlot = (rawB)slice<byte>((@string)"written"u8);
    fmt.Println("raw store:", (@string)(slice<byte>)r.Raw, r.End);
}

internal static partial (any, any) both(this ref sliceType t, @unsafe.Pointer s, nint i, any sample, Action<any> store) {
    @unsafe.Pointer at = t.UnsafeGetIndex(s, i);
    var elem = reflect.TypeOf(sample).Elem();
    var p = packEFace(rtypeOf(reflect.PointerTo(elem)), at);
    store(p);
    return (p, packEFace(rtypeOf(elem), at));
}

partial struct stamp {
    public uint64 Wall;
    public ж<nint> Loc;
}

partial struct tags /*[]@string*/;

internal static void elements() {
    ref var texts = ref heap<slice<@string>>(slice<@string>(["a", "b", "c"]), out var Ꮡtexts);
    var t = typeOfSlice(texts);
    var (p, v) = t.both(@unsafe.Pointer.FromPinnedBox(Ꮡtexts), 1, texts, [GoFunc("elements.func1")] (any pΔ1) => {
        pΔ1._<ж<@string>>().Value = "B";
    });
    fmt.Println("string element:", texts, v, p._<ж<@string>>() == Ꮡ(texts, 1));

    ref var ints = ref heap<slice<nint>>(slice<nint>([1, 2, 3]), out var Ꮡints);
    var ti = typeOfSlice(ints);
    (_, v) = ti.both(@unsafe.Pointer.FromPinnedBox(Ꮡints), 2, ints, [GoFunc("elements.func2")] (any pΔ2) => {
        pΔ2._<ж<nint>>().Value = 30;
    });
    fmt.Println("int element:", ints, v);

    ref var names = ref heap<slice<named>>(slice<named>([1, 2, 3]), out var Ꮡnames);
    (_, v) = typeOfSlice(names).both(@unsafe.Pointer.FromPinnedBox(Ꮡnames), 1, names, [GoFunc("elements.func3")] (any pΔ3) => {
        pΔ3._<ж<named>>().Value = 20;
    });
    fmt.Println("named element:", names, v);

    ref var bytes = ref heap<slice<byte>>(slice<byte>([1, 2, 3]), out var Ꮡbytes);
    (_, v) = typeOfSlice(bytes).both(@unsafe.Pointer.FromPinnedBox(Ꮡbytes), 1, bytes, [GoFunc("elements.func4")] (any pΔ4) => {
        pΔ4._<ж<byte>>().Value = 20;
    });
    fmt.Println("byte element:", bytes, v);

    ref var one = ref heap<nint>(1, out var Ꮡone);
    ref var stamps = ref heap<slice<stamp>>(slice<stamp>([new(1, Ꮡone), new(2, nil), new(3, Ꮡone)]), out var Ꮡstamps);
    (_, v) = typeOfSlice(stamps).both(@unsafe.Pointer.FromPinnedBox(Ꮡstamps), 2, stamps, [GoFunc("elements.func5")] (any pΔ5) => {
        pΔ5._<ж<stamp>>().Wall = 33;
    });
    fmt.Println("struct element:", stamps[0].Wall, stamps[2].Wall, v._<stamp>().Wall, v._<stamp>().Loc.Value);

    ref var arrays = ref heap<slice<array<nint>>>(GoReflect.WithElemDims(new array<nint>[]{array<nint>([1, 2]), array<nint>([3, 4]), array<nint>([5, 6])}.slice(), 2), out var Ꮡarrays);
    var ta = typeOfSlice(arrays.OrTypedNil(2L));
    (_, v) = ta.both(@unsafe.Pointer.FromPinnedBox(Ꮡarrays), 1, arrays.OrTypedNil(2L), [GoFunc("elements.func6")] (any pΔ6) => {
        pΔ6._<ж<array<nint>>>(2).Value[0] = 30;
    });
    @unsafe.Pointer last = ta.UnsafeGetIndex(@unsafe.Pointer.FromPinnedBox(Ꮡarrays), 2);
    @unsafe.Pointer back = @unsafe.Add(last, -2 * (nint)ta.elemSize);
    @unsafe.Pointer within = @unsafe.Add(@unsafe.Pointer.FromPinnedBox(Ꮡ(arrays, 0)), ta.elemSize + /* unsafe.Sizeof(int(0)) */ (uintptr)8);
    fmt.Println("array element:", arrays.OrTypedNil(2L), v, @unsafe.Pointer.LoadArray<nint>(last, 2), @unsafe.Pointer.LoadArray<nint>(back, 2), ~@unsafe.Pointer.To<nint>(within));
    (@unsafe.Pointer.To<nint>(within)).Value = 40;
    fmt.Println("inside an array element:", arrays.OrTypedNil(2L));

    ref var fresh = ref heap<slice<array<nint>>>(GoReflect.WithElemDims(new array<nint>[]{array<nint>([1, 2]), array<nint>([3, 4])}.slice(), 2), out var Ꮡfresh);
    @unsafe.Pointer second = ta.UnsafeGetIndex(@unsafe.Pointer.FromPinnedBox(Ꮡfresh), 1);
    fmt.Println("array element parts:", ~@unsafe.Pointer.To<nint>(second), ~@unsafe.Pointer.To<nint>(@unsafe.Add(second, /* unsafe.Sizeof(int(0)) */ (uintptr)8)));

    ref var words = ref heap<slice<array<@string>>>(GoReflect.WithElemDims(new array<@string>[]{array<@string>(["a", "b"]), array<@string>(["c", "d"])}.slice(), 2), out var Ꮡwords);
    (_, v) = typeOfSlice(words.OrTypedNil(2L)).both(@unsafe.Pointer.FromPinnedBox(Ꮡwords), 1, words.OrTypedNil(2L), [GoFunc("elements.func7")] (any pΔ7) => {
        pΔ7._<ж<array<@string>>>(2).Value[1] = "D";
    });
    fmt.Println("string array element:", words.OrTypedNil(2L), v);

    ref var grid = ref heap<array<array<nint>>>(new array<nint>[]{array<nint>([1, 2]), array<nint>([3, 4])}.array(), out var Ꮡgrid);
    @unsafe.Pointer row = @unsafe.Add(@unsafe.Pointer.FromPinnedBox(Ꮡgrid), /* unsafe.Sizeof(grid[0]) */ (uintptr)16);
    @unsafe.Pointer.ElementRef<nint>(row, 1, 2) = 44;
    fmt.Println("array of arrays:", grid);

    ref var pairs = ref heap<slice<ж<pair>>>(slice<ж<pair>>([Ꮡ(new pair("x", 1)), default, Ꮡ(new pair("z", 3))]), out var Ꮡpairs);
    var tp = typeOfSlice(pairs);
    var tpʗ1 = tp;
    [GoFunc("elements.func8")] ж<@unsafe.Pointer> at(nint i) => @unsafe.Pointer.To<@unsafe.Pointer>(tpʗ1.UnsafeGetIndex(@unsafe.Pointer.FromPinnedBox(Ꮡpairs), i));
    fmt.Println("pointer words:", @unsafe.Pointer.LoadWord(at(0)) == nil, @unsafe.Pointer.LoadWord(at(1)) == nil, (@unsafe.Pointer.To<pair>(@unsafe.Pointer.LoadWord(at(2)))).Name);
    @unsafe.Pointer.StoreWord(at(1), @unsafe.Pointer.FromPinnedBox(Ꮡ(new pair("y", 2))));
    fmt.Println("pointer stored:", pairs[1].Value, pairs[0].Name);
    ref var maps = ref heap<slice<map<@string, nint>>>(slice<map<@string, nint>>([new map<@string, nint>{["a"] = 1}, default, new map<@string, nint>{["c"] = 3}]), out var Ꮡmaps);
    var tm = typeOfSlice(maps);
    var tmʗ1 = tm;
    [GoFunc("elements.func9")] @unsafe.Pointer word(nint i) => @unsafe.Pointer.LoadWord(@unsafe.Pointer.To<@unsafe.Pointer>(tmʗ1.UnsafeGetIndex(@unsafe.Pointer.FromPinnedBox(Ꮡmaps), i)));
    fmt.Println("map words:", word(0) == nil, word(1) == nil, word(2) == nil);

    reflect.NewAt(reflect.TypeOf(""), t.UnsafeGetIndex(@unsafe.Pointer.FromPinnedBox(Ꮡtexts), 2)).Elem().SetString("C");
    System.GC.KeepAlive(Ꮡtexts);
    reflect.NewAt(reflect.TypeOf((nint)0), ti.UnsafeGetIndex(@unsafe.Pointer.FromPinnedBox(Ꮡints), 1)).Elem().SetInt(22);
    System.GC.KeepAlive(Ꮡints);
    fmt.Println("new at:", texts, ints);
}

internal static void made() {
    ref var list = ref heap<tags>(new tags(new @string[]{"a"}.slice()), out var Ꮡlist);
    var t = typeOfSlice(slice<@string>(default));
    ref var s = ref heap<@string>("b", out var Ꮡs);
    t.UnsafeAppend(@unsafe.Pointer.FromPinnedBox(Ꮡlist), @unsafe.Pointer.FromPinnedBox(Ꮡs));
    var h = Ꮡlist.Reinterpret<tags, sliceHeader>();
    fmt.Println("defined slice:", list, h.Len, h.Cap);
    h.Len = 1;
    fmt.Println("defined slice shortened:", list, len(list));
    t.UnsafeSetNil(@unsafe.Pointer.FromPinnedBox(Ꮡlist));
    fmt.Println("defined slice nil:", list == nil);
    fmt.Println("defined slice in an interface:", (@unsafe.Pointer.To<sliceHeader>(unpackEFace(new tags(new @string[]{"x", "y"}.slice())).data)).Value.Len);

    var packed = packEFace(rtypeOf(reflect.TypeOf((ж<slice<@string>>)nil)), t.UnsafeMakeSlice(1, 3))._<ж<slice<@string>>>();
    (packed.ValueSlot)[0] = "made";
    packed.ValueSlot = append(packed.ValueSlot, (@string)"more");
    fmt.Println("make slice:", packed.ValueSlot, len(packed.ValueSlot), cap(packed.ValueSlot));
    fmt.Println("make defined:", len(packEFace(rtypeOf(reflect.TypeOf((ж<tags>)nil)), t.UnsafeMakeSlice(2, 2))._<ж<tags>>().ValueSlot));

    ref var texts = ref heap<slice<@string>>(slice<@string>(["v"]), out var Ꮡtexts);
    var same = packEFace(rtypeOf(reflect.TypeOf(Ꮡtexts)), @unsafe.Pointer.FromPinnedBox(Ꮡtexts.Reinterpret<slice<@string>, sliceHeader>()));
    same._<ж<slice<@string>>>().ValueSlot = ["w"];
    fmt.Println("header of a variable:", texts);
}

partial struct oneWord {
    public ж<pair> P;
}

internal partial struct one_type /*dyn*/ {
    public oneWord O;
}

internal partial struct one_obj /*dyn*/ {
    public map<@string, nint> M;
}

internal static void one() {
    var target = Ꮡ(new pair("held", 4));
    foreach (var (_, v) in range(slice<any>([new oneWord(target), array<ж<pair>>([target]), new one_type(new oneWord(target)), new oneWord()]))) {
        ref var dataΔ1 = ref heap<@unsafe.Pointer>(unpackEFace(v).data, out var ᏑdataΔ1);
        @unsafe.Pointer word = load(@unsafe.Pointer.FromBox(ᏑdataΔ1));
        if (word == nil) {
            fmt.Println("one word: nil");
            continue;
        }
        var evalᴛ1 = unpackEFace(v);
        var evalᴛ2 = packEFace(evalᴛ1.rtype, word);
        fmt.Println("one word:", ~@unsafe.Pointer.To<@string>(word), ~@unsafe.Pointer.To<nint>(@unsafe.Add(word, /* unsafe.Offsetof(target.N) */ (uintptr)16)), AreEqual(evalᴛ2, v));
    }
    ref var held = ref heap<map<@string, nint>>(new map<@string, nint>{["m"] = 1}, out var Ꮡheld);
    ref var data = ref heap<@unsafe.Pointer>(unpackEFace(new one_obj(held)).data, out var Ꮡdata);
    fmt.Println("one map:", load(@unsafe.Pointer.FromBox(Ꮡdata)) == load(@unsafe.Pointer.FromPinnedBox(Ꮡheld)));

    ref var n = ref heap<nint>(7, out var Ꮡn);
    fmt.Println("from parameters:", whole(rtypeOf(reflect.TypeOf(Ꮡn)), @unsafe.Pointer.FromPinnedBox(Ꮡn))._<ж<nint>>().Value);
}

internal static @unsafe.Pointer load(@unsafe.Pointer p) { return @unsafe.Pointer.LoadWord(@unsafe.Pointer.To<@unsafe.Pointer>(p)); }

internal static any whole(@unsafe.Pointer rtype, @unsafe.Pointer data) {
    ref var i = ref heap<any>(out var Ꮡi);
    global::go.golib.HeaderStore.Store(Ꮡi.Reinterpret<any, eface>(), new eface(rtype, data));
    return i;
}

partial struct efacePointer /*ж<eface>*/;

partial struct viewer {
    /*embed*/ internal ж<eface> eface;
}

internal static void storeThrough(ref ж<eface> pp, @unsafe.Pointer data) {
    var headerᴛ1 = pp;
    headerᴛ1.data = data;
    global::go.golib.HeaderStore.Commit(headerᴛ1);
}

internal partial struct inlineViews_type /*dyn*/ {
    internal @unsafe.Pointer typ, data;
}

internal static void inlineViews() {
    ref var x = ref heap<nint>(out var Ꮡx);
    x = 41;
    ref var y = ref heap<nint>(out var Ꮡy);
    y = 42;
    @unsafe.Pointer want = @unsafe.Pointer.FromPinnedBox(Ꮡy);
    [GoFunc("inlineViews.func1")] nint read(any v) => v._<ж<nint>>().Value;

    ref var inline = ref heap<any>(out var Ꮡinline);

    inline = Ꮡx;
    var headerᴛ1 = Ꮡinline.Reinterpret<any, eface>();
    headerᴛ1.data = want;
    global::go.golib.HeaderStore.Commit(headerᴛ1);

    ref var value = ref heap<any>(out var Ꮡvalue);
    value = (nint)41;
    var headerᴛ2 = Ꮡvalue.Reinterpret<any, eface>();
    headerᴛ2.data = want;
    global::go.golib.HeaderStore.Commit(headerᴛ2);

    ref var defined = ref heap<any>(out var Ꮡdefined);

    defined = Ꮡx;
    var p = (efacePointer)@unsafe.Pointer.To<eface>(@unsafe.Pointer.FromPinnedBox(Ꮡdefined));
    p.data = want;
    global::go.golib.HeaderStore.Commit(((ж<eface>)p));

    ref var through = ref heap<any>(out var Ꮡthrough);

    through = Ꮡx;
    ref var e = ref heap<ж<eface>>(Ꮡthrough.Reinterpret<any, eface>(), out var Ꮡe);
    storeThrough(ref e, want);

    ref var embedded = ref heap<any>(out var Ꮡembedded);

    embedded = Ꮡx;
    var w = new viewer(Ꮡembedded.Reinterpret<any, eface>());
    var headerᴛ3 = w.eface;
    headerᴛ3.Value.data = want;
    global::go.golib.HeaderStore.Commit(headerᴛ3);

    ref var whole = ref heap<any>(out var Ꮡwhole);

    whole = Ꮡx;
    ref var from = ref heap<any>(out var Ꮡfrom);

    from = Ꮡy;
    w = new viewer(Ꮡwhole.Reinterpret<any, eface>());
    global::go.golib.HeaderStore.Copy(w.eface, Ꮡfrom.Reinterpret<any, eface>());

    var evalᴛ1 = read(inline);
    var evalᴛ2 = read(defined);
    var evalᴛ3 = read(through);
    var evalᴛ4 = read(embedded);
    var evalᴛ5 = read(whole);
    fmt.Println("views:", evalᴛ1, value, evalᴛ2, evalᴛ3, evalᴛ4, evalᴛ5);

    ref var typeFirst = ref heap<any>(out var ᏑtypeFirst);
    typeFirst = (@string)"s";
    ref var dataFirst = ref heap<any>(out var ᏑdataFirst);

    dataFirst = default;
    var headerᴛ4 = ᏑtypeFirst.Reinterpret<any, eface>();
    headerᴛ4.rtype = rtypeOf(reflect.TypeOf(Ꮡy));
    global::go.golib.HeaderStore.Commit(headerᴛ4);
    var headerᴛ5 = ᏑtypeFirst.Reinterpret<any, eface>();
    headerᴛ5.data = want;
    global::go.golib.HeaderStore.Commit(headerᴛ5);
    var headerᴛ6 = ᏑdataFirst.Reinterpret<any, eface>();
    headerᴛ6.data = want;
    global::go.golib.HeaderStore.Commit(headerᴛ6);
    var headerᴛ7 = ᏑdataFirst.Reinterpret<any, eface>();
    headerᴛ7.rtype = rtypeOf(reflect.TypeOf(Ꮡy));
    global::go.golib.HeaderStore.Commit(headerᴛ7);
    fmt.Println("one word a view:", read(typeFirst), read(dataFirst));

    ref var text = ref heap<@string>("t", out var Ꮡtext);
    ref var pair = ref heap<any>(out var Ꮡpair);
    pair = (nint)41;
    ref var swapped = ref heap<any>(out var Ꮡswapped);

    swapped = Ꮡtext;
    ref var fresh = ref heap<any>(out var Ꮡfresh);

    fresh = default;
    @unsafe.Pointer r = rtypeOf(reflect.TypeOf(Ꮡy));
    var headerᴛ8 = Ꮡpair.Reinterpret<any, eface>();
    var headerᴛ9 = Ꮡpair.Reinterpret<any, eface>();
    (headerᴛ8.rtype, headerᴛ9.data) = (r, want);
    global::go.golib.HeaderStore.Commit(headerᴛ8);
    global::go.golib.HeaderStore.Commit(headerᴛ9);
    var headerᴛ10 = Ꮡswapped.Reinterpret<any, eface>();
    var headerᴛ11 = Ꮡswapped.Reinterpret<any, eface>();
    (headerᴛ10.data, headerᴛ11.rtype) = (want, r);
    global::go.golib.HeaderStore.Commit(headerᴛ10);
    global::go.golib.HeaderStore.Commit(headerᴛ11);
    var headerᴛ12 = Ꮡfresh.Reinterpret<any, eface>();
    var headerᴛ13 = Ꮡfresh.Reinterpret<any, eface>();
    (headerᴛ12.rtype, headerᴛ13.data) = (r, want);
    global::go.golib.HeaderStore.Commit(headerᴛ12);
    global::go.golib.HeaderStore.Commit(headerᴛ13);
    fmt.Println("one statement:", read(pair), read(swapped), read(fresh));

    nint found = 0;
    [GoFunc("inlineViews.func2")] nint next() {
        found++;
        return found - 1;
    }
    ref var first = ref heap<any>(out var Ꮡfirst);

    first = Ꮡx;
    ref var second = ref heap<any>(out var Ꮡsecond);

    second = Ꮡx;
    var headers = slice<ж<eface>>([Ꮡfirst.Reinterpret<any, eface>(), Ꮡsecond.Reinterpret<any, eface>()]);
    var evalᴛ6 = next();
    var evalᴛ7 = next();
    var headerᴛ14 = headers[evalᴛ6];
    var headerᴛ15 = headers[evalᴛ7];
    (headerᴛ14.data, headerᴛ15.data) = (want, want);
    global::go.golib.HeaderStore.Commit(headerᴛ14);
    global::go.golib.HeaderStore.Commit(headerᴛ15);
    var places = new slice<nint>(6);
    var evalᴛ8 = next();
    var evalᴛ9 = next();
    var evalᴛ10 = next();
    var evalᴛ11 = next();
    var evalᴛ12 = next();
    var headerᴛ16 = headers[evalᴛ9 - 3];
    (places[evalᴛ8], headerᴛ16.data, places[evalᴛ10]) = (evalᴛ11, @unsafe.Pointer.FromPinnedBox(Ꮡx), evalᴛ12);
    global::go.golib.HeaderStore.Commit(headerᴛ16);
    fmt.Println("found once:", read(first), read(second), found, places);

    ref var itself = ref heap<any>(out var Ꮡitself);
    itself = (nint)7;
    ref var beside = ref heap<any>(out var Ꮡbeside);

    beside = Ꮡx;
    any other = default;
    e = Ꮡitself.Reinterpret<any, eface>();
    (e.rtype, itself) = (default, text);
    e = Ꮡbeside.Reinterpret<any, eface>();
    (e.data, other) = (want, text);
    global::go.golib.HeaderStore.Commit(e);
    var evalᴛ13 = read(beside);
    fmt.Println("beside an interface:", itself, evalᴛ13, other);

    ref var word = ref heap<any>(out var Ꮡword);

    word = Ꮡx;
    ref var both = ref heap<any>(out var Ꮡboth);
    both = (nint)41;
    ref var all = ref heap<any>(out var Ꮡall);
    all = (nint)41;
    var headerᴛ17 = Ꮡword.Reinterpret<any, inlineViews_type>();
    headerᴛ17.Value.data = want;
    global::go.golib.HeaderStore.Commit(headerᴛ17);
    var view = Ꮡboth.Reinterpret<any, inlineViews_type>();
    view.typ = r;
    global::go.golib.HeaderStore.Commit(view);
    view.data = want;
    global::go.golib.HeaderStore.Commit(view);
    global::go.golib.HeaderStore.Store(Ꮡall.Reinterpret<any, inlineViews_type>(), new inlineViews_type(r, want));
    fmt.Println("no name:", read(word), read(both), read(all));
}

partial struct iface {
    internal ж<itab> itab;
    internal @unsafe.Pointer data;
}

partial struct itab {
    internal @unsafe.Pointer ignore;
    internal @unsafe.Pointer rtype;
}

internal static any ifaceToEFace(@unsafe.Pointer ptr) {
    var iface = @unsafe.Pointer.To<iface>(ptr);
    if (iface.itab == nil) {
        return default;
    }
    return packEFace(iface.itab.rtype, iface.data);
}

partial struct holder {
    internal nint n;
    internal error err;
    internal fmt.Stringer str;
    internal any any;
}

internal static void faces() {
    ref var none = ref heap<error>(out var Ꮡnone);
    ref var err = ref heap<error>(out var Ꮡerr);
    err = fmt.Errorf("e1"u8);
    fmt.Println("iface:", ifaceToEFace(@unsafe.Pointer.FromPinnedBox(Ꮡnone)) == nil, ifaceToEFace(@unsafe.Pointer.FromPinnedBox(Ꮡerr)));

    ref var h = ref heap<holder>(new holder(1, err, (named)5, (@string)"a"), out var Ꮡh);
    @unsafe.Pointer p = @unsafe.Pointer.FromPinnedBox(Ꮡh);
    var str = @unsafe.Pointer.To<iface>(@unsafe.Add(p, /* unsafe.Offsetof(h.str) */ (uintptr)24));
    var evalᴛ1 = ifaceToEFace(@unsafe.Add(p, /* unsafe.Offsetof(h.err) */ (uintptr)8));
    var evalᴛ2 = ifaceToEFace(@unsafe.Pointer.FromPinnedBox(str));
    var evalᴛ3 = reflect.TypeOf((named)0);
    var evalᴛ4 = rtypeOf(evalᴛ3);
    fmt.Println("fields:", evalᴛ1, evalᴛ2, str.itab.rtype == evalᴛ4);

    var headerᴛ1 = @unsafe.Pointer.To<eface>(@unsafe.Add(p, /* unsafe.Offsetof(h.any) */ (uintptr)40));
    headerᴛ1.data = unpackEFace("b").data;
    global::go.golib.HeaderStore.Commit(headerᴛ1);
    fmt.Println("stored:", h.any);

    ref var other = ref heap<fmt.Stringer>(out var Ꮡother);
    other = ((named)6);
    fmt.Println("itab:", (Ꮡother.Reinterpret<fmt.Stringer, iface>()).itab == str.itab, Ꮡh.Ꮡstr.Reinterpret<fmt.Stringer, iface>() == str);

    ref var t = ref heap<reflect.Type>(reflect.TypeOf((nint)0), out var Ꮡt);
    var headerᴛ2 = Ꮡt.Reinterpret<reflect.Type, iface>();
    headerᴛ2.data = rtypeOf(reflect.TypeOf(h));
    global::go.golib.HeaderStore.Commit(headerᴛ2);
    fmt.Println("type:", t);
}

internal static void main() {
    inlineViews();
    faces();
    slices();
    interfaces();
    raws();
    elements();
    made();
    one();
}

} // end main_package
