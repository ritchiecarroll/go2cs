global using state = go.main_package.stateᴛ1;

namespace go;

using fmt = fmt_package;

partial class main_package {

public partial struct digest /*[4]byte*/;

partial struct blocks /*[2]digest*/;

partial struct block {
    internal nint n;
    internal digest sum;
}

partial struct row /*[2]block*/;

partial struct entry {
    public digest Value;
}

partial struct stateᴛ1 /*dyn*/ {
    internal nint n;
    internal digest sum;
}

partial struct box<T> {
    internal ж<T> p;
}

internal static void fill(slice<byte> b) {
    foreach (var i in range(len(b))) {
        b[i] = (byte)(i + 1);
    }
}

internal static ж<T> same<T>(ж<T> p) { return p; }

internal static void mark(this ref digest d) { d.Value[3] = 9; }

internal static void named() {
    var p = @new<block>();
    fill(p.sum[..]);

    var all = new map<@string, ж<block>>{["a"] = Ꮡ(new block())};
    fill(all["a"].sum[1..]);

    var e = slice<ж<entry>>([Ꮡ(new entry())]);
    fill(e[0].Value.Value[..2]);
    copy(e[0].Value.Value[2..], "ab"u8);

    fmt.Println("named", p.sum, all["a"].sum, (~e[0]).Value);
}

internal partial struct unnamed_q /*dyn*/ {
    internal digest sum;
}

internal static void unnamed() {
    var p = @new<stateᴛ1>();
    fill(p.Value.sum[..]);

    var q = Ꮡ(new unnamed_q());
    var s = q.Value.sum[..];
    fill(s);
    s[0] = 7;

    var all = new map<@string, ж<unnamed_q>>{["a"] = Ꮡ(new unnamed_q())};
    nint n = copy(all["a"].Value.sum[1..3], "go"u8);
    _ = append(all["a"].Value.sum[..0], (byte)5);

    var st = new slice<ж<state>>(1);
    st[0] = @new<state>();
    fill(same(st[0]).Value.sum[..]);

    fmt.Println("unnamed", (~p).sum, (~q).sum, (~all["a"]).sum, n, (~st[0]).sum);
}

internal partial struct nested_p /*dyn*/ {
    internal block @in;
}

internal partial struct nested_q /*dyn*/ {
    /*embed*/ internal block block;
}

internal partial struct nested_r /*dyn*/ {
    internal blocks rows;
}

internal partial struct nested_type /*dyn*/ {
    internal state @in;
}

internal static void nested() {
    var p = Ꮡ(new nested_p());
    fill(p.Value.@in.sum[..]);

    var q = Ꮡ(new nested_q());
    fill(q.Value.sum[..3]);
    q.of(nested_q.Ꮡsum).mark();

    var r = Ꮡ(new nested_r());
    fill(r.Value.rows[1][..]);
    r.Value.rows[0][2] = 8;

    var w = new box<nested_type>(@new<nested_type>());
    fill(w.p.Value.@in.sum[..]);
    var before = w.p.Value.@in.ΔClone();
    fill(w.p.Value.@in.sum[2..]);

    fmt.Println("nested", (~p).@in.sum, (~q).sum, (~r).rows, before.sum, (~w.p).@in.sum);
}

internal partial struct stored_p /*dyn*/ {
    internal blocks rows;
}

internal partial struct stored_q /*dyn*/ {
    internal row cells;
}

internal static partial void stored() {
    var p = Ꮡ(new stored_p());
    p.Value.rows[1][2] = 8;

    var q = Ꮡ(new stored_q());
    q.Value.cells[1].n = 3;
    q.Value.cells[0].sum[1]++;

    var r = Ꮡ(new stored_p());
    var x = r.of(stored_p.Ꮡrows).at<digest>(0).at<byte>(3);
    x.Value = 7;

    var all = new map<nint, ж<stored_p>>{[1] = Ꮡ(new stored_p())};
    all[1].Value.rows[0][0] += 6;
    foreach (var iᴛ1 in range<byte>(3)) {
        all[1].Value.rows[1][1] = iᴛ1;
    }

    var t = Ꮡ(new stored_p());
    t.Value.rows[1].mark();
    var u = Ꮡ(new stored_p());
    var mark = u.of(stored_p.Ꮡrows).at<digest>(0).mark;
    mark();

    fmt.Println("stored", (~p).rows, (~q).cells, (~r).rows, (~all[1]).rows, (~t).rows, (~u).rows);
}

internal partial struct deferred_type /*dyn*/ {
    internal digest sum;
}

internal static void deferred() {
    var p = @new<deferred_type>();

    var pʗ1 = p;
    func([GoFunc("deferred.func1")] () => { GoFrame ᒐ = default; try {
        defer(fill, pʗ1.Value.sum[..], ref ᒐ);
        fmt.Println("deferred", (~pʗ1).sum == new digest(new byte[4].array()));
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } })();

    fmt.Println("deferred", (~p).sum, (~p).sum == new digest(new byte[]{1, 2, 3, 4}.array()));
}

internal static void addressed() {
    var p = @new<nested_type>();
    var sum = same(p).of(nested_type.Ꮡin).of(stateᴛ1.Ꮡsum);
    sum.Value[1] = 6;
    var n = same(p).of(nested_type.Ꮡin).of(stateᴛ1.Ꮡn);
    n.Value = 5;
    (same(p).Value).@in.sum.mark();

    var p2 = @new<nested_type>();
    var p2ʗ1 = p2;
    func([GoFunc("addressed.func1")] () => {
        var sumΔ1 = same(p2ʗ1).of(nested_type.Ꮡin).of(stateᴛ1.Ꮡsum);
        sumΔ1.Value[2] = 8;
        var nΔ1 = same(p2ʗ1).of(nested_type.Ꮡin).of(stateᴛ1.Ꮡn);
        nΔ1.Value = 3;
    })();

    var all = new map<nint, ж<nested_type>>{[1] = p};
    fill(((all[1].of(nested_type.Ꮡin).of(stateᴛ1.Ꮡsum))).Value[..1]);

    fmt.Println("addressed", p.Value, p2.Value, sum == p.of(nested_type.Ꮡin).of(stateᴛ1.Ꮡsum));
}

internal static void main() {
    named();
    unnamed();
    nested();
    stored();
    deferred();
    addressed();
}

} // end main_package
