namespace go;

using fmt = fmt_package;
using gdlib = GenericDefinedForeignShapes.gdlib_package;
using gdmid = GenericDefinedForeignShapes.gdmid_package;
using GenericDefinedForeignShapes;

partial class main_package {

partial struct user {
}

partial struct MID<T> /*num:nint*/;

partial struct MIntID /*num:nint*/;

partial struct MU<T> /*num:nint*/;

partial struct MD<T> /*num:nint*/;

partial struct Top<T> /*num:nint*/;

partial struct MP /*num:nint*/;

internal static gdlib.ID<T> toID<T>(MU<T> m) { return (gdlib.ID<T>)(nint)m; }

partial struct PID /*num:nint*/;

partial struct PG<T> /*num:nint*/;

partial struct PL /*num:nint*/;

internal partial struct main_PF /*num:float64*/;

internal static partial void main() {
    gdlib.ID<user> id = gdlib.First<user>();
    fmt.Println(id, id.Next(), (nint)id.Next().Next());

    gdlib.ID<user> a = (gdlib.ID<user>)5;
    gdlib.ID<user> b = a.Next();
    fmt.Println(a, b, a < b, b - a, (nint)b * 2);
    var seen = new map<gdlib.ID<user>, bool>{[a] = true};
    fmt.Println(seen[a], seen[b]);

    gdlib.Key<nint, @string> k = (gdlib.Key<nint, @string>)(@string)"x";
    fmt.Stringer s = new gdlib_KeyᴠStringer<nint, @string>(k);
    fmt.Println(s.String(), k + "y"u8, len(k));
    fmt.Println(gdlib.Grow<int8>(3, 4));

    ref var c = ref heap(new gdlib.Code<user>(), out var Ꮡc);
    c = 1;
    c.Bump();
    var evalᴛ1 = c.String();
    fmt.Println(c, evalᴛ1);
    fmt.Stringer st = new gdlib_CodeжStringer<user>(Ꮡc);
    fmt.Println(st);

    var v = new gdlib.ViaPtr<nint>(Inner: Ꮡ(new gdlib.Inner(S: "x")), V: 7);
    gdlib.Namer n = new gdlib_ViaPtrᴠNamer(v);
    fmt.Println(n.Name(), v.V);
    v.Inner.S = "y";
    fmt.Println(n.Name());

    var w = gdlib.NewW<nint>(7);
    gdlib.Namer wn = new gdlib_WᴠNamer<nint>(w);
    fmt.Println(wn.Name(), w.Name(), w.Namer.Name());

    gdlib.UID<user> u = (gdlib.UID<user>)4;
    fmt.Println(u, u.Int(), (nint)u + 1, ((gdlib.ID<user>)(nint)u).Next(), u + 2);
    gdlib.UKey<nint, @string> uk = (gdlib.UKey<nint, @string>)(@string)"k";
    fmt.Println(((@string)uk) + "!", len(uk), ((gdlib.Key<nint, @string>)(@string)uk).String());
    gdlib.IntID ii = (gdlib.IntID)9;
    fmt.Println(ii, (nint)ii, ((gdlib.ID<nint>)(nint)ii).Next());
    MID<user> m = (MID<user>)(nint)id;
    fmt.Println(m, (nint)m * 3, m < ((MID<user>)7));
    MIntID mi = (MIntID)(nint)gdlib.First<nint>();
    fmt.Println(mi + 1, (nint)mi);
    MU<user> mu = (MU<user>)3;
    fmt.Println((gdlib.ID<user>)(nint)mu, (MID<user>)(nint)((gdlib.UID<user>)11));
    MD<user> md = (MD<user>)2;
    fmt.Println((gdlib.ID<user>)(nint)md, (MD<user>)(nint)((gdlib.ID<user>)8));
    Top<@string> t = (Top<@string>)5;
    fmt.Println((gdlib.ID<@string>)(nint)t, (Top<@string>)(nint)((gdlib.ID<@string>)6));
    MP mp = (MP)4;
    fmt.Println((gdlib.ID<user>)(nint)mp, (MP)(nint)((gdlib.ID<user>)9), toID<nint>((MU<nint>)7), toID<user>((MU<user>)8).Next());
    fmt.Println((MD<nint>)(nint)((MU<nint>)3), (MD<@string>)(nint)((MD<nint>)5), (MP)(nint)((MD<nint>)6));
    fmt.Println(((PID)3) + 1, (nint)((PID)3), (PG<user>)4, (nint)((nint)((PG<user>)4) * 2), ((PL)5) + ((PL)1), ((main_PF)1.5D) * 2D);
    parenthesizedTypeArguments();
}

partial struct box<T> {
    internal T v;
}

internal static T get<T>(this box<T> b) { return b.v.ΔCopy(); }

partial struct entry<K, V> {
    internal K k;
    internal V v;
}

partial struct holdsBox {
    /*embed*/ internal box<nint> box;
}

internal static @string typeNames<K, V>() {
    ж<K> k = default;
    ж<V> v = default;
    return fmt.Sprintf("%T %T"u8, k.OrTypedNil(), v.OrTypedNil());
}

internal static T same<T>(T x) {
    x = x.ΔCopy();

    return x;
}

internal static partial void parenthesizedTypeArguments() {
    var a = new box<nint>(1);
    fmt.Println(a.get(), new box<Action<array<nint>>>().v == nil, new box</*<-*/channel<nint>>().v == nil, new box<ж<nint>>().v == nil);
    fmt.Println(new entry<@string, ж<nint>>(k: "k").k, new entry<nint, box<@string>>(1, new box<@string>("w")));
    fmt.Println(typeNames<@string, slice<nint>>(), typeNames<channel<nint>, Func<nint, @string>>());
    var @double = same<nint>;
    fmt.Println(@double(5), same<@string>((@string)"s"), same<gdlib.ID<nint>>(6).Next());
    holdsBox h = new(nil);
    h.v = 6;
    fmt.Println(h, @new<box<bool>>().v);
    any x = a;
    var (_, isInt) = x._<box<nint>>(ᐧ);
    var (_, isString) = x._<box<@string>>(ᐧ);
    fmt.Println(isInt, isString);
    switch (x.type()) {
    case box<@string> y: {
        fmt.Println("string", y);
        break;
    }
    case ж<box<nint>> _:
    case box<nint> _: {
        var y = x;
        fmt.Println("int", y);
        break;
    }}
    var xs = slice<nint>([7, 8]);
    nint i = 1;
    fmt.Println(xs[(i)], new map<@string, nint>{["a"] = 9}[("a"u8)]);
}

} // end main_package
