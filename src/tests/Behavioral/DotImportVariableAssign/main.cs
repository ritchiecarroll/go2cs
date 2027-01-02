namespace go;

using errors = errors_package;
using fmt = fmt_package;
using static DotImportVariableAssign.lib_package;
using DotImportVariableAssign;
using lib = DotImportVariableAssign.lib_package;
using ꓸꓸꓸresetAll_all = variadic<main_package.resetAll_all>;

partial class main_package {

internal static (nint, error) two() { return (40, errors.New("two")); }

internal static void all() { GoFrame ᒐ = default; try {
    Count = 5;
    var (ᴛ1, ᴛ2, ᴛ3, ᴛ4, ᴛ5, ᴛ6, ᴛ7, ᴛ8) = Show();
    fmt.Println(ᴛ1, ᴛ2, ᴛ3, ᴛ4, ᴛ5, ᴛ6, ᴛ7, ᴛ8);
    Count++;
    Count += 2;
    Names = append(Names, (@string)"a");
    Where = new Pt(X: 1, Y: 2);
    Where.X = 9;
    Tab["k"] = 1;
    Arr.Assign(array<nint>([1, 2, 3]));
    Arr[1] = 7;
    Hook = [GoFunc("all.func1")] @string () => "mine";
    var (ᴛ9, ᴛ10, ᴛ11, ᴛ12, ᴛ13, ᴛ14, ᴛ15, ᴛ16) = Show();
    fmt.Println(ᴛ9, ᴛ10, ᴛ11, ᴛ12, ᴛ13, ᴛ14, ᴛ15, ᴛ16);
    (Count, Err) = two();
    var (ᴛ17, ᴛ18, ᴛ19, ᴛ20, ᴛ21, ᴛ22, ᴛ23, ᴛ24) = Show();
    fmt.Println(ᴛ17, ᴛ18, ᴛ19, ᴛ20, ᴛ21, ᴛ22, ᴛ23, ᴛ24);
    (Count, Names) = (1, default);
    Ptr.Value = new Pt(X: 3, Y: 3);
    var (ᴛ25, ᴛ26, ᴛ27, ᴛ28, ᴛ29, ᴛ30, ᴛ31, ᴛ32) = Show();
    fmt.Println(ᴛ25, ᴛ26, ᴛ27, ᴛ28, ᴛ29, ᴛ30, ᴛ31, ᴛ32);
    foreach (var iᴛ1 in range(4)) {
        Count = iᴛ1;
    }
    foreach (var (_, vᴛ1) in range(slice<nint>([7, 8]))) {
        Count = vᴛ1;

    }
    for (Count = 0; Count < 3; Count++) {
    }
    var (ᴛ33, ᴛ34, ᴛ35, ᴛ36, ᴛ37, ᴛ38, ᴛ39, ᴛ40) = Show();
    fmt.Println(ᴛ33, ᴛ34, ᴛ35, ᴛ36, ᴛ37, ᴛ38, ᴛ39, ᴛ40);
    Count = 12; if (Count > 3) {
        var (ᴛ41, ᴛ42, ᴛ43, ᴛ44, ᴛ45, ᴛ46, ᴛ47, ᴛ48) = Show();
        fmt.Println(ᴛ41, ᴛ42, ᴛ43, ᴛ44, ᴛ45, ᴛ46, ᴛ47, ᴛ48);
    }
    func([GoFunc("all.func2")] () => {
        Count = 13;
    })();
    defer([GoFunc("all.func3")] () => {
        Err = default;
        var (ᴛ49, ᴛ50, ᴛ51, ᴛ52, ᴛ53, ᴛ54, ᴛ55, ᴛ56) = Show();
        fmt.Println(ᴛ49, ᴛ50, ᴛ51, ᴛ52, ᴛ53, ᴛ54, ᴛ55, ᴛ56);
    }, ref ᒐ);
    var c = new channel<nint>(1);
    c.ᐸꟷ(44);
    var cᴛ1 = c;
    switch (select(ᐸꟷ(cᴛ1, ꓸꓸꓸ))) {
    case 0 when cᴛ1.ꟷᐳ(out Count): {
        break;
    }}
    var (ᴛ57, ᴛ58, ᴛ59, ᴛ60, ᴛ61, ᴛ62, ᴛ63, ᴛ64) = Show();
    fmt.Println(ᴛ57, ᴛ58, ᴛ59, ᴛ60, ᴛ61, ᴛ62, ᴛ63, ᴛ64);
    (Count, Err) = (77, default);
    fmt.Println(Count, Err);
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static void local() {
    var Where = new Pt(X: 5, Y: 5);
    Where = new Pt(X: 6, Y: 6);
    fmt.Println(Where);
}

internal static partial void swap(/*[2]*/ array<lib.Pt> xs) {
    xs = xs.Clone();

    (Where, xs[0]) = (xs[0], Where);
    (Count, xs[1].X) = (xs[1].X, Count);
    fmt.Println(xs);
    [GoFunc("swap.func1")] void set(lib.Pt p) {
        Where = p;
    }
    set(new Pt(X: 8, Y: 8));
    Count = 3;
    switch (Count) {
    case 3: {
        (Names, var Arrᴛ1) = (slice<@string>(["z"]), array<nint>(3, [4]));
        Arr.Assign(Arrᴛ1);
        break;
    }}

    any any = (nint)21;
    bool ok = default;
    (Count, ok) = any._<nint>(ᐧ);
    fmt.Println(ok);
    (Count, ok) = Tab["k", ꟷ];
    fmt.Println(ok, Count);
    Count <<= 3;
    Count--;
    Err = fmt.Errorf("e %d"u8, Count);
    Reset = 6;
    Reset++;
}

internal static void store(ref nint p, nint n) { p = n; }

internal static partial void addresses() {
    var p = ᏑCount;
    p.Value = 41;
    var evalᴛ1 = p == ᏑCount;
    var evalᴛ2 = CountAddress();
    fmt.Println(Count, evalᴛ1, p == evalᴛ2);
    store(ref Count, p.Value + 1);
    store(ref Reset, 11);
    var names = ᏑNames;
    names.ValueSlot = append(names.ValueSlot, (@string)"by", (@string)"address");
    var where = ᏑWhere;
    where.X = 6;
    store(ref Where.Y, 60);
    store(ref Arr[1], 61);
    var view = Arr[..];
    view[2] = 62;
    store(ref Route.To.X, 63);
    store(ref Cells[1].Y, 64);
    ᏑGuard.Lock();
    var (ᴛ65, ᴛ66, ᴛ67, ᴛ68, ᴛ69, ᴛ70, ᴛ71, ᴛ72) = ShowAddressed();
    fmt.Println(ᴛ65, ᴛ66, ᴛ67, ᴛ68, ᴛ69, ᴛ70, ᴛ71, ᴛ72);
    ᏑGuard.Unlock();
    Where.Reset();
    var reset = ᏑCells.at<lib.Pt>(1).Reset;
    Route.From.Y = 65;
    func([GoFunc("addresses.func1")] () => { GoFrame ᒐ = default; try {
        defer(ᏑRoute.ᏑTo.Reset, ref ᒐ);
        store(ref (ᏑCount).DerefOrNull(), 43);
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } })();
    var (ᴛ73, ᴛ74, ᴛ75, ᴛ76, ᴛ77, ᴛ78, ᴛ79, ᴛ80) = ShowAddressed();
    fmt.Println(ᴛ73, ᴛ74, ᴛ75, ᴛ76, ᴛ77, ᴛ78, ᴛ79, ᴛ80);
    reset();
    foreach (var (i, n) in range(ᏑArr.Value)) {
        Arr[2] = 70 + i;
        fmt.Print(n, " ");
    }
    resetAll(new lib_PtжresetAll_all(ᏑRoute.ᏑFrom), new lib_PtжresetAll_all(ᏑWhere));
    var (ᴛ81, ᴛ82, ᴛ83, ᴛ84, ᴛ85, ᴛ86, ᴛ87, ᴛ88) = ShowAddressed();
    fmt.Println(ᴛ81, ᴛ82, ᴛ83, ᴛ84, ᴛ85, ᴛ86, ᴛ87, ᴛ88);
}

internal partial interface resetAll_all /*dyn*/ {
    void Reset();
}

internal static partial void resetAll(params ꓸꓸꓸresetAll_all allʗp) {
    var all = allʗp.sslice();

    foreach (var (_, r) in range(all)) {
        r.Reset();
    }
}

internal static void main() {
    local();
    swap(array<lib.Pt>([new(X: 1, Y: 2), new(X: 3, Y: 4)]));
    var (ᴛ89, ᴛ90, ᴛ91, ᴛ92, ᴛ93, ᴛ94, ᴛ95, ᴛ96) = Show();
    fmt.Println(ᴛ89, ᴛ90, ᴛ91, ᴛ92, ᴛ93, ᴛ94, ᴛ95, ᴛ96);
    all();
    var (ᴛ97, ᴛ98, ᴛ99, ᴛ100, ᴛ101, ᴛ102, ᴛ103, ᴛ104) = Show();
    fmt.Println(ᴛ97, ᴛ98, ᴛ99, ᴛ100, ᴛ101, ᴛ102, ᴛ103, ᴛ104);
    addresses();
}

} // end main_package
