namespace go;

using json = encoding.json_package;
using fmt = fmt_package;
using strings = strings_package;
using Δsync = sync_package;
using atomic = go.sync.atomic_package;
using time = time_package;
using lib = EmbeddedGenericPromotion.lib_package;
using EmbeddedGenericPromotion;
using encoding;
using go.sync;

partial class main_package {

partial struct cache<K, V> {
    /*embed*/ public sync_package.RWMutex RWMutex;
    internal map<K, V> m;
}

partial struct byPointer<T> {
    /*embed*/ internal ж<cache<@string, T>> cache;
}

partial struct layered<V, K> {
    internal nint n;
    /*embed*/ internal cache<K, V> cache;
}

partial struct nearer {
    /*embed*/ public EmbeddedGenericPromotion.lib_package.Guard Guard;
    /*embed*/ internal layered<nint, @string> layered;
}

partial struct stamp<T> {
    /*embed*/ public ж<strings_package.Builder> Builder;
    internal T v;
}

partial struct timed<T> {
    /*embed*/ public time_package.Time Time;
    internal T v;
}

partial interface lister<T> {
    (slice<T>, error) List(@string prefix);
    (T, error) Get(nint i);
}

partial interface adder<T> {
    void Add(T v);
}

partial struct keyed<K, V> {
    /*embed*/ public EmbeddedGenericPromotion.lib_package.Indexer<V> Indexer;
    internal K key;
}

partial struct nested<K, V> {
    /*embed*/ internal keyed<V, K> keyed;
}

partial struct Δclosed {
    /*embed*/ internal keyed<@string, nint> keyed;
}

partial struct kinds<O, OΔObject>
    where OΔObject : struct, lib.ObjectΔshape<O>
{
    /*embed*/ public EmbeddedGenericPromotion.lib_package.Kinds<O, OΔObject> Kinds;
}

partial struct guarded<T> {
    /*embed*/ public ж<EmbeddedGenericPromotion.lib_package.Indexer<T>> Indexer;
}

internal static (E item, error err) Get<E>(this guarded<E> g, nint i) {
    E item = builtin.GoZero<E>();

    if (i > 0) {
        return (item, fmt.Errorf("guarded %d"u8, i));
    }
    return g.Indexer.Get(i);
}

internal static V get<K, V>(this ж<cache<K, V>> Ꮡc, K k) { GoFrame ᒐ = default; bool ᒐd1 = false; try {
    k = k.ΔCopy();
    ref var c = ref Ꮡc.DerefOrNull();

    Ꮡc.of(cache<K, V>.ᏑRWMutex).RLock();
    /* defer c.RUnlock() */ ᒐd1 = true;
    return c.m[k, builtin.GoZero<V>].ΔCopy();
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); return default; } finally { if (ᒐd1) Ꮡc.of(cache<K, V>.ᏑRWMutex).RUnlock(); ᒐ.Run(); } }

internal static partial @string all<T>(any v) {
    var (l, ok) = v._<lister<T>>(ᐧ);
    var (_, adds) = v._<adder<T>>(ᐧ);
    if (!ok) {
        return fmt.Sprint("no lister ", adds);
    }
    var (items, _) = l.List("");
    var (first, err) = l.Get(0);
    var (_, err2) = l.Get(9);
    return fmt.Sprint(items, (first).OrTypedNilOf(), err, err2, adds);
}

internal partial interface held_m /*dyn*/ {
    bool TryLock();
    void Unlock();
}

internal static partial bool held(held_m m) {
    if (!m.TryLock()) {
        return true;
    }
    m.Unlock();
    return false;
}

// Hoisted @string literals (single allocation; Go keeps these in RODATA)
private static readonly @string addedˢ = "added"u8;

internal static partial void genericStructs() {
    var c = Ꮡ(new cache<@string, nint>(m: new map<@string, nint>{["a"] = 1}));
    var (l, ok) = ((any)c.OrTypedNil())._<Δsync.Locker>(ᐧ);
    var (_, value) = ((any)(c.Value))._<Δsync.Locker>(ᐧ);
    l.Lock();
    fmt.Println(ok, value, c.of(cache<@string, nint>.ᏑRWMutex).TryRLock());
    l.Unlock();
    Δsync.Locker @static = new cacheжLocker<@string, nint>(c);
    @static.Lock();
    @static.Unlock();
    fmt.Println(c.get((@string)"a"), held(new cacheжheld_m<@string, nint>(c)), held(new sync_RWMutexжheld_m(c.ᏑRWMutex)));

    var lay = Ꮡ(new layered<nint, @string>());
    foreach (var (i, lΔ1) in range(slice<Δsync.Locker>([new cacheжLocker<@string, nint>(c), new byPointer<nint>(c), new byPointerжLocker<nint>(Ꮡ(new byPointer<nint>(c))), new layeredжLocker<nint, @string>(lay), Δsync.NewCond(new layeredжLocker<nint, @string>(lay)).L]))) {
        lΔ1.Lock();
        fmt.Print(i, held(new cacheжheld_m<@string, nint>(c)), held(new layeredжheld_m<nint, @string>(lay)), " ");
        lΔ1.Unlock();
    }
    fmt.Println();
    var (_, pointer) = ((any)new byPointer<nint>(c))._<Δsync.Locker>(ᐧ);
    (_, value) = ((any)(lay.Value))._<Δsync.Locker>(ᐧ);
    fmt.Println(pointer, value);
    var near = Ꮡ(new nearer());
    var (lΔ2, okΔ1) = ((any)near.OrTypedNil())._<Δsync.Locker>(ᐧ); if (okΔ1) {
        lΔ2.Lock();
    }
    fmt.Println(held(new lib_Guardжheld_m(near.ᏑGuard)), held(new layeredжheld_m<nint, @string>(near.Ꮡlayered)));
    var b = new stamp<nint>(Ꮡ(new strings.Builder()), 1);
    b.Builder.WriteString("text");
    fmt.Stringer direct = b;
    (var s, ok) = ((any)b)._<fmt.Stringer>(ᐧ);
    var evalᴛ1 = direct.String();
    fmt.Println(ok, s, b, evalᴛ1);
    ref var when = ref heap<time.Time>(time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC), out var Ꮡwhen);
    fmt.Println(new timed<@string>(when, "v"), Ꮡ(new timed<nint>(when, 1)));
    foreach (var (_, v) in range(slice<any>([new timed<@string>(when, "v"), Ꮡ(new timed<nint>(when, 1)), slice<timed<bool>>([new(when, true)])]))) {
        var (text, err) = json.Marshal(v);
        fmt.Println((@string)text, err);
    }
    ref var back = ref heap(new timed<@string>(), out var Ꮡback);
    fmt.Println(json.Unmarshal(slice<byte>(@"""2020-02-29T00:00:00Z"""u8), Ꮡback), back.Time.Year(), back.Time.Equal(when));

    fmt.Println(all<nint>(new keyed<@string, nint>(lib.New<nint>("k", 1, 2), "key")), all<@string>(new keyed<@string, nint>()));
    fmt.Println(all<nint>(Ꮡ(new keyed<@string, nint>(lib.New<nint>("k", 3), "key"))));
    fmt.Println(all<@string>(new nested<@string, nint>(new keyed<nint, @string>(lib.New<@string>("n", (@string)"x"), 4))));
    fmt.Println(all<nint>(Ꮡ(new Δclosed(new keyed<@string, nint>(lib.New<nint>("c", 5), "key")))));
    lister<nint> ints = new keyed<@string, nint>(lib.New<nint>("static", 6, 7), "key");
    lister<@string> texts = new nestedжlister<@string, nint>(Ꮡ(new nested<@string, nint>(new keyed<nint, @string>(lib.New<@string>("static", (@string)"t"), 4))));
    fmt.Println(all<nint>(ints), all<@string>(texts));
    ref var g = ref heap<lib.Indexer<float64>>(lib.New<float64>("g", 1.5D), out var Ꮡg);
    fmt.Println(all<float64>(new guarded<float64>(Ꮡg)));

    adder<@string> add = new nestedжadder<@string, nint>(Ꮡ(new nested<@string, nint>()));
    add.Add(addedˢ);
    fmt.Println(all<@string>(add));

    (_, ok) = ((any)new kinds<ж<Pod>, lib.ObjectΔshapeDyn<ж<Pod>>>(lib.NewKinds<ж<Pod>, lib.ObjectΔshapeDyn<ж<Pod>>>(Ꮡ(new Pod(Name: "p")))))._<KindLister>(ᐧ);
    fmt.Println(ok);

    ref var counted = ref heap<indexes>(new indexes(Ꮡ(new @base<@string, lib.Indexer<nint>>())), out var Ꮡcounted);
    foreach (var (_, h) in range(slice<hitter>([counted, new indexesжhitter(Ꮡcounted)]))) {
        h.Hit();
        fmt.Println(h.Hits(), Ꮡcounted.of(indexes.Ꮡcount).Load());
    }
}

partial struct hits {
    internal atomic.Int64 count;
}

internal static void Hit(this ж<hits> Ꮡh) {
    ref var h = ref Ꮡh.DerefOrNull();

    h.count.Add(1);
}

internal static int64 Hits(this ж<hits> Ꮡh) {
    ref var h = ref Ꮡh.DerefOrNull();

    return h.count.Load();
}

partial struct @base<K, V> {
    /*embed*/ internal hits hits;
    internal map<K, V> m;
}

partial struct indexes {
    /*embed*/ internal ж<@base<@string, EmbeddedGenericPromotion.lib_package.Indexer<nint>>> @base;
}

partial interface hitter {
    void Hit();
    int64 Hits();
}

} // end main_package
