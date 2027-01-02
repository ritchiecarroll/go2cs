namespace go;

using fmt = fmt_package;
using sort = sort_package;

partial class main_package {

partial interface Keyed {
    @string Key();
}

partial struct ID /*num:nint*/;

public static @string Key(this ID i) { return fmt.Sprint("k", (nint)i); }

partial struct Pt {
    public nint X, Y;
}

public static @string Key(this Pt p) { return fmt.Sprint(p.X, ",", p.Y); }

partial struct Index<K>
    where K : Keyed
{
    internal map<K, nint> m;
}

public static ж<Index<K>> NewIndex<K>()
    where K : Keyed
{ return Ꮡ(new Index<K>(m: new map<K, nint>{})); }

public static void Add<K>(this ref Index<K> ix, K k)
    where K : Keyed
{
    k = k.ΔCopy();

    ix.m[k]++;
}

public static partial slice<@string> Labels<K>(this ref Index<K> ix)
    where K : Keyed
{ return Keys(ix.m); }

public static map<K, nint> Count<K>(slice<K> ks) {
    var m = new map<K, nint>();
    foreach (var (_, vᴛ1) in range(ks)) {
        var k = vᴛ1.ΔCopy();

        m[k]++;
    }
    return m;
}

public static partial slice<@string> Keys<K>(map<K, nint> m)
    where K : Keyed
{
    slice<@string> @out = default;
    foreach (var (k, _) in m) {
        @out = append(@out, k.Key());
    }
    sort.Strings(@out);
    return @out;
}

public static partial (@string, bool) Has<K>(map<K, nint> m, K k)
    where K : Keyed
{
    var (_, ok) = m[k, ꟷ];
    return (k.Key(), ok);
}

partial interface Keyed2 :
    Keyed
{
    nint Extra();
}

public static nint Extra(this ID i) { return (nint)i * 2; }

public static partial nint Sum2<K>(params variadic<K> ksʗp)
    where K : Keyed2
{
    var ks = ksʗp.sslice();

    var seen = new map<K, bool>{};
    nint sum = 0;
    foreach (var (_, vᴛ1) in range(ks)) {
        var k = vᴛ1.ΔCopy();

        if (!seen[k]) {
            seen[k] = true;
            sum += k.Extra();
        }
    }
    return sum;
}

internal static void main() {
    var c = Count(slice<ID>([1, 2, 1]));
    var evalᴛ1 = Keys(c);
    fmt.Println(c[1], c[2], evalᴛ1);
    var (ᴛ1, ᴛ2) = Has(c, (ID)2);
    fmt.Println(ᴛ1, ᴛ2);
    var (ᴛ3, ᴛ4) = Has(c, (ID)5);
    fmt.Println(ᴛ3, ᴛ4);
    var ix = NewIndex<Pt>();
    ix.Add(new Pt(1, 2));
    ix.Add(new Pt(1, 2));
    ix.Add(new Pt(0, 0));
    var evalᴛ2 = ix.Labels();
    fmt.Println(ix.m[new Pt(1, 2)], evalᴛ2);
    fmt.Println(Sum2((ID)2, (ID)3, (ID)2), Sum2<ID>((ID)3));
}

} // end main_package
