namespace go;

using fmt = fmt_package;
using lib = ForeignPairStructConversion.lib_package;
using other = ForeignPairStructConversion.other_package;
using ForeignPairStructConversion;

partial class main_package {

internal static partial @string table(lib.Table t) {
    t = t.ΔClone();

    return fmt.Sprint(t.In, t.Make(1), t.Map, (~t.Ptr).A, t.List, t.Arr.Clone(), t.N);
}

internal static ForeignPairStructConversion.lib_package.Rowsᴛ1 rows(lib.Table t) {
    t = t.ΔClone();

    return libꓸRowsᴛ1(t).ΔClone();
}

internal static void changed(lib.Record r) {
    r = r.ΔClone();

    r.Arr[0].A = 99;
    r.N = 98;
    fmt.Println("changed:", r.Arr, r.N);
}

internal static void written() {
    var p = new lib.Pair(N: array<nint>([1, 2]));
    var q = libꓸPairsᴛ1(p).ΔClone();
    q.In.A = 3;
    q.N[0] = 4;
    fmt.Println("written out:", p, q, libꓸPair(q) == p);

    lib.Pairs.AssignFrom(libꓸPairsᴛ1(lib.NewPair().Value));
    var n = libꓸPairsᴛ1(lib.NewPair().Value).N.Clone();
    n[1] = 7;
    fmt.Println("a call:", lib.Pairs, n);

    any a = libꓸPairsᴛ1(p).ΔClone();
    var (_, named) = a._<lib.Pair>(ᐧ);
    var (_, unnamed) = a._<ForeignPairStructConversion.lib_package.Pairsᴛ1>(ᐧ);
    fmt.Println("type:", named, unnamed);
}

internal static void nested() {
    var t = libꓸTable(lib.Rows).ΔClone();
    t.In.A = 10;
    t.Arr[0].A = 11;
    t.List[0].A = 12;
    t.Ptr.Value.A = 13;
    fmt.Println("from no name:", table(t), lib.Rows.In, lib.Rows.Arr.Clone(), lib.Rows.List, (~lib.Rows.Ptr).A);

    var v = lib.Rows.ΔClone();
    v.AssignFrom(libꓸRowsᴛ1(t));
    v.N++;
    fmt.Println("assigned:", table(libꓸTable(v)), t.N);

    var r = libꓸRecord(t).ΔClone();
    r.Arr[1].A = 20;
    fmt.Println("two files:", table(libꓸTable(r)), t.Arr.Clone());
    lib.Rows.AssignFrom(libꓸRowsᴛ1(r));
    fmt.Println("to a package variable:", table(libꓸTable(lib.Rows)));

    var b = rows(t);
    b.In.A = 30;
    fmt.Println("result:", b.In, t.In, b.N);

    var d = (lib.Defined)t;
    d.N = 40;
    fmt.Println("defined over it:", libꓸRecord((lib.Table)d).N);

    changed(libꓸRecord(t));
    changed(libꓸRecord(lib.Rows));
    fmt.Println("kept:", t.Arr, t.N, lib.Rows.Arr);

    var h = new lib.Holder(N: 4);
    h.In.A = 3;
    var p = otherꓸPart(h);
    p.In.B = 6;
    fmt.Println("two packages:", h.In, p.In, p.N, other.Sum(h), other.Sum(libꓸHolder(p)), libꓸHolder(p) == h);

    var w = new other.Watch(Done: new channel<EmptyStruct>(1), Set: new map<@string, EmptyStruct>{["x"] = new()}, N: array<nint>([1, 2]));
    var s = libꓸSignals(w).ΔClone();
    s.N[0] = 3;
    s.Done.ᐸꟷ(new EmptyStruct());
    s.Set["y"] = new EmptyStruct();
    fmt.Println("the empty struct:", len(w.Done), len(w.Set), w.N, otherꓸWatch(s).N);

    written();

    any a = t.ΔClone();
    var (_, isTable) = a._<lib.Table>(ᐧ);
    var (_, isRecord) = a._<lib.Record>(ᐧ);
    fmt.Println("types:", isTable, isRecord);
}

} // end main_package
