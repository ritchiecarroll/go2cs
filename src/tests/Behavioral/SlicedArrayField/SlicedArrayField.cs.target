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

    fmt.Println("named", p.sum, all["a"].sum, e[0].Value.Value);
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

    fmt.Println("unnamed", p.Value.sum, q.Value.sum, all["a"].Value.sum, n, st[0].Value.sum);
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

    fmt.Println("nested", p.Value.@in.sum, q.Value.sum, r.Value.rows, before.sum, w.p.Value.@in.sum);
}

internal partial struct deferred_type /*dyn*/ {
    internal digest sum;
}

internal static void deferred() {
    var p = @new<deferred_type>();

    var pʗ1 = p;
    func([GoFunc("deferred.func1")] () => { GoFrame ᒐ = default; try {
        defer(fill, pʗ1.Value.sum[..], ref ᒐ);
        fmt.Println("deferred", pʗ1.Value.sum == new digest(new byte[4].array()));
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } })();

    fmt.Println("deferred", p.Value.sum, p.Value.sum == new digest(new byte[]{1, 2, 3, 4}.array()));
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
    deferred();
    addressed();
}

} // end main_package
