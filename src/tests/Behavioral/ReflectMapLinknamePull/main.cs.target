namespace go;

using fmt = fmt_package;
using reflect = reflect_package;
using sort = sort_package;
using strings = strings_package;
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

internal static @unsafe.Pointer rtypeOf(reflect.Type t) {
    return unpackEFace(t).data;
}

partial struct hiter {
    internal @unsafe.Pointer key;
    internal @unsafe.Pointer value;
    internal @unsafe.Pointer t;
    internal @unsafe.Pointer h;
    internal @unsafe.Pointer buckets;
    internal @unsafe.Pointer bptr;
    internal ж<slice<@unsafe.Pointer>> overflow;
    internal ж<slice<@unsafe.Pointer>> oldoverflow;
    internal uintptr startBucket;
    internal uint8 offset;
    internal bool wrapped;
    public uint8 B;
    internal uint8 i;
    internal uintptr bucket;
    internal uintptr checkBucket;
}

/*linkname*/ internal static partial void typedmemmove(@unsafe.Pointer rtype, @unsafe.Pointer dst, @unsafe.Pointer src) {
    reflect.GoLinknameTypedmemmove(rtype, dst, src);
}

/*linkname*/ internal static partial @unsafe.Pointer unsafe_New(@unsafe.Pointer rtype) {
    return reflect.GoLinknameUnsafeNew(rtype);
}

/*linkname*/ internal static partial @unsafe.Pointer /*m*/ makemap(@unsafe.Pointer rtype, nint cap) {
    return reflect.GoLinknameMakemap(rtype, cap);
}

/*linkname*/ internal static partial void mapassign(@unsafe.Pointer rtype, @unsafe.Pointer m, @unsafe.Pointer key, @unsafe.Pointer val) {
    reflect.GoLinknameMapassign(rtype, m, key, val);
}

/*linkname*/ internal static partial @unsafe.Pointer /*val*/ mapaccess(@unsafe.Pointer rtype, @unsafe.Pointer m, @unsafe.Pointer key) {
    return reflect.GoLinknameMapaccess(rtype, m, key);
}

/*linkname*/ internal static partial void mapiterinit(@unsafe.Pointer rtype, @unsafe.Pointer m, ж<hiter> it) {
    reflect.GoLinknameMapiterinit(rtype, m, it, ref it.Value.key, ref it.Value.value);
}

/*linkname*/ internal static partial void mapiternext(ж<hiter> it) {
    reflect.GoLinknameMapiternext(it, ref it.Value.key, ref it.Value.value);
}

partial struct Labels /*map[@string, nint]*/;

partial struct holder {
    public int64 N;
    public Labels L;
}

internal static @unsafe.Pointer tMap = rtypeOf(reflect.TypeOf((map<@string, nint>)default));
internal static @unsafe.Pointer tKey = rtypeOf(reflect.TypeOf(""));
internal static @unsafe.Pointer tInt = rtypeOf(reflect.TypeOf((nint)0));

internal static void assign(@unsafe.Pointer ptr, @string k, nint v) { assignOf(tMap, ptr, k, v); }

internal static void assignOf(@unsafe.Pointer rtype, @unsafe.Pointer ptr, @string k, nint v) {
    @unsafe.Pointer key = unsafe_New(tKey);
    (@unsafe.Pointer.To<@string>(key)).Value = k;
    @unsafe.Pointer elem = unsafe_New(tInt);
    (@unsafe.Pointer.To<nint>(elem)).Value = v;
    mapassign(rtype, @unsafe.Pointer.LoadWord(@unsafe.Pointer.To<@unsafe.Pointer>(ptr)), key, elem);
}

internal static @string entries(@unsafe.Pointer m) { return entriesOf(tMap, m); }

internal static @string entriesOf(@unsafe.Pointer rtype, @unsafe.Pointer m) {
    var it = @new<hiter>();
    mapiterinit(rtype, m, it);
    slice<@string> got = default;
    while (it.key != nil) {
        got = append(got, fmt.Sprintf("%s=%d"u8, ~@unsafe.Pointer.To<@string>(it.key), ~@unsafe.Pointer.To<nint>(it.value)));
        mapiternext(it);
    }
    sort.Strings(got);
    return strings.Join(got, " ");
}

internal static partial void main() {
    ref var decoded = ref heap<map<@string, nint>>(out var Ꮡdecoded);
    @unsafe.Pointer ptr = @unsafe.Pointer.FromPinnedBox(Ꮡdecoded);
    ref var made = ref heap<@unsafe.Pointer>(makemap(tMap, 0), out var Ꮡmade);
    typedmemmove(tMap, ptr, @unsafe.Pointer.FromBox(Ꮡmade));
    fmt.Println("1 made and stored:", decoded != nil, len(decoded));

    assign(ptr, "b", 2);
    assign(ptr, "a", 1);
    assign(ptr, "b", 3);
    fmt.Println("2 assigned through the variable's word:", len(decoded), decoded["a"], decoded["b"]);

    var m = new map<@string, nint>{["x"] = 10, ["y"] = 20, ["z"] = 30};
    fmt.Println("3 iterate an interface's data word:", entries(unpackEFace(m).data));
    fmt.Println("4 iterate the variable's word:", entries(@unsafe.Pointer.LoadWord(@unsafe.Pointer.To<@unsafe.Pointer>(ptr))));

    @unsafe.Pointer key = unsafe_New(tKey);
    (@unsafe.Pointer.To<@string>(key)).Value = "y";
    var evalᴛ1 = unpackEFace(m);
    @unsafe.Pointer val = mapaccess(tMap, evalᴛ1.data, key);
    fmt.Println("5 mapaccess present:", val != nil, ~@unsafe.Pointer.To<nint>(val));
    (@unsafe.Pointer.To<@string>(key)).Value = "w";
    var evalᴛ2 = unpackEFace(m);
    fmt.Println("6 mapaccess absent:", mapaccess(tMap, evalᴛ2.data, key) == nil);

    ref var nilMap = ref heap<map<@string, nint>>(out var ᏑnilMap);
    @unsafe.Pointer nilPtr = @unsafe.Pointer.FromPinnedBox(ᏑnilMap);
    fmt.Println("7 nil map word:", @unsafe.Pointer.LoadWord(@unsafe.Pointer.To<@unsafe.Pointer>(nilPtr)) == nil, "entries:", entries(@unsafe.Pointer.LoadWord(@unsafe.Pointer.To<@unsafe.Pointer>(nilPtr))) == ""u8);
    fmt.Println("8 mapaccess on a nil map:", mapaccess(tMap, @unsafe.Pointer.LoadWord(@unsafe.Pointer.To<@unsafe.Pointer>(nilPtr)), key) == nil);

    func([GoFunc("main.func1")] () => { GoFrame ᒐ = default; try {
        defer([GoFunc("main.func1.1")] () => {
            var r = recover();
            fmt.Println("9 assign into a nil map panics:", strings.Contains(fmt.Sprint(r), "assignment to entry in nil map"));
        }, ref ᒐ);
        assign(nilPtr, "a", 1);
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } })();

    @unsafe.Pointer n = unsafe_New(tInt);
    fmt.Println("10 unsafe_New is a zero value:", ~@unsafe.Pointer.To<nint>(n));

    var ht = reflect.TypeOf(new holder());
    var hv = reflect.New(ht);
    var hp = hv.Interface()._<ж<holder>>();
    hp.L = new Labels(new map<@string, nint>{["p"] = 7, ["q"] = 8});
    var (lf, _) = ht.FieldByName("L");
    @unsafe.Pointer lptr = @unsafe.Add(hv.UnsafePointer(), lf.Offset);
    @unsafe.Pointer tLabels = rtypeOf(lf.Type);
    fmt.Println("11 iterate a named map field's word:", entriesOf(tLabels, @unsafe.Pointer.LoadWord(@unsafe.Pointer.To<@unsafe.Pointer>(lptr))));
    assignOf(tLabels, lptr, "r", 9);
    fmt.Println("12 assign through a named map field's word:", len(hp.L), hp.L["r"]);

    hp.L = default;
    ref var madeL = ref heap<@unsafe.Pointer>(makemap(tLabels, 0), out var ᏑmadeL);
    typedmemmove(tLabels, lptr, @unsafe.Pointer.FromBox(ᏑmadeL));
    assignOf(tLabels, lptr, "s", 4);
    fmt.Println("13 made and stored into a nil named map field:", hp.L != nil, len(hp.L), hp.L["s"]);
}

} // end main_package
