namespace go.github.com.lib.pq.@internal;

using sync = sync_package;
using time = time_package;

partial class pqtime_package {

partial struct locationCache {
    internal map<nint, ж<time.Location>> cache;
    internal sync.Mutex @lock;
}

internal static ж<locationCache> globalLocationCache = Ꮡ(new locationCache(cache: new map<nint, ж<time.Location>>()));

public static void Reset() {
    globalLocationCache = Ꮡ(new locationCache(cache: new map<nint, ж<time.Location>>()));
}

internal static ж<time.Location> getLocation⁔(/*this*/ ж<locationCache> Ꮡc, nint offset) { GoFrame ᒐ = default; bool ᒐd1 = false; try {
    ref var c = ref Ꮡc.DerefOrNull();

    c.@lock.Lock();
    /* defer c.lock.Unlock() */ ᒐd1 = true;
    var (l, ok) = c.cache[offset, ꟷ];
    if (!ok) {
        l = time.FixedZone("", offset);
        c.cache[offset] = l;
    }
    return l;
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); return default; } finally { if (ᒐd1) Ꮡc.DerefOrNull().@lock.Unlock(); ᒐ.Run(); } }

} // end pqtime_package
