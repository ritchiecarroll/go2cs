global using Lower = go.ParentNamedAsChild.discovery.cached.memory_package.Item;

namespace go.ParentNamedAsChild.discovery.cachedΔ;

using errors = errors_package;
using below = go.ParentNamedAsChild.discovery.cached.memory_package;
using go.ParentNamedAsChild.discovery.cached;
using memory = go.ParentNamedAsChild.discovery.cached.memory_package;
using ꓸꓸꓸItem = variadic<memory_package.Item>;

partial class memory_package {

public static error ErrMissing = errors.New("missing above");

partial struct Item {
    public @string Key, Value;
}

internal static @string Get⁔(/*this*/ Item i, @string key) {
    if (key == i.Key) {
        return i.Value;
    }

    return "";
}

partial struct Store {
    internal map<@string, @string> items;
}

public static ж<Store> New() { return Ꮡ(new Store(items: new map<@string, @string>{})); }

internal static void Put⁔(/*this*/ ref Store s, @string key, @string value) { s.items[key] = value; }

internal static @string Get⁔(/*this*/ ref Store s, @string key) { return s.items[key]; }

public static ж<below.Store> Below() {
    var s = below.New();
    s.Put("from above", "below, made above");

    return s;
}

public static slice<Item> Copy(ж<below.Store> Ꮡs) {
    ref var s = ref Ꮡs.DerefOrNull();

    slice<Item> items = default;

    foreach (var (_, i) in range(s.Items())) {
        items = append(items, new Item(Key: i.Key, Value: i.Value));
    }

    return items;
}

public static partial slice<T> Map<T>(Func<Item, T> f, params ꓸꓸꓸItem itemsʗp) {
    var items = itemsʗp.sslice();

    slice<T> @out = default;

    foreach (var (_, i) in range(items)) {
        @out = append(@out, f(i));
    }

    return @out;
}

} // end memory_package
