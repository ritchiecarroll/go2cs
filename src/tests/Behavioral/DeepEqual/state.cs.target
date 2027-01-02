namespace go;

using fmt = fmt_package;
using os = os_package;
using reflect = reflect_package;
using strings = strings_package;
using Δsync = sync_package;
using atomic = go.sync.atomic_package;
using weak = weak_package;
using go.sync;

partial class main_package {

partial struct mark {
    public nint X;
}

partial struct valueHolder {
    public @string Name;
    public reflect.Value V;
}

partial struct counters {
    internal atomic.Int64 hits;
    internal atomic.Pointer<mark> last;
}

internal static void hiddenState() {
    var p = Ꮡ(new mark(1));
    var q = Ꮡ(new mark(1));
    ref var r = ref heap<ж<mark>>(out var Ꮡr);
    r = Ꮡ(new mark(2));
    var (vp, vq, vr) = (reflect.ValueOf(p.OrTypedNil()), reflect.ValueOf(q.OrTypedNil()), reflect.ValueOf(r.OrTypedNil()));
    fmt.Println("Value:", reflect.DeepEqual(vp, vp), reflect.DeepEqual(vp, reflect.ValueOf(p.OrTypedNil())), reflect.DeepEqual(vp, vq), reflect.DeepEqual(vp, vr));
    fmt.Println("Value of a field:", reflect.DeepEqual(vp.Elem().Field(0), vp.Elem().Field(0)), reflect.DeepEqual(vp.Elem().Field(0), vq.Elem().Field(0)));
    fmt.Println("Value, elem:", reflect.DeepEqual(vp.Elem(), vp.Elem()), reflect.DeepEqual(vp.Elem(), vq.Elem()));
    fmt.Println("Value, type:", reflect.DeepEqual(vp, reflect.ValueOf(Ꮡr)), reflect.DeepEqual(new reflect.Value(), new reflect.Value()), reflect.DeepEqual(vp, new reflect.Value()));
    fmt.Println("Value in a struct:", reflect.DeepEqual(new valueHolder("a", vp), new valueHolder("a", vp)), reflect.DeepEqual(new valueHolder("a", vp), new valueHolder("a", vr)));
    fmt.Println("Value in a slice:", reflect.DeepEqual(slice<reflect.Value>([vp, vq]), slice<reflect.Value>([vp, vq])), reflect.DeepEqual(slice<reflect.Value>([vp, vq]), slice<reflect.Value>([vp, vr])));
    var marks = slice<mark>([new(1), new(1)]);
    var (first, second, again) = (reflect.ValueOf(marks).Index(0), reflect.ValueOf(marks).Index(1), reflect.ValueOf(marks).Index(0));
    fmt.Println("Value of an element:", reflect.DeepEqual(first, again), reflect.DeepEqual(first, second), first == again, first == second, len(new map<reflect.Value, nint>{[first] = 1, [second] = 2, [again] = 3}));
    var (m, n) = (new map<@string, nint>{["a"] = 1}, new map<@string, nint>{["a"] = 1});
    fmt.Println("Value of a map:", reflect.DeepEqual(reflect.ValueOf(m), reflect.ValueOf(m)), reflect.DeepEqual(reflect.ValueOf(m), reflect.ValueOf(n)));

    constants();

    ref var a = ref heap(new counters(), out var Ꮡa);
    ref var b = ref heap(new counters(), out var Ꮡb);
    fmt.Println("atomics:", reflect.DeepEqual(Ꮡa, Ꮡb));
    Ꮡa.Ꮡlast.Store(p);
    fmt.Println("one stored:", reflect.DeepEqual(Ꮡa, Ꮡb));
    Ꮡb.Ꮡlast.Store(q);
    fmt.Println("equal pointees:", reflect.DeepEqual(Ꮡa, Ꮡb));
    Ꮡb.Ꮡlast.Store(p);
    fmt.Println("one pointer:", reflect.DeepEqual(Ꮡa, Ꮡb));
    Ꮡa.Ꮡlast.Store(nil);
    Ꮡb.Ꮡlast.Store(nil);
    fmt.Println("both nil:", reflect.DeepEqual(Ꮡa, Ꮡb));
    Ꮡb.Ꮡhits.Add(1);
    fmt.Println("one hit:", reflect.DeepEqual(Ꮡa, Ꮡb));

    ref var m1 = ref heap(new Δsync.Map(), out var Ꮡm1);
    ref var m2 = ref heap(new Δsync.Map(), out var Ꮡm2);
    fmt.Println("sync.Map, unused:", reflect.DeepEqual(Ꮡm1, Ꮡm2));
    Ꮡm1.Store("k", (nint)1);
    fmt.Println("sync.Map, one entry:", reflect.DeepEqual(Ꮡm1, Ꮡm2), reflect.DeepEqual(Ꮡm1, Ꮡm1));
    Ꮡm2.Store("k", (nint)1);
    fmt.Println("sync.Map, one entry each:", reflect.DeepEqual(Ꮡm1, Ꮡm2));

    ref var w1 = ref heap(new Δsync.WaitGroup(), out var Ꮡw1);
    ref var w2 = ref heap(new Δsync.WaitGroup(), out var Ꮡw2);
    fmt.Println("WaitGroup, unused:", reflect.DeepEqual(Ꮡw1, Ꮡw2));
    Ꮡw1.Add(1);
    fmt.Println("WaitGroup, 1 and 0:", reflect.DeepEqual(Ꮡw1, Ꮡw2));
    Ꮡw2.Add(1);
    fmt.Println("WaitGroup, 1 and 1:", reflect.DeepEqual(Ꮡw1, Ꮡw2));
    Ꮡw1.Done();
    Ꮡw2.Done();
    fmt.Println("WaitGroup, done:", reflect.DeepEqual(Ꮡw1, Ꮡw2), reflect.DeepEqual(Ꮡw1, @new<Δsync.WaitGroup>()));

    ref var p1 = ref heap(new Δsync.Pool(), out var Ꮡp1);
    ref var p2 = ref heap(new Δsync.Pool(), out var Ꮡp2);
    fmt.Println("Pool, unused:", reflect.DeepEqual(Ꮡp1, Ꮡp2));
    Ꮡp1.Put((nint)1);
    fmt.Println("Pool, one used:", reflect.DeepEqual(Ꮡp1, Ꮡp2), reflect.DeepEqual(Ꮡp1, Ꮡp1));
    ref var newer = ref heap<Δsync.Pool>(new Δsync.Pool(New: [GoFunc("hiddenState.func1")] () => (nint)1), out var Ꮡnewer);
    fmt.Println("Pool, New set:", reflect.DeepEqual(Ꮡnewer, Ꮡ(new Δsync.Pool(New: newer.New))));

    fmt.Println("weak:", reflect.DeepEqual(weak.Make<mark>(p), weak.Make<mark>(p)), reflect.DeepEqual(weak.Make<mark>(p), weak.Make<mark>(q)), reflect.DeepEqual(new weak.Pointer<mark>(), new weak.Pointer<mark>()));
    fmt.Println(p.X, q.X, r.X);
}

partial struct Δrecord {
    public nint X;
    public @string Name;
    public slice<@string> Tags;
    public any Any;
}

internal static partial void constants() {
    var of = reflect.ValueOf;
    var equal = reflect.DeepEqual;
    nint small = len(os.Args) % 1 + 7;
    @string empty = strings.Repeat("a", 0);
    var off = len(os.Args) < 0;
    fmt.Println("one constant:", equal(of((nint)500), of((nint)500)), equal(of((@string)"ab"), of((@string)"ab")), equal(of(1.5D), of(1.5D)), equal(of(new Δrecord(X: 1, Name: "a")), of(new Δrecord(X: 1, Name: "a"))), equal(of(new Δrecord(X: 1, Any: (nint)2)), of(new Δrecord(X: 1, Any: (nint)2))));
    fmt.Println("two constants:", equal(of((nint)500), of((nint)501)), equal(of((@string)"ab"), of((@string)"ac")), equal(of(1.5D), of(2.5D)), equal(of(new Δrecord(X: 1, Name: "a")), of(new Δrecord(X: 1, Name: "b"))), equal(of((nint)1), of((nuint)1)));
    fmt.Println("small:", equal(of(small), of(small)), equal(of(empty), of(empty)), equal(of(off), of(off)), equal(of(small), of(small + 1)), equal(of(off), of(!off)));
    fmt.Println("nil slice:", equal(of(slice<nint>(default)), of(slice<nint>(default))), equal(of(slice<nint>([1])), of(slice<nint>([1]))), equal(of(slice<nint>(default)), of(slice<nint>([1]))));
    var t = reflect.TypeOf(new Δrecord());
    fmt.Println("zero:", equal(reflect.Zero(t), reflect.Zero(t)), equal(reflect.Zero(t), of(new Δrecord(Tags: ["a"]))), equal(of(new EmptyStruct()), of(new EmptyStruct())));
    places();
}

internal static partial void places() {
    var of = reflect.ValueOf;
    var equal = reflect.DeepEqual;
    ref var r = ref heap<Δrecord>(new Δrecord(X: 1, Name: "a", Tags: ["a", "b"], Any: slice<nint>([1])), out var Ꮡr);
    var other = new Δrecord(X: 1, Name: "a", Tags: ["a", "b"], Any: slice<nint>([1]));
    var (v, w, slot) = (of(r), of(other), of(Ꮡr).Elem());
    foreach (var i in range(v.NumField())) {
        fmt.Print(equal(v.Field(i), v.Field(i)), equal(slot.Field(i), slot.Field(i)), equal(v.Field(i), slot.Field(i)), " ");
    }
    fmt.Println();
    fmt.Println("one place:", equal(slice<reflect.Value>([v.Field(2), v.Field(3)]), slice<reflect.Value>([v.Field(2), v.Field(3)])), equal(v.Field(2), w.Field(2)), equal(v.Field(3), w.Field(3)), equal(v.Field(2), v.Field(2).Slice(0, 1)));
    var rows = of(slice<slice<nint>>([[1], [1]]));
    fmt.Println("rows:", equal(rows.Index(0), rows.Index(0)), equal(rows.Index(0), rows.Index(1)));
}

} // end main_package
