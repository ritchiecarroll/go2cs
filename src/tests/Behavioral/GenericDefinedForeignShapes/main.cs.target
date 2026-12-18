namespace go;

using fmt = fmt_package;
using gdlib = GenericDefinedForeignShapes.gdlib_package;
using GenericDefinedForeignShapes;

partial class main_package {

partial struct user {
}

partial struct MID<T> /*global::go.GenericDefinedForeignShapes.gdlib_package.ID<T>*/;

partial struct MIntID /*global::go.GenericDefinedForeignShapes.gdlib_package.ID<nint>*/;

internal static void main() {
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
    MID<user> m = (MID<user>)id;
    fmt.Println(m, (nint)m * 3, m < ((MID<user>)(gdlib.ID<T>)7));
    MIntID mi = (MIntID)gdlib.First<nint>();
    fmt.Println(mi + 1, (nint)mi);
}

} // end main_package
