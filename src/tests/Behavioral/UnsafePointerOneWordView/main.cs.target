namespace go;

using fmt = fmt_package;
using @unsafe = unsafe_package;

partial class main_package {

partial struct rec {
    internal nint a;
    internal @string s;
}

partial struct node {
    internal @string name;
    internal @unsafe.Pointer w;
}

partial struct table /*map[@string, nint]*/;

internal static @unsafe.Pointer noescape(@unsafe.Pointer p) {
    var x = (uintptr)p;
    return (@unsafe.Pointer)((uintptr)(x ^ 0));
}

internal static map<@string, nint> readMap(@unsafe.Pointer p) { return ~@unsafe.Pointer.To<map<@string, nint>>(p); }
internal static table readTable(@unsafe.Pointer p) { return ~@unsafe.Pointer.To<table>(p); }
internal static channel<nint> readChan(@unsafe.Pointer p) { return ~@unsafe.Pointer.To<channel<nint>>(p); }
internal static ж<rec> readRec(@unsafe.Pointer p) { return ~@unsafe.Pointer.To<ж<rec>>(p); }

internal static void main() {
    ref var m = ref heap<map<@string, nint>>(new map<@string, nint>{["k"] = 3}, out var Ꮡm);
    ref var c = ref heap<channel<nint>>(new channel<nint>(4), out var Ꮡc);
    var r = Ꮡ(new rec(7, "seven"));

    ref var mw = ref heap<@unsafe.Pointer>(~Ꮡ(@unsafe.Pointer.OfWordValue(m)), out var Ꮡmw);
    ref var cw = ref heap<@unsafe.Pointer>(~Ꮡ(@unsafe.Pointer.OfWordValue(c)), out var Ꮡcw);
    ref var rw = ref heap<@unsafe.Pointer>(@unsafe.Pointer.FromPinnedBox(r), out var Ꮡrw);

    var evalᴛ1 = readMap(@unsafe.Pointer.FromBox(Ꮡmw));
    var evalᴛ2 = noescape(@unsafe.Pointer.FromBox(Ꮡmw));
    var evalᴛ3 = readMap(evalᴛ2);
    fmt.Println("map", evalᴛ1["k"], evalᴛ3["k"]);
    System.GC.KeepAlive(Ꮡmw);
    fmt.Println("table", readTable(@unsafe.Pointer.FromBox(Ꮡmw))["k"]);
    fmt.Println("chan", cap(readChan(@unsafe.Pointer.FromBox(Ꮡcw))), cap(readChan(noescape(@unsafe.Pointer.FromBox(Ꮡcw)))));
    System.GC.KeepAlive(Ꮡcw);
    var evalᴛ4 = readRec(@unsafe.Pointer.FromBox(Ꮡrw));
    var evalᴛ5 = noescape(@unsafe.Pointer.FromBox(Ꮡrw));
    var evalᴛ6 = readRec(evalᴛ5);
    fmt.Println("pointer", evalᴛ4.s, evalᴛ6.s);
    System.GC.KeepAlive(Ꮡrw);

    readMap(@unsafe.Pointer.FromBox(Ꮡmw))["new"] = 9;
    readRec(@unsafe.Pointer.FromBox(Ꮡrw)).a++;
    readChan(@unsafe.Pointer.FromBox(Ꮡcw)).ᐸꟷ(5);
    var evalᴛ7 = ᐸꟷ(c);
    var evalᴛ8 = readRec(@unsafe.Pointer.FromBox(Ꮡrw));
    fmt.Println("shared", m["new"], r.a, evalᴛ7, evalᴛ8 == r);

    var n = Ꮡ(new node("n", mw));
    fmt.Println("field map", readMap(@unsafe.Pointer.FromBox(n.Ꮡw))["k"]);
    n.w = rw;
    fmt.Println("field pointer", readRec(@unsafe.Pointer.FromBox(n.Ꮡw)).a);

    var e = slice<@unsafe.Pointer>([rw, mw, cw]);
    var evalᴛ9 = readRec(@unsafe.Pointer.FromBox(Ꮡ(e, 0)));
    var evalᴛ10 = readMap(@unsafe.Pointer.FromBox(Ꮡ(e, 1)));
    var evalᴛ11 = readChan(@unsafe.Pointer.FromBox(Ꮡ(e, 2)));
    fmt.Println("elements", evalᴛ9.a, evalᴛ10["k"], cap(evalᴛ11));

    @unsafe.Pointer @base = @unsafe.Pointer.FromBox(Ꮡ(e, 0));
    fmt.Println("stepped", readMap(@unsafe.Add(@base, /* unsafe.Sizeof(base) */ (uintptr)8))["k"]);

    ref var w = ref heap<@unsafe.Pointer>(out var Ꮡw);
    @unsafe.Pointer p = @unsafe.Pointer.FromBox(Ꮡw);
    fmt.Println("nil", readMap(p) == nil, readChan(p) == nil, readRec(p) == nil);

    w = mw;
    fmt.Println("later", readMap(p)["k"]);
    w = rw;
    fmt.Println("later", readRec(p).s);
}

} // end main_package
