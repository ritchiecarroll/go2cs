namespace go;

using fmt = fmt_package;
using lfmt = WitnessForeignConstraintAppend.fmt_package;
using keys = WitnessForeignConstraintAppend.keys_package;
using WitnessForeignConstraintAppend;

partial class main_package {

partial struct named /*@string*/;

internal static @string String(this named n) { return lfmt.Label((@string)n); }

internal static partial slice<T> mergeUnique<T, TΔKeyed>(slice<T> merged, ref slice<T> batch, map<keys.Key, bool> seen)
    where TΔKeyed : struct, keysꓸKeyedΔshape<T>
{
    foreach (var (_, vᴛ1) in range(batch)) {
        var item = vᴛ1.ΔCopy();

        if (!seen[TΔKeyed.Of(item)]) {
            seen[TΔKeyed.Of(item)] = true;
            merged = append(merged, item.ΔCopy());
        }
    }
    return merged;
}

internal static slice<ж<keys.Link>> links() {
    var seen = new map<keys.Key, bool>{};
    slice<ж<keys.Link>> merged = default;
    foreach (var (_, vᴛ1) in range(slice<slice<ж<keys.Link>>>([[Ꮡ(new keys.Link("a")), Ꮡ(new keys.Link("b"))], [Ꮡ(new keys.Link("a")), Ꮡ(new keys.Link("c"))]]))) {
        ref var batch = ref heap<slice<ж<keys.Link>>>(out var Ꮡbatch);
        batch = vᴛ1;

        merged = mergeUnique<ж<keys.Link>, keysꓸLinkжkeysꓸKeyedΔshape>(merged, ref batch, seen);
    }
    return merged;
}

internal static slice<keys.Key> names() {
    var seen = new map<keys.Key, bool>{};
    slice<keys.Key> merged = default;
    foreach (var (_, vᴛ1) in range(slice<slice<keys.Key>>([[new("x"), new("y")], [new("y"), new("z")]]))) {
        ref var batch = ref heap<slice<keys.Key>>(out var Ꮡbatch);
        batch = vᴛ1;

        merged = mergeUnique<keys.Key, keysꓸKeyᴠkeysꓸKeyedΔshape>(merged, ref batch, seen);
    }
    return merged;
}

internal static partial void main() {
    var l = links();
    fmt.Println(len(l), l[0].Target, l[1].Target, l[2].Target);

    var spare = new slice<ж<keys.Link>>(0, 4);
    ref var batch = ref heap<slice<ж<keys.Link>>>(slice<ж<keys.Link>>([Ꮡ(new keys.Link("q"))]), out var Ꮡbatch);
    var grown = mergeUnique<ж<keys.Link>, keysꓸLinkжkeysꓸKeyedΔshape>(spare, ref batch, new map<keys.Key, bool>{});
    fmt.Println(len(spare), len(grown), spare[..1][0].Target);

    fmt.Println(names());

    fmt.Stringer s = ((named)(@string)"w");
    fmt.Println(s.String());
}

} // end main_package
