namespace go;

using fmt = fmt_package;
using reflect = reflect_package;
using runtime = runtime_package;
using @unsafe = unsafe_package;

partial class main_package {

partial struct eface {
    internal @unsafe.Pointer typ, data;
}

partial struct Δrecord {
    public @string Name;
    public nint N;
}

partial struct namedMap /*map[@string, nint]*/;
partial struct namedChan /*chan nint*/;

internal static eface words(any vʗp) {
    ref var v = ref heap(vʗp, out var Ꮡv);

    return ~Ꮡv.Reinterpret<any, eface>();
}

internal static @unsafe.Pointer load(@unsafe.Pointer p) { return @unsafe.Pointer.LoadWord(@unsafe.Pointer.To<@unsafe.Pointer>(p)); }

internal static void collect() {
    for (nint i = 0; i < 5; i++) {
        runtime.GC();
    }
}

internal static map<uintptr, @string> cache = new map<uintptr, @string>{};

internal static partial (@string name, bool hit) typeName(any v) {
    @string name = default;
    bool hit = default;

    var key = (uintptr)words(v).typ;
    (name, hit) = cache[key, ꟷ]; if (!hit) {
        name = reflect.TypeOf(v).String();
        cache[key] = name;
    }
    return (name, hit);
}

internal partial struct main_rows /*dyn*/ {
    internal @string name;
    internal any v;
    internal @unsafe.Pointer variable;
}

internal static void main() {
    var values = slice<any>([(@string)""u8, (nint)1, new Δrecord(), slice<nint>([]), new map<@string, nint>{}, Ꮡ(new Δrecord()), new namedMap(new map<@string, nint>{})]);
    foreach (var (_, v) in range(values)) {
        typeName(v);
    }
    collect();
    foreach (var (_, v) in range(values)) {
        var (name, hit) = typeName(v);
        fmt.Printf("%s: found after a collection %v\n"u8, name, hit);
    }
    fmt.Println("types cached:", len(cache));

    var p = Ꮡ(new Δrecord(Name: "p"));
    fmt.Println("pointer:", words(p.OrTypedNil()).data == @unsafe.Pointer.FromPinnedBox(p), (uintptr)words(p.OrTypedNil()).data == (uintptr)p);

    ref var m = ref heap<map<@string, nint>>(new map<@string, nint>{["a"] = 1}, out var Ꮡm);
    ref var nm = ref heap<namedMap>(new namedMap(new map<@string, nint>{["a"] = 1}), out var Ꮡnm);
    ref var c = ref heap<channel<nint>>(new channel<nint>(1), out var Ꮡc);
    ref var nc = ref heap<namedChan>(new namedChan(1), out var Ꮡnc);
    var pʗ1 = p;
    ref var f = ref heap<Func<nint>>([GoFunc("main.func1")] () => pʗ1.N, out var Ꮡf);
    var rows = slice<main_rows>([new("map", m, @unsafe.Pointer.FromPinnedBox(Ꮡm)), new("named map", nm, @unsafe.Pointer.FromPinnedBox(Ꮡnm)), new("chan", c, @unsafe.Pointer.FromPinnedBox(Ꮡc)), new("named chan", nc, @unsafe.Pointer.FromPinnedBox(Ꮡnc))]);
    foreach (var (_, r) in range(rows)) {
        @unsafe.Pointer word = load(r.variable);
        fmt.Printf("%s: load == load %v, load == data word %v, load == reflect %v\n"u8, r.name, load(r.variable) == word,
            words(r.v).data == word && (uintptr)words(r.v).data == (uintptr)word, reflect.ValueOf(r.v).Pointer() == (uintptr)word);
        var number = (uintptr)word;
        collect();
        fmt.Printf("%s: after a collection load %v, data word %v\n"u8, r.name, (uintptr)load(r.variable) == number, (uintptr)words(r.v).data == number);
    }
    fmt.Println("func:", words((f).OrTypedNilFunc()).data == ~Ꮡ(@unsafe.Pointer.OfFunc(f)), words((f).OrTypedNilFunc()).data == words((f).OrTypedNilFunc()).data);
    fmt.Println("func through a pointer:", load(@unsafe.Pointer.FromPinnedBox(Ꮡf)) == words((f).OrTypedNilFunc()).data, (uintptr)load(@unsafe.Pointer.FromPinnedBox(Ꮡf)) == (uintptr)words((f).OrTypedNilFunc()).data);
    @unsafe.Pointer up = @unsafe.Pointer.FromPinnedBox(p);
    fmt.Println("unsafe.Pointer:", words(@unsafe.Pointer.OrTypedNil(up)).data == up, (uintptr)words(@unsafe.Pointer.OrTypedNil(up)).data == (uintptr)up, words(@unsafe.Pointer.OrTypedNil((@unsafe.Pointer)default)).data == nil);
    fmt.Println("two maps:", words(new map<@string, nint>{}).data == words(new map<@string, nint>{}).data);
    fmt.Println("nil:", words((map<@string, nint>)default).data == nil, words((namedMap)default).data == nil, words((channel<nint>)(default)).data == nil,
        words((namedChan)default).data == nil, words(((Action)(default)).OrTypedNilFunc()).data == nil, words((ж<Δrecord>)nil).data == nil);

    ref var back = ref heap<any>(out var Ꮡback);
    global::go.golib.HeaderStore.Store(Ꮡback.Reinterpret<any, eface>(), words(m));
    back._<map<@string, nint>>()["b"] = 2;
    fmt.Println("round trip:", m["b"], len(m));
    global::go.golib.HeaderStore.Store(Ꮡback.Reinterpret<any, eface>(), words(@unsafe.Pointer.OrTypedNil(up)));
    fmt.Println("round trip of an unsafe.Pointer:", back._<@unsafe.Pointer>() == up, (@unsafe.Pointer.To<Δrecord>(back._<@unsafe.Pointer>())).Value.Name);
}

} // end main_package
