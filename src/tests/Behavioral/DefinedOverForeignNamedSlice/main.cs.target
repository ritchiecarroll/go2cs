namespace go;

using fmt = fmt_package;
using sort = sort_package;
using lib = DefinedOverForeignNamedSlice.lib_package;
using DefinedOverForeignNamedSlice;

partial class main_package {

partial struct entrySort /*global::go.DefinedOverForeignNamedSlice.lib_package.Set*/;

internal static nint Len(this entrySort fe) { return len(fe); }
internal static void Swap(this entrySort fe, nint i, nint j) { (fe[i], fe[j]) = (fe[j], fe[i]); }
internal static bool Less(this entrySort fe, nint i, nint j) { return fe[i].N < fe[j].N; }

partial struct entryView /*entrySort*/;

internal static void main() {
    var s = new lib.Set(new lib.Entry[]{new(K: "c", N: 3), new(K: "a", N: 1), new(K: "b", N: 2)}.slice());

    sort.Sort((entrySort)s);
    fmt.Println(s, s.Total());

    var fe = (entrySort)s;
    var tail = fe[1..];
    foreach (var (i, e) in range<lib.Entry>(tail)) {
        fmt.Println(i, e.K, e.N);
    }
    fmt.Println(len(tail), cap(tail), ((lib.Set)tail).Total());

    var m = new entrySort(1, 4);
    m[0] = new lib.Entry(K: "z", N: 26);
    m = append(m, fe[0]);
    var v = (entryView)m;
    var evalᴛ1 = len(v);
    var evalᴛ2 = ((lib.Set)((entrySort)v)).Total();
    fmt.Println(evalᴛ1, v[0].K, v[1].K, evalᴛ2);
}

} // end main_package
