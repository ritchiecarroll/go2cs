namespace go;

using fmt = fmt_package;
using strings = strings_package;
using Δsync = sync_package;
using time = time_package;

partial class main_package {

partial struct cache {
    /*embed*/ public sync_package.RWMutex RWMutex;
    internal nint m;
}

partial struct layered {
    internal nint n;
    /*embed*/ internal cache cache;
}

partial struct viaLayer {
    /*embed*/ internal ж<layered> layered;
}

partial struct words {
    /*embed*/ public strings_package.Builder Builder;
}

partial struct page {
    /*embed*/ internal words words;
}

partial struct three {
    /*embed*/ internal layered layered;
}
partial struct own {
    /*embed*/ internal layered layered;
}

internal static void Lock(this ref own o) { fmt.Println("own lock"); }

partial struct plain {
    /*embed*/ public sync_package.Mutex Mutex;
}
partial struct ownBelow {
    /*embed*/ internal own own;
}

partial struct two {
    /*embed*/ internal layered layered;
    /*embed*/ internal plain plain;
}

partial struct up {
    /*embed*/ internal ownBelow ownBelow;
}

partial struct foreignWins {
    /*embed*/ internal up up;
    /*embed*/ internal plain plain;
}

partial struct foreignAbove {
    /*embed*/ internal foreignWins foreignWins;
}

partial struct ownWins {
    /*embed*/ internal three three;
    /*embed*/ internal own own;
}

partial struct tie {
    /*embed*/ internal cache cache;
    /*embed*/ internal plain plain;
}
partial struct tieBelow {
    /*embed*/ internal tie tie;
}
partial struct field {
    /*embed*/ internal layered layered;
    public nint Lock;
}
partial struct mixed {
    /*embed*/ internal words words;
    /*embed*/ internal ж<layered> layered;
}

partial struct gcache<K, V> {
    /*embed*/ public sync_package.RWMutex RWMutex;
    internal map<K, V> m;
}
partial struct glayer<V, K> {
    internal nint n;
    /*embed*/ internal gcache<K, V> gcache;
}
partial struct gthree<T> {
    /*embed*/ internal glayer<T, @string> glayer;
}
partial struct gptr<T> {
    /*embed*/ internal ж<gcache<@string, T>> gcache;
}
partial struct gptrLayer<T> {
    /*embed*/ internal ж<glayer<T, @string>> glayer;
}
partial struct gclosed {
    /*embed*/ internal glayer<nint, @string> glayer;
}
partial struct gown<T> {
    /*embed*/ internal glayer<T, @string> glayer;
}

internal static bool TryLock<E>(this ref gown<E> g) { return false; }

partial struct gtwo<T> {
    /*embed*/ internal glayer<T, @string> glayer;
    /*embed*/ internal plain plain;
}

partial struct gtime<T> {
    /*embed*/ public time_package.Duration Duration;
    internal T v;
}
partial struct gtime2<T> {
    /*embed*/ internal gtime<T> gtime;
}

internal partial interface levels_type /*dyn*/ {
    void Lock();
}

internal static partial void levels() {
    report("cache", new cache());
    report("layered", new layered());
    report("three", new three());
    report("viaLayer", new viaLayer());
    report("own", new own());
    report("ownBelow", new ownBelow());
    report("two", new two());
    report("fwins", new foreignWins());
    report("fabove", new foreignAbove());
    report("owins", new ownWins());
    report("tie", new tie());
    report("tieBelow", new tieBelow());
    report("field", new field());
    report("page", new page());
    report("mixed", new mixed());
    report("gcache", new gcache<@string, nint>());
    report("glayer", new glayer<nint, @string>());
    report("gthree", new gthree<bool>());
    report("gptr", new gptr<bool>());
    report("gptrLayer", new gptrLayer<bool>());
    report("gclosed", new gclosed());
    report("gown", new gown<nint>());
    report("gtwo", new gtwo<nint>());
    report("gtime", new gtime<nint>());
    report("gtime2", new gtime2<nint>());
    foreach (var (i, l) in range(slice<Δsync.Locker>([new threeжLocker(Ꮡ(new three())), new viaLayer(Ꮡ(new layered())), new viaLayerжLocker(Ꮡ(new viaLayer(Ꮡ(new layered())))), new ownжLocker(Ꮡ(new own())), new ownBelowжLocker(Ꮡ(new ownBelow())), new mixedжLocker(Ꮡ(new mixed(layered: Ꮡ(new layered())))), new gthreeжLocker<nint>(Ꮡ(new gthree<nint>())), new gptrжLocker<nint>(Ꮡ(new gptr<nint>(Ꮡ(new gcache<@string, nint>())))), new gptrLayer<nint>(Ꮡ(new glayer<nint, @string>())), new gclosedжLocker(Ꮡ(new gclosed())), new gownжLocker<@string>(Ꮡ(new gown<@string>()))]))) {
        l.Lock();
        fmt.Print(i, " ");
    }
    fmt.Println();

    var (t, g, f, a) = (Ꮡ(new two()), Ꮡ(new gtwo<nint>()), Ꮡ(new foreignWins()), Ꮡ(new foreignAbove()));
    foreach (var (_, l) in range(slice<Δsync.Locker>([new twoжLocker(t), new gtwoжLocker<nint>(g), new foreignWinsжLocker(f), new foreignAboveжLocker(a)]))) {
        l.Lock();
    }
    ((any)(Ꮡ(new ownWins())))._<levels_type>().Lock();
    fmt.Println(t.Ꮡplain.of(plain.ᏑMutex).TryLock(), t.Ꮡlayered.of(layered.ᏑRWMutex).TryLock(), g.Ꮡplain.of(plain.ᏑMutex).TryLock(), g.Ꮡglayer.of(glayer<nint, @string>.ᏑRWMutex).TryLock());
    fmt.Println(f.Ꮡplain.of(plain.ᏑMutex).TryLock(), f.Ꮡup.of(up.ᏑRWMutex).TryLock(), a.of(foreignAbove.Ꮡplain).of(plain.ᏑMutex).TryLock(), a.of(foreignAbove.Ꮡup).of(up.ᏑRWMutex).TryLock());
}

} // end main_package
