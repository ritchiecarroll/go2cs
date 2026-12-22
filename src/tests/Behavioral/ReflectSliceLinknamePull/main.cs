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
    ta.UnsafeAppend(@unsafe.Pointer.FromPinnedBox(Ꮡarrays), @unsafe.Pointer.FromPinnedBox(Ꮡnext));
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

internal static void main() {
    slices();
    interfaces();
    raws();
}

} // end main_package
