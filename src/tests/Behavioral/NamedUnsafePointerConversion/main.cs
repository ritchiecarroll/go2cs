global using ptr = go.unsafe_package.Pointer;

namespace go;

using fmt = fmt_package;
using runtime = runtime_package;
using strings = strings_package;
using @unsafe = unsafe_package;

partial class main_package {

partial struct stringptr /*global::go.unsafe_package.Pointer*/;

partial struct otherptr /*global::go.unsafe_package.Pointer*/;

partial struct deepptr /*global::go.unsafe_package.Pointer*/;

partial struct cell {
    internal nint n;
}

internal static stringptr pack(@string s) { return new stringptr(@unsafe.Pointer.FromPinnedBox(@unsafe.StringData(s))); }

internal static @string unpack(stringptr p, nint n) { return @unsafe.String(@unsafe.Pointer.To<byte>(p), n); }

internal static stringptr fromParam(ж<cell> c) { return new stringptr(@unsafe.Pointer.FromPinnedBox(c)); }

internal static stringptr self(this ж<cell> Ꮡc) { return new stringptr(@unsafe.Pointer.FromPinnedBox(Ꮡc)); }

internal static stringptr fromLocal() {
    ref var x = ref heap<cell>(new cell(n: 7), out var Ꮡx);
    return new stringptr(@unsafe.Pointer.FromPinnedBox(Ꮡx));
}

internal static stringptr fromNew(nint n) { return new stringptr(@unsafe.Pointer.FromPinnedBox(Ꮡ(new cell(n: n)))); }

internal static slice<slice<byte>> sink;

internal static void churn() {
    for (nint i = 0; i < 256; i++) {
        sink = append(sink, new slice<byte>(4096));
    }
    sink = default;
    runtime.GC();
}

internal static void main() {
    fmt.Println(unpack(pack("hello"), 5));

    var c = Ꮡ(new cell(n: 3));
    var evalᴛ1 = fromParam(c);
    var evalᴛ2 = c.self();
    var evalᴛ3 = fromLocal();
    fmt.Println((@unsafe.Pointer.To<cell>(evalᴛ1)).Value.n, (@unsafe.Pointer.To<cell>(evalᴛ2)).Value.n, (@unsafe.Pointer.To<cell>(evalᴛ3)).Value.n);

    var cells = new slice<stringptr>(64);
    foreach (var i in range(len(cells))) {
        cells[i] = fromNew(i);
    }
    stringptr label = pack(strings.Repeat("ab", 8));
    for (nint i = 0; i < 3; i++) {
        churn();
    }
    nint sum = 0;
    foreach (var (i, p) in range(cells)) {
        if ((@unsafe.Pointer.To<cell>(p)).Value.n != i) {
            fmt.Println("lost", i);
        }
        sum += (@unsafe.Pointer.To<cell>(p)).Value.n;
    }
    fmt.Println("retained", sum, unpack(label, 16));

    stringptr q = (stringptr)@unsafe.Pointer.FromPinnedBox(c);
    ptr a = ptr.FromPinnedBox(c);
    fmt.Println((@unsafe.Pointer.To<cell>(q)).Value.n, (@unsafe.Pointer.To<cell>((@unsafe.Pointer)q)).Value.n, (@unsafe.Pointer.To<cell>(a)).Value.n);
    fmt.Println((uintptr)c == (uintptr)c, new stringptr(@unsafe.Pointer.FromPinnedBox(c)) == q);
    otherptr o = (otherptr)(@unsafe.Pointer)q;
    deepptr d = (deepptr)(@unsafe.Pointer)o;
    fmt.Println((@unsafe.Pointer.To<cell>(o)).Value.n, (@unsafe.Pointer.To<cell>(d)).Value.n, ((stringptr)(@unsafe.Pointer)d) == q, ((stringptr)(@unsafe.Pointer)o) == q, (@unsafe.Pointer)o == @unsafe.Pointer.FromPinnedBox(c));

    importedArm();
    foreignArm();
    ptrFieldArm();
    namedPtrArm();
}

} // end main_package
