namespace go;

using errors = errors_package;
using fmt = fmt_package;

partial class main_package {

partial struct node {
    internal nint val;
}

partial class np /*ж<node>*/;

partial struct myErr {
    internal @string msg;
}

internal static @string Error(this ref myErr e) { return e.msg; }

partial interface stringer {
    @string String();
}

partial struct pt {
    internal nint x, y;
}

internal static @string String(this pt p) { return fmt.Sprintf("(%d,%d)"u8, p.x, p.y); }

partial struct ints /*[]nint*/;

partial struct arr2 /*[2]nint*/;

partial struct flag /*bool*/;

partial struct holder {
    internal error err;
}

internal static nint param(ж<node> Ꮡp, channel<np> ch) {
    ref var p = ref Ꮡp.DerefOrNull();

    var chᴛ1 = ch;
    switch (select(ᐸꟷ(chᴛ1, ꓸꓸꓸ))) {
    case 0 when chᴛ1.ꟷᐳ(out var pᴛ1): {
        Ꮡp = pᴛ1; p = ref Ꮡp.DerefOrNull();
        break;
    }}
    return p.val;
}

internal static nint local(channel<np> ch) {
    ж<node> q = default;
    var chᴛ1 = ch;
    switch (select(ᐸꟷ(chᴛ1, ꓸꓸꓸ))) {
    case 0 when chᴛ1.ꟷᐳ(out var qᴛ1): {
        q = qᴛ1;
        break;
    }}
    return q.val;
}

internal static (nint, bool) localOk(channel<np> ch) {
    ж<node> q = default;
    bool ok = default;
    var chᴛ1 = ch;
    switch (select(ᐸꟷ(chᴛ1, ꓸꓸꓸ))) {
    case 0 when chᴛ1.ꟷᐳ(out var qᴛ1, out ok): {
        q = qᴛ1;
        break;
    }}
    return (q.val, ok);
}

internal static nint named(channel<ж<node>> ch) {
    np r = default;
    var chᴛ1 = ch;
    switch (select(ᐸꟷ(chᴛ1, ꓸꓸꓸ))) {
    case 0 when chᴛ1.ꟷᐳ(out var rᴛ1): {
        r = rᴛ1;
        break;
    }}
    return r.val;
}

internal static nint repoint(this ж<node> Ꮡn, channel<np> ch) {
    ref var n = ref Ꮡn.DerefOrNull();

    var chᴛ1 = ch;
    switch (select(ᐸꟷ(chᴛ1, ꓸꓸꓸ))) {
    case 0 when chᴛ1.ꟷᐳ(out var nᴛ1): {
        Ꮡn = nᴛ1; n = ref Ꮡn.DerefOrNull();
        break;
    }}
    return n.val;
}

internal static nint inClosure(channel<np> ch) {
    ref var q = ref heap<ж<node>>(out var Ꮡq);
    var chʗ1 = ch;
    func([GoFunc("inClosure.func1")] () => {
        var chᴛ1 = chʗ1;
        switch (select(ᐸꟷ(chᴛ1, ꓸꓸꓸ))) {
        case 0 when chᴛ1.ꟷᐳ(out var qᴛ1): {
            Ꮡq.ValueSlot = qᴛ1;
            break;
        }}
    })();
    return q.val;
}

internal static nint captured(channel<np> ch) {
    ref var q = ref heap<ж<node>>(out var Ꮡq);
    [GoFunc("captured.func1")] nint f() => Ꮡq.ValueSlot.val;
    var chᴛ1 = ch;
    switch (select(ᐸꟷ(chᴛ1, ꓸꓸꓸ))) {
    case 0 when chᴛ1.ꟷᐳ(out var qᴛ1): {
        q = qᴛ1;
        break;
    }}
    return f();
}

internal static any toAny(channel<nint> ch) {
    any x = default;
    var chᴛ1 = ch;
    switch (select(ᐸꟷ(chᴛ1, ꓸꓸꓸ))) {
    case 0 when chᴛ1.ꟷᐳ(out var xᴛ1): {
        x = xᴛ1;
        break;
    }}
    return x;
}

internal static error toError(channel<ж<myErr>> ch) {
    error e = default;
    var chᴛ1 = ch;
    switch (select(ᐸꟷ(chᴛ1, ꓸꓸꓸ))) {
    case 0 when chᴛ1.ꟷᐳ(out var eᴛ1): {
        e = new myErrжerror(eᴛ1);
        break;
    }}
    return e;
}

internal static bool toNilError(channel<ж<myErr>> ch) {
    error e = errors.New("seed");
    var chᴛ1 = ch;
    switch (select(ᐸꟷ(chᴛ1, ꓸꓸꓸ))) {
    case 0 when chᴛ1.ꟷᐳ(out var eᴛ1): {
        e = new myErrжerror(eᴛ1);
        break;
    }}
    return e == nil;
}

internal static @string toStringer(channel<pt> ch) {
    stringer s = default;
    var chᴛ1 = ch;
    switch (select(ᐸꟷ(chᴛ1, ꓸꓸꓸ))) {
    case 0 when chᴛ1.ꟷᐳ(out var sᴛ1): {
        s = sᴛ1;
        break;
    }}
    return s.String();
}

internal static void take(this ref holder h, channel<ж<myErr>> ch) {
    var chᴛ1 = ch;
    switch (select(ᐸꟷ(chᴛ1, ꓸꓸꓸ))) {
    case 0 when chᴛ1.ꟷᐳ(out var hᴛ1): {
        h.err = new myErrжerror(hᴛ1);
        break;
    }}
}

internal static @string toMap(channel<ж<myErr>> ch) {
    var m = new map<@string, error>{};
    var chᴛ1 = ch;
    switch (select(ᐸꟷ(chᴛ1, ꓸꓸꓸ))) {
    case 0 when chᴛ1.ꟷᐳ(out var mᴛ1): {
        m["k"] = new myErrжerror(mᴛ1);
        break;
    }}
    return m["k"].Error();
}

internal static @string toDeref(channel<ж<myErr>> ch) {
    ref var e = ref heap<error>(out var Ꮡe);
    var pe = Ꮡe;
    var chᴛ1 = ch;
    switch (select(ᐸꟷ(chᴛ1, ꓸꓸꓸ))) {
    case 0 when chᴛ1.ꟷᐳ(out var peᴛ1): {
        pe.ValueSlot = new myErrжerror(peᴛ1);
        break;
    }}
    return e.Error();
}

internal static any toAnyT<T>(channel<T> ch) {
    any x = default;
    var chᴛ1 = ch;
    switch (select(ᐸꟷ(chᴛ1, ꓸꓸꓸ))) {
    case 0 when chᴛ1.ꟷᐳ(out var xᴛ1): {
        x = xᴛ1;
        break;
    }}
    return x;
}

internal static nint toSlice(channel<ints> ch) {
    slice<nint> s = default;
    var chᴛ1 = ch;
    switch (select(ᐸꟷ(chᴛ1, ꓸꓸꓸ))) {
    case 0 when chᴛ1.ꟷᐳ(out var sᴛ1): {
        s = sᴛ1;
        break;
    }}
    return len(s);
}

internal static nint toArray(channel<arr2> ch) {
    array<nint> a = new(2);
    var chᴛ1 = ch;
    switch (select(ᐸꟷ(chᴛ1, ꓸꓸꓸ))) {
    case 0 when chᴛ1.ꟷᐳ(out var aᴛ1): {
        a.Assign(aᴛ1);
        break;
    }}
    return a[0] + a[1];
}

internal static (nint, flag) namedOk(channel<nint> ch) {
    nint v = default;
    flag ok = default;
    var chᴛ1 = ch;
    switch (select(ᐸꟷ(chᴛ1, ꓸꓸꓸ))) {
    case 0 when chᴛ1.ꟷᐳ(out v, out var okᴛ1): {
        ok = okᴛ1;
        break;
    }}
    return (v, ok);
}

internal static void main() {
    var ch = new channel<np>(1);
    var orig = Ꮡ(new node(1));
    ch.ᐸꟷ(Ꮡ(new node(2)));
    fmt.Println("param:", param(orig, ch), orig.val);
    ch.ᐸꟷ(Ꮡ(new node(3)));
    fmt.Println("local:", local(ch));
    ch.ᐸꟷ(Ꮡ(new node(4)));
    fmt.Println("local ok:");
    var (ᴛ1, ᴛ2) = localOk(ch);
    fmt.Println(ᴛ1, ᴛ2);
    var c2 = new channel<ж<node>>(1);
    c2.ᐸꟷ(Ꮡ(new node(5)));
    fmt.Println("named:", named(c2));
    var self = Ꮡ(new node(1));
    ch.ᐸꟷ(Ꮡ(new node(6)));
    fmt.Println("receiver:", self.repoint(ch), self.val);
    ch.ᐸꟷ(Ꮡ(new node(7)));
    fmt.Println("closure:", inClosure(ch));
    ch.ᐸꟷ(Ꮡ(new node(8)));
    fmt.Println("captured:", captured(ch));

    var ci = new channel<nint>(1);
    ci.ᐸꟷ(9);
    fmt.Println("any:", toAny(ci));
    var ce = new channel<ж<myErr>>(1);
    ce.ᐸꟷ(Ꮡ(new myErr("boom")));
    fmt.Println("error:", toError(ce));
    ce.ᐸꟷ(default);
    fmt.Println("nil error is nil:", toNilError(ce));
    var cp = new channel<pt>(1);
    cp.ᐸꟷ(new pt(1, 2));
    fmt.Println("stringer:", toStringer(cp));
    var h = Ꮡ(new holder());
    ce.ᐸꟷ(Ꮡ(new myErr("held")));
    h.take(ce);
    fmt.Println("field:", h.err);
    ce.ᐸꟷ(Ꮡ(new myErr("mapped")));
    fmt.Println("map:", toMap(ce));
    ce.ᐸꟷ(Ꮡ(new myErr("deref")));
    fmt.Println("deref:", toDeref(ce));
    var cs = new channel<@string>(1);
    cs.ᐸꟷ("generic");
    fmt.Println("type param:", toAnyT(cs));

    var csl = new channel<ints>(1);
    csl.ᐸꟷ(new ints(new nint[]{1, 2, 3}.slice()));
    fmt.Println("slice:", toSlice(csl));
    var ca = new channel<arr2>(1, ChanCargo.Of(null, new nint[] { 2 }));
    ca.ᐸꟷ(new arr2(new nint[]{4, 5}.array()));
    fmt.Println("array:", toArray(ca));
    ci.ᐸꟷ(10);
    fmt.Println("named ok:");
    var (ᴛ3, ᴛ4) = namedOk(ci);
    fmt.Println(ᴛ3, ᴛ4);
    close(ci);
    var (ᴛ5, ᴛ6) = namedOk(ci);
    fmt.Println(ᴛ5, ᴛ6);
}

} // end main_package
