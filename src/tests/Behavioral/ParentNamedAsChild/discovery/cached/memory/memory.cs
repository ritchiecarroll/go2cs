namespace go.ParentNamedAsChild.discovery.cached;

using errors = errors_package;

partial class memory_package {

public static error ErrMissing = errors.New("missing below");

partial struct Item {
    public @string Key, Value;
}

partial struct Store {
    internal map<@string, @string> items;
}

public static ж<Store> New() { return Ꮡ(new Store()); }

internal static void Put⁔(/*this*/ ref Store s, @string key, @string value) {
    if (s.items == nil) {
        s.items = new map<@string, @string>{};
    }

    s.items[key] = value;
}

internal static @string Get⁔(/*this*/ ref Store s, @string key) { return s.items[key]; }

internal static slice<Item> Items⁔(/*this*/ ref Store s) {
    slice<Item> items = default;

    foreach (var (k, v) in s.items) {
        items = append(items, new Item(Key: k, Value: v));
    }

    return items;
}

} // end memory_package
