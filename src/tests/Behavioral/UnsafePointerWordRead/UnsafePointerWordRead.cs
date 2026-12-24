namespace go;

using fmt = fmt_package;
using reflect = reflect_package;
using @unsafe = unsafe_package;

partial class main_package {

internal partial struct main_named /*map[@string, nint]*/;

internal static void main() {
    ref var u = ref heap<uintptr>((uintptr)0xC0FFEE, out var Ꮡu);
    @unsafe.Pointer q = ~Ꮡ(new @unsafe.Pointer(~Ꮡu));
    fmt.Println("uintptr word round-trips:", (uintptr)q == 0xC0FFEE);

    ref var c = ref heap<channel<nint>>(new channel<nint>(1), out var Ꮡc);
    @unsafe.Pointer p = ~Ꮡ(@unsafe.Pointer.OfWordValue(c));
    fmt.Println("live channel word is non-nil:", p != nil);

    @unsafe.Pointer p2 = ~Ꮡ(@unsafe.Pointer.OfWordValue(c));
    fmt.Println("re-read agrees:", (uintptr)p == (uintptr)p2);

    ref var c2 = ref heap<channel<nint>>(out var Ꮡc2);
    c2 = c;
    ref var other = ref heap<channel<nint>>(out var Ꮡother);
    other = new channel<nint>(1);
    fmt.Println("one channel, one word:", p == ~Ꮡ(@unsafe.Pointer.OfWordValue(c2)), p == ~Ꮡ(@unsafe.Pointer.OfWordValue(other)));
    ref var m = ref heap<map<@string, nint>>(new map<@string, nint>{["a"] = 1}, out var Ꮡm);
    ref var m2 = ref heap<map<@string, nint>>(m, out var Ꮡm2);
    ref var n = ref heap<main_named>(out var Ꮡn);
    ref var e = ref heap<main_named>(out var Ꮡe);

    e = new main_named(new map<@string, nint>{});
    ref var nc = ref heap(/*<-*/channel<nint>.RecvOnly, out var Ꮡnc);
    @unsafe.Pointer mp = ~Ꮡ(@unsafe.Pointer.OfWordValue(m));
    fmt.Println("map words:", mp == nil, mp == ~Ꮡ(@unsafe.Pointer.OfWordValue(m2)), reflect.ValueOf(m).UnsafePointer() == mp, reflect.ValueOf(c).UnsafePointer() == p);
    fmt.Println("nil words:", ~Ꮡ(@unsafe.Pointer.OfWordValue(n)) == nil, ~Ꮡ(@unsafe.Pointer.OfWordValue(e)) == nil, ~Ꮡ(@unsafe.Pointer.OfWordValue(nc)) == nil);
    n = e;
    fmt.Println("assigned:", ~Ꮡ(@unsafe.Pointer.OfWordValue(n)) == ~Ꮡ(@unsafe.Pointer.OfWordValue(e)));
    (Ꮡn.Reinterpret<main_named, map<@string, nint>>()).Value["b"] = 2;
    fmt.Println("written through:", n["b"], len(e));

    definedWords();
}

partial struct handle /*num:uintptr*/;
partial struct console /*num:uintptr*/;

partial struct holder {
    internal int32 pad;
    internal handle h;
}

internal static uintptr wordOf(@unsafe.Pointer p) { return (uintptr)p; }

internal static uintptr ofParameter(handle hʗp) {
    ref var h = ref heap(hʗp, out var Ꮡh);

    return wordOf(~Ꮡ(new @unsafe.Pointer((uintptr)(~Ꮡh))));
}

internal static uintptr ofPointer(ж<handle> h) { return wordOf(~Ꮡ(new @unsafe.Pointer((uintptr)(~h)))); }

internal static void definedWords() {
    ref var h = ref heap(new handle(), out var Ꮡh);
    h = 42;
    @unsafe.Pointer p = ~Ꮡ(new @unsafe.Pointer((uintptr)(~Ꮡh)));
    fmt.Println("defined, a variable:", (uintptr)p, p == ~Ꮡ(new @unsafe.Pointer((uintptr)(~Ꮡh))));

    var b = Ꮡ(new holder(1, 43));
    ref var v = ref heap<holder>(out var Ꮡv);
    v = new holder(2, 44);
    fmt.Println("a field:", wordOf(~Ꮡ(new @unsafe.Pointer((uintptr)(~b.Ꮡh)))), wordOf(~Ꮡ(new @unsafe.Pointer((uintptr)(~Ꮡv.Ꮡh)))));

    var s = slice<handle>([45, 46]);
    ref var a = ref heap<array<handle>>(out var Ꮡa);
    a = array<handle>([47, 48]);
    fmt.Println("an element:", wordOf(~Ꮡ(new @unsafe.Pointer((uintptr)(~Ꮡ(s, 1))))), wordOf(~Ꮡ(new @unsafe.Pointer((uintptr)(~Ꮡa.at<handle>(1))))));
    fmt.Println("through a pointer:", ofPointer(Ꮡh), ofPointer(b.Ꮡh), ofPointer(Ꮡ(s, 0)));
    fmt.Println("a parameter:", ofParameter(49));

    ref var c = ref heap(new console(), out var Ꮡc);
    c = 50;
    fmt.Println("defined over defined:", wordOf(~Ꮡ(new @unsafe.Pointer((uintptr)(~Ꮡc)))));

    h = 0;
    fmt.Println("zero is nil:", ~Ꮡ(new @unsafe.Pointer((uintptr)(~Ꮡh))) == nil);
}

} // end main_package
