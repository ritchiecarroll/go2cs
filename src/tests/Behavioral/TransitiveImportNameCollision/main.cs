namespace go;

using fmt = fmt_package;
using atomic = TransitiveImportNameCollision.forked.atomic_package;
using os = TransitiveImportNameCollision.forked.os_package;
using reflect = TransitiveImportNameCollision.forked.reflect_package;
using wrap = TransitiveImportNameCollision.wrap_package;
using TransitiveImportNameCollision;
using TransitiveImportNameCollision.forked;
using fs = io.fs_package;

partial class main_package {

internal static void main() {
    var e = new reflect.Equalities(new map<global::go.reflect_package.Type, global::go.reflect_package.Value>{});
    fmt.Println("plain:", e.Add((nint)1).Add((@string)"s").Add((nint)2).Len());

    var s = new atomic.Slots(new map<@string, ж<global::go.sync.atomic_package.Pointer<nint>>>{});
    fmt.Println("generic:", s.Set("a", 7).Get("a"), s.Get("b"));

    var m = new os.Modes(new map<@string, fs.FileMode>{["d"] = os.Dir(), ["f"] = 420});
    fmt.Println("alias control:", m.Dirs());

    var q = new reflect.Eqs(new map<global::go.TransitiveImportNameCollision.inner.reflect_package.ΔEquals, nint>{[1] = 2});
    fmt.Println("reserved member:", q.Sum());

    var g = new reflect.Gts(new map<nint, global::go.TransitiveImportNameCollision.inner.reflect_package.ΔGetType<nint>>{});
    fmt.Println("reserved generic member:", g.Put(1, 3).Put(2, 4).Sum());

    importedControl();
    dotControl();

    wrap.Both();
    wrap.One();
    wrap.Sibling();
    wrap.Hidden();
    wrap.Mixed();
}

} // end main_package
