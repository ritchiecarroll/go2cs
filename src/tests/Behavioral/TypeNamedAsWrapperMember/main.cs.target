namespace go;

using fmt = fmt_package;
using reflect = reflect_package;

partial class main_package {

partial struct grid /*[4]nint*/;

partial struct view /*grid*/;

internal static void set(this ref view v, nint i, nint n) { v.Value[i] = n; }
internal static nint /*n*/ sum(this view v) {
    nint n = default;
    v = v.Clone();

    foreach (var (_, x) in range(v.ΔRangeSnapshot())) {
        n += x;
    }
    return n;
}

partial struct materializeValue /*[3]@string*/;

internal static void set(this ref materializeValue m, nint i, @string s) { m.Value[i] = s; }

partial struct Δm_value /*[]nint*/;

internal static void add⁔(/*this*/ ref Δm_value m, nint n) { m = append(m, n); }
internal static nint len⁔(/*this*/ Δm_value m) { return len(m); }

partial struct holder {
    internal view view;
    internal Δm_value Δm_value;
    internal materializeValue names;
}

internal static partial void main() {
    view v = default;
    v.set(1, 7);
    var w = v.Clone();
    w[2] = 5;
    var evalᴛ1 = v.sum();
    var evalᴛ2 = w.sum();
    fmt.Println(v.Clone(), w.Clone(), evalᴛ1, evalᴛ2, len(w), w[1..3], ((grid)w).Clone(), v == w);
    var evalᴛ3 = reflect.TypeOf(v.Clone());
    var evalᴛ4 = evalᴛ3.Name();
    fmt.Printf("%T %v\n"u8, v.Clone(), evalᴛ4);

    materializeValue m = default;
    m.set(0, "a");
    var n = m.Clone();
    n.set(1, "b");
    fmt.Printf("%T %q %q\n"u8, m, m, n[..2]);

    Δm_value s = default;
    s.add(3);
    s.add(4);
    var evalᴛ5 = s.len();
    var evalᴛ6 = ((slice<nint>)s)[1..];
    var evalᴛ7 = reflect.TypeOf(s);
    var evalᴛ8 = evalᴛ7.Name();
    fmt.Printf("%T %v %d %v %s\n"u8, s, s, evalᴛ5, evalᴛ6, evalᴛ8);

    ref var h = ref heap<holder>(new holder(v.Clone(), s, n.Clone()), out var Ꮡh);
    h.view.set(0, 9);
    h.Δm_value.add(5);
    h.names.set(2, "c");
    fmt.Printf("%+v\n"u8, h);
    var evalᴛ9 = len(s);
    var evalᴛ10 = reflect.TypeOf(h.ΔClone());
    var evalᴛ11 = evalᴛ10.Field(1);
    fmt.Println(v.Clone(), evalᴛ9, n.Clone(), evalᴛ11.Name);

    var (Δm_value, view) = (h.Δm_value, Ꮡh.Ꮡview);
    view.set(3, 8);
    fmt.Println(Δm_value, view.Value, h.view);
}

} // end main_package
