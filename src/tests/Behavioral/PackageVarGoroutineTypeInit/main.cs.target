namespace go;

using fmt = fmt_package;
using sort = sort_package;
using Δsync = sync_package;

partial class main_package {

partial struct entry {
    internal @string key;
    internal nint value;
}

internal static map<@string, nint> table;
internal static void initᴛtable() { table = load(["a", "bb", "ccc"]); }

internal static partial map<@string, nint> load(slice<@string> keys) {
    ref var wg = ref heap(new Δsync.WaitGroup(), out var Ꮡwg);
    var results = new channel<entry>(len(keys));
    foreach (var (_, k) in range(keys)) {
        Ꮡwg.Add(1);
        var resultsʗ1 = results;
        goǃ([GoFunc("load.func1")] () => {
            GoFrame ᒐ = default;
            try {
                defer(Ꮡwg.Done, ref ᒐ);
                resultsʗ1.ᐸꟷ(new entry(key: k, value: len(k) * 10));
            }
            catch (Exception ᒐex) when (GoFrame.IsPanic(ᒐex, out PanicException? ᒐp)) { GoFrame.Capture(ᒐp); }
            finally { ᒐ.Run(); }
        });
    }
    Ꮡwg.Wait();
    close(results);
    var m = new map<@string, nint>{};
    foreach (var e in results) {
        m[e.key] = e.value;
    }
    fmt.Println("init var table", len(m));
    return m;
}

internal static void main() {
    var keys = new slice<@string>(0, len(table));
    foreach (var (k, _) in table) {
        keys = append(keys, k);
    }
    sort.Strings(keys);
    foreach (var (_, k) in range(keys)) {
        fmt.Println(k, table[k]);
    }
}

} // end main_package
