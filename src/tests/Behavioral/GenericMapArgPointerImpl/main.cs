namespace go;

using fmt = fmt_package;

partial class main_package {

partial interface Field {
    bool IsPresent();
    @string Describe();
}

partial struct Expected<T> {
    public T Value;
    public bool Valid;
}

public static bool IsPresent<T>(this ref Expected<T> e) { return e.Valid; }

public static @string Describe<T>(this ref Expected<T> e) { return fmt.Sprintf("%v"u8, (e.Value.ΔCopy()).OrTypedNilOf()); }

partial struct Pair<K, V> {
    public K Key;
    public V Val;
}

public static bool IsPresent<K, V>(this ref Pair<K, V> p) { return true; }

public static @string Describe<K, V>(this ref Pair<K, V> p) { return fmt.Sprintf("%v=%v"u8, (p.Key.ΔCopy()).OrTypedNilOf(), (p.Val.ΔCopy()).OrTypedNilOf()); }

partial struct Fields {
    public Expected<@string> Name;
    public Expected<map<@string, @string>> Imports;
    public Pair<map<@string, nint>, map<nint, @string>> Mapping;
}

partial struct Snapshot {
    internal ж<Expected<map<@string, @string>>> watched;
    internal ж<Expected<@string>> named;
}

internal static partial void main() {
    ref var f = ref heap<Fields>(new Fields(), out var Ꮡf);
    f.Name = new Expected<@string>(Value: "pkg", Valid: true);
    f.Imports = new Expected<map<@string, @string>>(Value: new map<@string, @string>{["a"] = "b"}, Valid: true);
    f.Mapping = new Pair<map<@string, nint>, map<nint, @string>>(Key: new map<@string, nint>{["one"] = 1}, Val: new map<nint, @string>{[2] = "two"});

    var fields = slice<Field>([new ExpectedжField<@string>(Ꮡf.ᏑName), new ExpectedжField<map<@string, @string>>(Ꮡf.ᏑImports), new PairжField<map<@string, nint>, map<nint, @string>>(Ꮡf.ᏑMapping)]);

    foreach (var (i, x) in range(fields)) {
        fmt.Println(i, x.IsPresent(), x.Describe());
    }

    Func<ж<Expected<map<@string, @string>>>, nint> count = [GoFunc("main.func1")] (ж<Expected<map<@string, @string>>> e) => len((~e).Value);
    Func<Expected<map<@string, @string>>> make1 = [GoFunc("main.func2")] () => new Expected<map<@string, @string>>(Value: new map<@string, @string>{["x"] = "y", ["z"] = "w"}, Valid: true);

    fmt.Println(count(Ꮡf.ᏑImports), len(make1().Value));

    var s = new Snapshot(watched: Ꮡf.ᏑImports, named: Ꮡf.ᏑName);
    ж<Expected<map<@string, @string>>> local = s.watched;
    local.Value.Value["c"] = "d";
    var evalᴛ1 = len(f.Imports.Value);
    var evalᴛ2 = local.IsPresent();
    fmt.Println(evalᴛ1, (~s.named).Value, evalᴛ2);
}

} // end main_package
