namespace go;

using static DotImportNameCollision.a.keys_package;
using door = DotImportNameCollision.c.door_package;
using DotImportNameCollision.a;
using DotImportNameCollision.b;
using DotImportNameCollision.c;
using keys = DotImportNameCollision.a.keys_package;

partial class main_package {

internal static map<@string, ж<keys.Key>> names = new map<@string, ж<keys.Key>>{};

internal static partial (@string, nint, keys.Count) opened(Func<ж<keys.Key>, @string> named, params variadic<keys.Count> countsʗp) {
    var counts = countsʗp.sslice();

    var k = NewKey("reached");
    var evalᴛ1 = k.Name();
    names[evalᴛ1] = k;
    var other = door.Open(9);
    keys.Count total = default;
    foreach (var (_, c) in range(counts)) {
        total += c;
    }
    return (named(names["reached"]), other.ID(), total);
}

} // end main_package
