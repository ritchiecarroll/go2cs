namespace go;

using fmt = fmt_package;
using reflect = reflect_package;
using wire = InlineArrayNamedTypes.wire_package;
using InlineArrayNamedTypes;
using go.arrays;

partial class main_package {

partial struct Conn {
    /*embed*/ public InlineArrayNamedTypes.wire_package.Header Header;
    internal wire.Addr peer;
    internal ж<wire.Header> last;
}

internal static @string who(wire.Addr a) {
    a = a.Clone();

    return "["u8 + a.String() + "]"u8;
}

internal static partial void wires() {
    var b = new slice<byte>(32);
    foreach (var i in range(len(b))) {
        b[i] = (byte)i;
    }
    var h = wire.Parse(b);
    var evalᴛ1 = new wire.Addr(h.Src.ΔCopy()).Is4();
    var evalᴛ2 = who(new wire.Addr(h.Dst.ΔCopy()));
    var evalᴛ3 = new wire.Pts(h.P.ΔCopy()).Sum();
    var evalᴛ4 = new wire.Addr(h.Tab[1].ΔCopy()).String();
    fmt.Println(new wire.Addr(h.Src.ΔCopy()), evalᴛ1, evalᴛ2, evalᴛ3, new wire.Pts(h.P.ΔCopy()), h.Tab.ΔSelect(static Δe1 => new wire.Addr(Δe1.ΔCopy())), new wire.Addr(h.Tab[1].ΔCopy()), evalᴛ4);
    h.ᏑSrc.ΔInlineArray<byte>().Reinterpret<array<byte>, wire.Addr>().Set(1, 2, 3);
    h.ᏑP.ΔInlineArray<wire.P>().Reinterpret<array<wire.P>, wire.Pts>().Move(1);
    h.Swap();
    var a = new wire.Addr(h.Dst.ΔCopy());
    a.Set(9);
    h.Tab[0] = (array<byte>)a;
    h.Tab[1] = new array4<byte>(7, 7);
    var p = h.ᏑSrc.ΔInlineArray<byte>().Reinterpret<array<byte>, wire.Addr>();
    p.Set(200);
    fmt.Println(b, h.Describe(), a.Clone());
    ref var c = ref heap<Conn>(new Conn(Header: h.Value, last: h), out var Ꮡc);
    Ꮡc.of(Conn.ᏑSrc).ΔInlineArray<byte>().Reinterpret<array<byte>, wire.Addr>().Set(5);
    c.peer.Assign(new wire.Addr(c.Src.ΔCopy()));
    c.last.Dst = (array<byte>)c.peer;
    var evalᴛ5 = c.Header.Describe();
    var evalᴛ6 = new wire.Addr(c.last.Dst.ΔCopy()) == c.peer;
    var evalᴛ7 = new wire.Pts(c.P.ΔCopy()).Sum();
    fmt.Println(new wire.Addr(c.Src.ΔCopy()), new wire.Addr(c.Header.Src.ΔCopy()), c.peer.Clone(), new wire.Addr(h.Dst.ΔCopy()), evalᴛ5, evalᴛ6, evalᴛ7);
    ref var k = ref heap<wire.Header>(new wire.Header(Src: ((array<byte>)a).Clone(), Dst: ((array<byte>)c.peer).Clone(), Tab: new array2<array4<byte>>(((array<byte>)a).Clone(), (array<byte>)new wire.Addr(h.Src.ΔCopy())), P: new array2<wire.P>(new(1, 2), new(3, 4))), out var Ꮡk);
    Ꮡk.ᏑP.ΔInlineArray<wire.P>().Reinterpret<array<wire.P>, wire.Pts>().Move(10);
    fmt.Printf("%v %+v %T\n"u8, k, h.Value, k.Tab.ΔSelect(static Δe1 => new wire.Addr(Δe1.ΔCopy())));
    var evalᴛ8 = new wire.Header();
    var evalᴛ9 = reflect.DeepEqual(k, evalᴛ8);
    var evalᴛ10 = new wire.Pts(k.P.ΔCopy()).Sum();
    var evalᴛ11 = reflect.TypeOf(k);
    var evalᴛ12 = evalᴛ11.Field(4);
    var evalᴛ13 = reflect.TypeOf(k);
    var evalᴛ14 = evalᴛ13.Field(3);
    fmt.Println(evalᴛ9, k.P[1].X, evalᴛ10, evalᴛ12.Type, evalᴛ14.Type);
    foreach (var (i, vᴛ1) in range(k.Tab.ΔSelect(static Δe1 => new wire.Addr(Δe1.ΔCopy())))) {
        var t = vᴛ1.Clone();

        fmt.Print(i, t.Clone(), t.Is4(), " ");
    }
    fmt.Println();
    var set = GoReflect.WithMapKeyDims(new map<wire.Addr, bool>{[new wire.Addr(h.Dst.ΔCopy())] = true}, 4);
    fmt.Println(set[c.peer], set);
}

} // end main_package
