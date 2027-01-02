namespace go;

using fmt = fmt_package;

partial class main_package {

partial struct Events /*chan nint*/;

partial struct Done /*<-chan EmptyStruct*/;

partial struct node {
    internal nint n;
}

partial struct nodeRef /*ж<node>*/;

partial struct slots {
    internal ж<nint> at;
    internal channel<nint> @out;
}

partial struct view {
    internal ж<PT> at;
    internal ж<Events> @out;
}

internal static void aim(ж<PT> p, ж<nint> to) { global::go.golib.HeaderStore.StoreSlot<PT>(p, to); }

internal static ж<Events> open(ж<Events> Ꮡq, nint n) {
    ref var q = ref Ꮡq.DerefOrNull();

    q = new channel<nint>(n);
    return Ꮡq;
}

internal static ж<PT> refOf(ж<ж<nint>> ip) { return ip.Reinterpret<ж<nint>, PT>(); }

internal static void keptArm() {
    ref var a = ref heap<nint>(out var Ꮡa);
    a = 1;
    ref var b = ref heap<nint>(out var Ꮡb);
    b = 2;
    ref var ip = ref heap<ж<nint>>(Ꮡa, out var Ꮡip);
    var p = Ꮡip.Reinterpret<ж<nint>, PT>();
    fmt.Println("kept pointer", (p.ValueSlot).Value);
    global::go.golib.HeaderStore.StoreSlot<PT>(p, Ꮡb);
    fmt.Println(ip.Value, ip == Ꮡb);
    ip = Ꮡa;
    fmt.Println((p.ValueSlot).Value, p.ValueSlot == new PT(Ꮡa));
    aim(Ꮡip.Reinterpret<ж<nint>, PT>(), Ꮡb);
    fmt.Println(ip.Value);
    global::go.golib.HeaderStore.StoreSlot<PT>(refOf(Ꮡip), default);
    fmt.Println(ip == nil, p.ValueSlot == nil);
    fmt.Printf("%T\n"u8, p.OrTypedNil());

    var list = slice<ж<nint>>([Ꮡa, Ꮡb]);
    var e = Ꮡ(list, 1).Reinterpret<ж<nint>, PT>();
    global::go.golib.HeaderStore.StoreSlot<PT>(e, Ꮡa);
    fmt.Println(list[1].Value);

    ref var n = ref heap<ж<node>>(Ꮡ(new node(3)), out var Ꮡn);
    var r = Ꮡn.Reinterpret<ж<node>, nodeRef>();
    (r.ValueSlot).n++;
    fmt.Println(n.n);
    r.ValueSlot = Ꮡ(new node(9));
    fmt.Println(n.n);

    ref var c = ref heap<channel<nint>>(out var Ꮡc);
    var q = Ꮡc.Reinterpret<channel<nint>, Events>();
    fmt.Println("kept channel", q.ValueSlot == nil);
    c = new channel<nint>(2);
    q.ValueSlot.ᐸꟷ(5);
    fmt.Println(ᐸꟷ(c), cap(q.ValueSlot));
    open(q, 7);
    fmt.Println(cap(c), cap(open(Ꮡc.Reinterpret<channel<nint>, Events>(), 4).ValueSlot), cap(c));
    fmt.Printf("%T\n"u8, q.OrTypedNil());

    ref var d = ref heap(/*<-*/channel<EmptyStruct>.RecvOnly, out var Ꮡd);
    var w = Ꮡd.Reinterpret</*<-*/channel<EmptyStruct>, Done>();
    w.ValueSlot = new channel<EmptyStruct>(3);
    fmt.Println(cap(d), len(w.ValueSlot));

    ref var s = ref heap<slots>(new slots(at: Ꮡa, @out: new channel<nint>(1)), out var Ꮡs);
    var v = new view(Ꮡs.of(slots.Ꮡat).Reinterpret<ж<nint>, PT>(), Ꮡs.Ꮡout.Reinterpret<channel<nint>, Events>());
    global::go.golib.HeaderStore.StoreSlot<PT>(v.at, Ꮡb);
    v.@out.ValueSlot = new channel<nint>(6);
    fmt.Println(s.at.Value, cap(s.@out));
}

} // end main_package
