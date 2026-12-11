namespace go;

using fmt = fmt_package;
using reflect = reflect_package;
using @unsafe = unsafe_package;

partial class main_package {

partial struct vS {
    public nint A;
    public @string B;
}

partial struct rSA {
    public nint N;
}

internal static void main() {
    ref var ints = ref heap<array<nint>>(array<nint>([1, 2, 3, 4]), out var Ꮡints);
    var s = reflect.SliceAt(reflect.TypeOf((nint)0), @unsafe.Pointer.FromPinnedBox(Ꮡints.at<nint>(0)), 4);
    s.Index(1).SetInt(20);
    fmt.Println("1 int:", s.Len(), s.Cap(), s.Interface(), ints[1]);

    ref var strs = ref heap<array<@string>>(array<@string>(["a", "b", "c"]), out var Ꮡstrs);
    s = reflect.SliceAt(reflect.TypeOf(""), @unsafe.Pointer.FromPinnedBox(Ꮡstrs.at<@string>(1)), 2);
    s.Index(0).SetString("B");
    fmt.Println("2 string:", s.Len(), s.Interface(), strs[1]);

    ref var vals = ref heap<array<vS>>(array<vS>([new(1, "x"), new(2, "y"), new(3, "z")]), out var Ꮡvals);
    s = reflect.SliceAt(reflect.TypeOf(new vS()), @unsafe.Pointer.FromPinnedBox(Ꮡvals.at<vS>(0)), 3);
    s.Index(2).Field(0).SetInt(30);
    fmt.Println("3 struct:", s.Len(), s.Index(1).Interface(), vals[2].A);

    var (r0, r1) = (Ꮡ(new rSA(7)), Ꮡ(new rSA(8)));
    ref var ptrs = ref heap<array<ж<rSA>>>(array<ж<rSA>>([r0, r1, default, r0]), out var Ꮡptrs);
    s = reflect.SliceAt(reflect.TypeOf(r0.OrTypedNil()), @unsafe.Pointer.FromBox(Ꮡptrs.at<ж<rSA>>(0)), 4);
    fmt.Println("4 pointer:", s.Len(), s.Index(1).Elem().Field(0).Int(), s.Index(2).IsNil(), AreEqual(s.Index(3).Interface(), r0.OrTypedNil()));

    fmt.Println("5 nil, 0:", reflect.SliceAt(reflect.TypeOf((nint)0), nil, 0).IsNil());

    func([GoFunc("main.func1")] () => { GoFrame ᒐ = default; try {
        defer([GoFunc("main.func1.1")] () => {
            fmt.Println("6 nil, 1 panics:", recover() != nil);
        }, ref ᒐ);
        reflect.SliceAt(reflect.TypeOf((nint)0), nil, 1);
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } })();

    s = reflect.SliceAt(reflect.TypeOf(r0.OrTypedNil()), @unsafe.Pointer.FromBox(Ꮡptrs.at<ж<rSA>>(0)), 4);
    s.Index(2).Set(reflect.ValueOf(r1.OrTypedNil()));
    fmt.Println("7 pointer write:", ptrs[2] == r1);
}

} // end main_package
