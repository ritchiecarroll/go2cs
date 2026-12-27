namespace go;

using fmt = fmt_package;
using reflect = reflect_package;
using lib = ForeignUnexportedArrayWrapper.lib_package;
using ForeignUnexportedArrayWrapper;

partial class main_package {

partial struct Key /*global::go.ForeignUnexportedArrayWrapper.lib_package.Key*/;

partial struct Pub /*global::go.ForeignUnexportedArrayWrapper.lib_package.Pub*/;

partial struct Mid /*global::go.ForeignUnexportedArrayWrapper.lib_package.Mid*/;

partial struct Emb /*global::go.ForeignUnexportedArrayWrapper.lib_package.Emb*/;

partial struct Gen /*global::go.ForeignUnexportedArrayWrapper.lib_package.Gen<@string>*/;

partial struct over /*Pub*/;

partial struct holder {
    internal Key k;
    internal ж<Pub> p;
    internal array<Pub> arr = new(2, () => new());
    internal map<@string, Pub> m;
}

internal static void more() {
    ref var m = ref heap(new Mid(), out var Ꮡm);
    var (ᴛ1, ᴛ2) = (Ꮡm.Reinterpret<Mid, lib.Mid>()).First();
    fmt.Println(ᴛ1, ᴛ2);
    ref var e = ref heap(new Emb(), out var Ꮡe);
    ref var e2 = ref heap(new Emb(), out var Ꮡe2);
    (Ꮡe.Reinterpret<Emb, lib.Emb>()).Set(3);
    e2.AssignFrom(e);
    (Ꮡe2.Reinterpret<Emb, lib.Emb>()).Set(4);
    fmt.Println(((lib.Emb)e).Sum(), ((lib.Emb)e2).Sum(), e == e2);
    ref var g = ref heap(new Gen(), out var Ꮡg);
    (Ꮡg.Reinterpret<Gen, lib.Gen<@string>>()).Set((@string)"s");
    var (ᴛ3, ᴛ4) = ((lib.Gen<@string>)g).Get();
    fmt.Println(ᴛ3, ᴛ4);
    var n = @new<Pub>();
    (n.Reinterpret<Pub, lib.Pub>()).Set(2);
    ref var h = ref heap<holder>(new holder(p: n, m: new map<@string, Pub>{["a"] = new()}), out var Ꮡh);
    (Ꮡh.at(holder.Ꮡarr, 1).Reinterpret<Pub, lib.Pub>()).Set(3);
    ref var h2 = ref heap<holder>(h.ΔClone(), out var Ꮡh2);
    (Ꮡh2.at(holder.Ꮡarr, 1).Reinterpret<Pub, lib.Pub>()).Set(4);
    (Ꮡh2.Ꮡk.Reinterpret<Key, lib.Key>()).Set(9);
    ref var z = ref heap<Pub>(h.m["none"].ΔClone(), out var Ꮡz);
    (Ꮡz.Reinterpret<Pub, lib.Pub>()).Set(5);
    fmt.Println((h.p.Reinterpret<Pub, lib.Pub>()).Sum(), (Ꮡh.at(holder.Ꮡarr, 1).Reinterpret<Pub, lib.Pub>()).Sum(), (Ꮡh2.at(holder.Ꮡarr, 1).Reinterpret<Pub, lib.Pub>()).Sum(), h.k == h2.k, (Ꮡz.Reinterpret<Pub, lib.Pub>()).Sum(), h.m["a"] == new Pub(new lib.Pub()));
    ref var o = ref heap(new over(), out var Ꮡo);
    (Ꮡo.Reinterpret<over, lib.Pub>()).Set(1);
    var evalᴛ1 = (Ꮡo.Reinterpret<over, lib.Pub>()).Sum();
    var evalᴛ2 = over2(o);
    fmt.Println(evalᴛ1, ((Pub)o) == evalᴛ2);
    var r = reflect.New(reflect.TypeFor<Pub>()).Interface()._<ж<Pub>>();
    (r.Reinterpret<Pub, lib.Pub>()).Set(6);
    fmt.Println((r.Reinterpret<Pub, lib.Pub>()).Sum());
    fmt.Printf("%T %v\n"u8, z, new lib.Key() == ((lib.Key)h.k));
}

internal static Pub over2(over o) {
    o = o.ΔClone();

    return (Pub)o;
}

internal static void main() {
    ref var k = ref heap(new Key(), out var Ꮡk);
    (Ꮡk.Reinterpret<Key, lib.Key>()).Set(4);
    ref var c = ref heap<Key>(k.ΔClone(), out var Ꮡc);
    (Ꮡc.Reinterpret<Key, lib.Key>()).Set(5);
    ref var p = ref heap(new Pub(), out var Ꮡp);
    (Ꮡp.Reinterpret<Pub, lib.Pub>()).Set(6);
    ref var q = ref heap<Pub>(p.ΔClone(), out var Ꮡq);
    (Ꮡq.Reinterpret<Pub, lib.Pub>()).Set(7);
    fmt.Println((Ꮡk.Reinterpret<Key, lib.Key>()).Sum(), (Ꮡc.Reinterpret<Key, lib.Key>()).Sum(), k == c, (Ꮡp.Reinterpret<Pub, lib.Pub>()).Sum(), (Ꮡq.Reinterpret<Pub, lib.Pub>()).Sum(), p == q);
    ref var v = ref heap<lib.Pub>((lib.Pub)p, out var Ꮡv);
    (Ꮡv).Set(8);
    more();
    fmt.Println(v.Sum(), (Ꮡp.Reinterpret<Pub, lib.Pub>()).Sum(), ((Pub)v) == p);
}

} // end main_package
