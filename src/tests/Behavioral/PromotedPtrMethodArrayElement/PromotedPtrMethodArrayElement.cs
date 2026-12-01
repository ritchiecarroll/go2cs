namespace go;

using fmt = fmt_package;

partial class main_package {

partial struct counter {
    internal nint n;
}

internal static void inc(this ref counter c) { c.n++; }

partial struct mid {
    /*embed*/ internal counter counter;
}

partial struct top {
    /*embed*/ internal mid mid;
}

partial struct holder {
    internal array<mid> mids = new(2, () => new(nil));
    internal array<array<mid>> grid = new(2, () => new(2, () => new(nil)));
}

internal static readonly ж<array<mid>> ᏑgArr = new StaticBox<array<mid>>(new array<mid>(2, () => new(nil)));
internal static ref array<mid> gArr => ref ((StaticBox<array<mid>>)ᏑgArr).ValueSlot;

internal static void localArray() {
    array<mid> arr = new(2, () => new(nil));
    Ꮡarr.at<mid>(1).of(mid.Ꮡcounter).inc();
    fmt.Println("local array:", arr[0].n, arr[1].n);
}

internal static void rangeIndex() {
    array<mid> arr = new(3, () => new(nil));
    foreach (var i in range(len(arr))) {
        Ꮡarr.at<mid>(i).of(mid.Ꮡcounter).inc();
        Ꮡarr.at<mid>(i).of(mid.Ꮡcounter).inc();
    }
    fmt.Println("range index:", arr[0].n, arr[2].n);
}

internal static void structField() {
    holder h = new();
    Ꮡh.mids.at<mid>(1).of(mid.Ꮡcounter).inc();
    Ꮡh.grid[1].at<mid>(0).of(mid.Ꮡcounter).inc();
    fmt.Println("struct field:", h.mids[1].n, h.grid[1][0].n);
}

internal static nint valueParam(/*[2]*/ array<mid> p) {
    p = p.Clone();

    p[0].counter.inc();
    return p[0].n;
}

internal static nint valueRecv(this holder h) {
    h = h.ΔClone();

    Ꮡh.mids.at<mid>(0).of(mid.Ꮡcounter).inc();
    return h.mids[0].n;
}

internal static void closure() {
    holder h = new();
    nint k = 0;
    [GoFunc("closure.func1")] nint next() {
        k++;
        return k % 2;
    }
    var nextʗ1 = next;
    [GoFunc("closure.func2")] void f() {
        Ꮡh.grid[nextʗ1()].at<mid>(0).of(mid.Ꮡcounter).inc();
    }
    f();
    f();
    fmt.Println("closure:", h.grid[0][0].n, h.grid[1][0].n, k);
}

internal static void boxedRoot() {
    ref var arr = ref heap(new array<mid>(2, () => new(nil)), out var Ꮡarr);
    var p = Ꮡarr;
    Ꮡarr.at<mid>(1).of(mid.Ꮡcounter).inc();
    fmt.Println("boxed root:", p.Value[1].n);
}

internal static void boxedStructField() {
    ref var h = ref heap(new holder(), out var Ꮡh);
    var q = Ꮡh;
    Ꮡh.at(holder.Ꮡmids, 1).of(mid.Ꮡcounter).inc();
    Ꮡh.at(holder.Ꮡgrid, 0).at<mid>(1).of(mid.Ꮡcounter).inc();
    fmt.Println("boxed struct field:", q.mids[1].n, q.grid[0][1].n);
}

internal static void packageVar() {
    ᏑgArr.at<mid>(1).of(mid.Ꮡcounter).inc();
    fmt.Println("package var:", gArr[1].n);
}

internal static void twoHops() {
    array<top> arr = new(2, () => new(nil));
    Ꮡarr.at<top>(0).of(top.Ꮡcounter).inc();
    fmt.Println("two hops:", arr[0].n);
}

internal static void methodValue() {
    ref var arr = ref heap(new array<mid>(2, () => new(nil)), out var Ꮡarr);
    var f = Ꮡarr.at<mid>(1).inc;
    f();
    fmt.Println("method value:", arr[1].n);
}

internal static void sliceControl() {
    var s = new slice<mid>(2, () => new(nil));
    s[1].counter.inc();
    fmt.Println("slice control:", s[1].n);
}

internal static void main() {
    localArray();
    rangeIndex();
    structField();
    array<mid> p = new(2, () => new(nil));
    fmt.Println("value param:", valueParam(p), p[0].n);
    holder h = new();
    fmt.Println("value receiver:", h.valueRecv(), h.mids[0].n);
    closure();
    boxedRoot();
    boxedStructField();
    packageVar();
    twoHops();
    methodValue();
    sliceControl();
}

} // end main_package
