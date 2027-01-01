namespace go;

using fmt = fmt_package;
using reflect = reflect_package;
using runtime = runtime_package;
using strings = strings_package;
using Δsync = sync_package;
using @unsafe = unsafe_package;

partial class main_package {

partial struct account {
    internal @string name;
    internal Δsync.Mutex mu;
    internal nint n;
}

internal static partial void fields(reflect.Type t, nint depth) {
    for (nint i = 0; i < t.NumField(); i++) {
        var f = t.Field(i);
        fmt.Printf("%s%s %v size %d exported %v\n"u8, strings.Repeat("  ", depth), f.Name, f.Type, f.Type.Size(), f.IsExported());

        if (f.Type.Kind() == reflect.Struct && !strings.Contains(f.Type.String(), "atomic.Pointer")) {
            fields(f.Type, depth + 1);
        }
    }
}

internal static partial void show(@string name, any v) {
    var t = reflect.TypeOf(v);
    fmt.Println("==", name, t, t.Size());
    fmt.Printf("%v\n%+v\n"u8, v, v);

    if (name != "Map"u8) {
        fmt.Printf("%#v\n"u8, v);
    }

    fields(t, 1);
}

internal static void main() {
    show("Mutex", new Δsync.Mutex());
    show("RWMutex", new Δsync.RWMutex());
    show("Once", new Δsync.Once());
    show("WaitGroup", new Δsync.WaitGroup());
    show("Pool", new Δsync.Pool());
    show("Map", new Δsync.Map());
    show("account", new account(name: "a", n: 7));
    fmt.Println("unsafe.Sizeof:", /* unsafe.Sizeof(sync.Mutex{}) */ (uintptr)8, /* unsafe.Sizeof(sync.Pool{}) */ (uintptr)40, /* unsafe.Sizeof(sync.Map{}) */ (uintptr)48);

    ref var a = ref heap(new account(), out var Ꮡa);
    Ꮡa.Ꮡmu.Lock();
    fmt.Printf("locked %+v\n"u8, a.mu);
    fmt.Println("try while locked:", Ꮡa.Ꮡmu.TryLock());
    ref var b = ref heap<account>(a, out var Ꮡb);
    Ꮡa.Ꮡmu.Unlock();
    fmt.Printf("unlocked %+v copy %+v\n"u8, a.mu, b.mu);
    fmt.Println("equal:", a.mu == b.mu, a.mu == new Δsync.Mutex());
    fmt.Println("try the copy:", Ꮡb.Ꮡmu.TryLock(), "the original:", Ꮡa.Ꮡmu.TryLock());
    Ꮡa.Ꮡmu.Unlock();

    ref var rw = ref heap(new Δsync.RWMutex(), out var Ꮡrw);
    Ꮡrw.RLock();
    fmt.Printf("read-locked %+v\n"u8, rw);
    Ꮡrw.RUnlock();
    Ꮡrw.Lock();
    fmt.Printf("write-locked %+v\n"u8, rw);
    Ꮡrw.Unlock();

    ref var once = ref heap(new Δsync.Once(), out var Ꮡonce);
    Ꮡonce.Do([GoFunc("main.func1")] () => {
        fmt.Printf("inside Do %+v\n"u8, Ꮡonce.Value);
    });
    fmt.Printf("done %+v\n"u8, once);

    ref var p = ref heap(new Δsync.Pool(), out var Ꮡp);
    Ꮡp.Put("x");
    var v = reflect.ValueOf(Ꮡp).Elem();
    fmt.Println("pool:", v.FieldByName("local").IsNil(), v.FieldByName("localSize").Uint() == (uint64)runtime.GOMAXPROCS(0),
        v.FieldByName("victim").IsNil(), v.FieldByName("victimSize").Uint(), v.FieldByName("New").IsNil());
    fmt.Println("pool get:", Ꮡp.Get(), Ꮡp.Get());

    ref var m = ref heap(new Δsync.Map(), out var Ꮡm);
    ref var unused = ref heap<Δsync.Map>(m, out var Ꮡunused);
    fmt.Println("unused deep equal:", reflect.DeepEqual(Ꮡm, Ꮡunused));
    Ꮡm.Store("k", (nint)1);
    var h = reflect.ValueOf(Ꮡm).Elem().FieldByName("m");
    fmt.Println("map:", h.FieldByName("inited").FieldByName("v").Uint(), h.FieldByName("initMu"),
        h.FieldByName("root").FieldByName("v").IsNil(), h.FieldByName("keyHash").IsNil(), h.FieldByName("valEqual").IsNil());
    fmt.Println("used deep equal:", reflect.DeepEqual(Ꮡm, Ꮡm), reflect.DeepEqual(Ꮡm, Ꮡunused));
    Ꮡm.Clear();
    var (_, ok) = Ꮡm.Load("k");
    fmt.Println("cleared:", ok, h.FieldByName("inited").FieldByName("v").Uint(), h.FieldByName("root").FieldByName("v").IsNil());
    var (got, loaded) = Ꮡm.LoadOrStore("k", (nint)2);
    fmt.Println("after clear:", got, loaded);
}

} // end main_package
