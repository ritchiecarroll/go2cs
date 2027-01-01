namespace go;

using fmt = fmt_package;

partial class main_package {

public partial struct item {
    internal @string name;
    internal nint rank;
}

public delegate bool By(ж<item> a, ж<item> b);

public static void Sort(this By by, slice<item> items) {
    var s = Ꮡ(new sorter(items: items, by: (by is {} fnᴛ1 ? new Func<ж<item>, ж<item>, bool>(fnᴛ1) : null)));
    s.run();
}

partial struct sorter {
    internal slice<item> items;
    internal Func<ж<item>, ж<item>, bool> by;
}

internal static partial void run(this ref sorter s) {
    nint n = len(s.items);
    for (nint i = 0; i < n; i++) {
        for (nint j = i + 1; j < n; j++) {
            if (s.by(Ꮡ(s.items, j), Ꮡ(s.items, i))) {
                (s.items[i], s.items[j]) = (s.items[j], s.items[i]);
            }
        }
    }
}

internal static bool byName(ж<item> Ꮡa, ж<item> Ꮡb) {
    ref var a = ref Ꮡa.DerefOrNull();
    ref var b = ref Ꮡb.DerefOrNull();

    return a.name < b.name;
}

partial struct comparer {
    internal Func<ж<item>, ж<item>, bool> cmp;
}

internal static partial void main() {
    var items = slice<item>([new("delta", 4), new("alpha", 1), new("charlie", 3), new("bravo", 2)]);

    new By([GoFunc("main.func1")] (ж<item> a, ж<item> b) => a.rank < b.rank).Sort(items);

    foreach (var (_, it) in range(items)) {
        fmt.Println(it.name, it.rank);
    }

    var c = new comparer(cmp: byName);
    fmt.Println(c.cmp(Ꮡ(items, 0), Ꮡ(items, 1)));
}

} // end main_package
