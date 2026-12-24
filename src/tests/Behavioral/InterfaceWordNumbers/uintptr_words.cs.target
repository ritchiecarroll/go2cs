namespace go;

using errors = errors_package;
using fmt = fmt_package;
using @unsafe = unsafe_package;

partial class main_package {

internal static bool isNilValue(any iʗp) {
    ref var i = ref heap(iʗp, out var Ꮡi);

    return @unsafe.Pointer.ElementValue(@unsafe.Pointer.FromPinnedBox(Ꮡi), 1, 2) == 0;
}

internal static bool isNilError(error errʗp) {
    ref var err = ref heap(errʗp, out var Ꮡerr);

    return @unsafe.Pointer.ElementValue(@unsafe.Pointer.FromPinnedBox(Ꮡerr), 1, 2) == 0;
}

internal static /*[2]*/ array<uintptr> numbers(any iʗp) {
    ref var i = ref heap(iʗp, out var Ꮡi);

    return @unsafe.Pointer.LoadArray<uintptr>(@unsafe.Pointer.FromPinnedBox(Ꮡi), 2);
}

partial struct fielded {
    internal nint n;
    internal any v;
}

internal static void uintptrWords(ж<Δrecord> p, map<@string, nint> mʗp, channel<nint> c, Func<nint> f) {
    ref var m = ref heap(mʗp, out var Ꮡm);

    ref var x = ref heap<nint>(7, out var Ꮡx);
    foreach (var (_, v) in range(slice<any>([default, p.OrTypedNil(), (ж<Δrecord>)nil, new Δrecord(), m, (map<@string, nint>)default, (namedMap)default, c, (channel<nint>)(default), (f).OrTypedNilFunc(), ((Func<nint>)(default)).OrTypedNilFunc(),
        slice<nint>(default), slice<nint>([1]), (nint)0, x, (@string)""u8, (@string)"s", 0.0D, false, Ꮡx, @unsafe.Pointer.OrTypedNil((@unsafe.Pointer)default), @unsafe.Pointer.FromPinnedBox(Ꮡx), (namedPointer)default, (ж<error>)nil,
        new EmptyStruct(), new nint[]{}.array(), new ж<nint>[]{}.array(1), array<ж<nint>>([Ꮡx]), new holder(), new holder(p)]))) {
        var w = numbers(v);
        fmt.Printf("%T: nil value %v, type word %v, data word %v\n"u8, v, isNilValue(v), w[0] != 0, w[1] != 0);
    }
    ж<failure> none = default;
    fmt.Println("errors:", isNilError(default), isNilError(new failureжerror(none)), isNilError(new failureжerror(Ꮡ(new failure()))), isNilError(errors.New("x")));

    var (a, b) = (numbers((nint)1), numbers((nint)2));
    fmt.Println("types:", a[0] == b[0], a[0] == numbers("s")[0], a[0] == (uintptr)words((nint)3).typ);
    any held = Ꮡx;
    var word = numbers(held);
    fmt.Println("pointer number:", word[1] == (uintptr)Ꮡx, numbers(m)[1] == (uintptr)load(@unsafe.Pointer.FromPinnedBox(Ꮡm)));
    ref var value = ref heap<any>(out var Ꮡvalue);

    value = new Δrecord(Name: "value", N: 9);
    var first = numbers(value);
    collect();
    var other = value;
    fmt.Println("after a collection:", numbers(held) == word, numbers(value) == first, numbers(other) == first);
    var number = @unsafe.Pointer.ElementValue(@unsafe.Pointer.FromPinnedBox(Ꮡvalue), 1, 2);
    fmt.Println("read back:", (@unsafe.Pointer.To<Δrecord>((@unsafe.Pointer)number)).Name, (@unsafe.Pointer.To<Δrecord>((@unsafe.Pointer)number)).N);
    ref var n = ref heap<any>((any)(nint)41, out var Ꮡn);
    fmt.Println("read back:", ~@unsafe.Pointer.To<nint>((@unsafe.Pointer)@unsafe.Pointer.ElementValue(@unsafe.Pointer.FromPinnedBox(Ꮡn), 1, 2)));

    ref var s = ref heap<fielded>(new fielded(n: 1), out var Ꮡs);
    foreach (var i in range(2)) {
        fmt.Print(@unsafe.Pointer.ElementValue(@unsafe.Pointer.FromPinnedBox(Ꮡs.Ꮡv), i, 2) == 0, " ");
    }
    s.v = p.OrTypedNil();
    foreach (var i in range(2)) {
        fmt.Print(@unsafe.Pointer.ElementValue(@unsafe.Pointer.FromPinnedBox(Ꮡs.Ꮡv), i, 2) == 0, " ");
    }
    fmt.Println(@unsafe.Pointer.ElementValue(@unsafe.Pointer.FromPinnedBox(Ꮡs.Ꮡv), 1, 2) == (uintptr)p);
    outOfRange(p.OrTypedNil(), 2);

    ref var pair = ref heap<array<uintptr>>(array<uintptr>([1, 2, 3, 4]), out var Ꮡpair);
    @unsafe.Pointer q = @unsafe.Pointer.FromBox(Ꮡpair.at<uintptr>(1));
    @unsafe.Pointer.ElementRef<uintptr>(q, 0, 2) = 20;
    @unsafe.Pointer.ElementRef<uintptr>(q, 1, 2) += 5;
    @unsafe.Pointer.ElementRef<uintptr>(q, 1, 2)++;
    (@unsafe.Pointer.ElementRef<uintptr>(q, 0, 2), x) = (@unsafe.Pointer.ElementValue(q, 1, 2), (nint)@unsafe.Pointer.ElementValue(q, 0, 2));
    @unsafe.Pointer.Element<uintptr>(q, 1, 2).Value += 100;
    fmt.Println("words of an array:", pair, x, @unsafe.Pointer.ElementValue(q, 1, 2), @unsafe.Pointer.LoadArray<uintptr>(q, 2));
}

internal static void outOfRange(any vʗp, nint i) { GoFrame ᒐ = default; try {
    ref var v = ref heap(vʗp, out var Ꮡv);

    defer([GoFunc("outOfRange.func1")] () => {
        fmt.Println("index:", recover());
    }, ref ᒐ);
    fmt.Println(@unsafe.Pointer.ElementValue(@unsafe.Pointer.FromPinnedBox(Ꮡv), i, 2));
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

partial struct failure {
    internal nint code;
}

internal static @string Error(this ref failure _) { return "failure"; }

} // end main_package
