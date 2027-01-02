namespace go;

using fmt = fmt_package;

partial class main_package {

partial struct grid /*[2]nint*/;
partial struct board {
    internal grid cells;
}
partial struct table {
    internal @string name;
    internal board top;
}

internal static nint M(this grid g) {
    g = g.Clone();

    return g[0] * 10 + g[1];
}

internal static nint M(this board b) {
    b = b.ΔClone();

    return b.cells.M();
}

internal static nint M(this table t) {
    t = t.ΔClone();

    return t.top.M();
}

internal partial struct copies_held /*dyn*/ {
    internal any x;
    internal measured m;
}

internal static partial void copies() {
    var grids = GoReflect.WithElemDims(new grid[]{new nint[]{1, 2}.array(), new nint[]{3, 4}.array()}.slice(), 2);
    var (_, g) = ofSlice<grid, measuredΔshapeOf<grid>>(grids);
    var (h, a, e, n) = (ofCore<slice<grid>, grid, measuredΔshapeOf<grid>>(grids), ofAny(grids), ofCoreAny<slice<grid>, grid>(grids), ofElement(grids)[1]);

    var boards = slice<board>([new(new grid(new nint[]{1, 2}.array()))]);
    var tables = slice<table>([new("t", new board(new grid(new nint[]{5, 6}.array())))]);
    var unnamed = GoReflect.WithElemDims(new array<nint>[]{array<nint>([7, 8])}.slice(), 2);
    var nested = new array<grid>[]{new grid[]{new nint[]{1, 2}.array(), new nint[]{3, 4}.array()}.array()}.array();
    var byGrid = GoReflect.WithMapKeyDims(new map<grid, board>{[new nint[]{1, 2}.array()] = new(new grid(new nint[]{3, 4}.array()))}, 2);
    var pointed = Ꮡ(new grid[]{new nint[]{1, 2}.array()}.array());

    any x = default, y = default, z = default, u = default, w = default, p = default, mk = default, mv = default;
    measured m = default;
    foreach (var (_, vᴛ1) in range(grids)) {
        x = vᴛ1.Clone();

    }
    foreach (var (_, vᴛ2) in range(grids)) {
        m = vᴛ2.Clone();

    }
    foreach (var (_, vᴛ3) in range(boards)) {
        y = vᴛ3.ΔClone();

    }
    foreach (var (_, vᴛ4) in range(tables)) {
        z = vᴛ4.ΔClone();

    }
    foreach (var (_, vᴛ5) in range(unnamed)) {
        u = vᴛ5.Clone();

    }
    foreach (var (_, vᴛ6) in range(nested.ΔRangeSnapshot())) {
        w = vᴛ6.Clone();

    }
    foreach (var (_, vᴛ7) in range(pointed.Value)) {
        p = vᴛ7.Clone();

    }
    foreach (var (kᴛ1, vᴛ8) in byGrid) {
        mk = kᴛ1.Clone();
        mv = vᴛ8.ΔClone();

    }

    copies_held held = default;
    var (slots, named, q) = (new slice<any>(1), new map<@string, measured>{}, @new<any>());
    foreach (var (_, vᴛ9) in range(grids)) {
        held.x = vᴛ9.Clone();

    }
    foreach (var (_, vᴛ10) in range(tables)) {
        held.m = vᴛ10.ΔClone();

    }
    foreach (var (_, vᴛ11) in range(boards)) {
        slots[0] = vᴛ11.ΔClone();

    }
    foreach (var (_, vᴛ12) in range(grids)) {
        named["k"] = vᴛ12.Clone();

    }
    foreach (var (_, vᴛ13) in range(grids)) {
        q.ValueSlot = vᴛ13.Clone();

    }

    nint inside = 0;
    for ((nint iΔ1, var xΔ1) = (0, (any)default); iΔ1 < 1; iΔ1++) {
        foreach (var (iᴛ1, vᴛ14) in range(grids)) {
            iΔ1 = iᴛ1;
            xΔ1 = vᴛ14.Clone();

            grids[iΔ1][0] += 50;
            inside += xΔ1._<grid>()[0];
        }
    }

    (grids[1][1], boards[0].cells[0], tables[0].top.cells[1]) = (80, 90, 70);
    (unnamed[0][0], nested[0][1][0], pointed.Value[0][1]) = (90, 90, 90);
    fmt.Println("generic", g.M(), h.M(), a, e, n.M());
    fmt.Println("plain", x, m.M(), y, z, u, w, p, mk, mv);
    fmt.Println("targets", held.x, held.m.M(), slots, named["k"].M(), q.ValueSlot);
    fmt.Println("inside", inside, grids);

    var all = new slice<any>(2);
    nint i = 0;
    foreach (var (iᴛ2, vᴛ15) in range(grids)) {
        all[i] = vᴛ15.Clone();
        i = iᴛ2;

    }
    grids[0][0] = 0;
    fmt.Println("elements", all);
}

} // end main_package
