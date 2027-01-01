namespace go;

using fmt = fmt_package;
using strings = strings_package;

partial class main_package {

partial interface Vec<Vecᴛ, E> 
    where Vecᴛ : /* ~[]E */ ISlice<E>, ISupportMake<Vecᴛ>, ISliceWrap<Vecᴛ, E>, new(){
    //  Type constraints: ~[]E
    // Derived operators: none
    nint Size();
    bool Same(Vecᴛ _);
}

partial struct Box<Boxᴛ> {
    internal Boxᴛ v;
    internal slice<Boxᴛ> more;
    internal map<@string, ж<Boxᴛ>> by;
}

public static T Get<T>(this Box<T> b) { return b.v.ΔCopy(); }

public static partial ж<Boxᴛ> Set<Boxᴛ>(this ж<Box<Boxᴛ>> Ꮡb, Boxᴛ v, params variadic<Boxᴛ> moreʗp) {
    var more = moreʗp.sslice();
    ref var b = ref Ꮡb.DerefOrNull();

    ref var last = ref heap<Boxᴛ>(b.v.ΔCopy(), out var Ꮡlast);
    assign(ref b.v, v);
    b.more = appendꓸꓸꓸ(b.more, more);
    b.by = new map<@string, ж<Boxᴛ>>{["last"] = Ꮡlast};
    [GoFunc("(*Box[...]).Set.func1")] nint keep(nint Box) => Box + len(Ꮡb.Value.more);
    if (keep(1) > 100) {
        return @new<Boxᴛ>();
    }
    return Ꮡlast;
}

public static Boxᴛ /*zero*/ Zero<Boxᴛ>(this Box<Boxᴛ> b) {
    Boxᴛ zero = builtin.GoZero<Boxᴛ>();

    return zero;
}

partial struct Chain<Chainᴛ, Next> {
    public Chainᴛ Head;
    public ж<Next> Tail;
}

public static (Chainᴛ, Next) Swap<Next, Chainᴛ>(this Chain<Next, Chainᴛ> c) {
    c = c.ΔClone();

    return (c.Tail.ValueSlot.ΔCopy(), c.Head.ΔCopy());
}

public static void SetHead<Chainᴛ, _Δt1>(this ref Chain<Chainᴛ, _Δt1> c, Chainᴛ v) { assign(ref c.Head, v); }

partial struct Map<Mapᴛ> /*map[Mapᴛ, slice<Mapᴛ>]*/;

public static void Add<Mapᴛ>(this Map<Mapᴛ> m, Mapᴛ k) {
    k = k.ΔCopy();

    m[k] = append(m[k], k.ΔCopy());
}

public delegate Fnᴛ Fn<Fnᴛ>(Fnᴛ _);
public static partial Fnᴛ Twice<Fnᴛ>(this Fn<Fnᴛ> f, Fnᴛ v) { return f(f(v)); }

partial struct Own<Ownᴛ>
    where Ownᴛ : fmt.Stringer
{
    public Ownᴛ Inner;
}

public static partial @string String<Ownᴛ>(this Own<Ownᴛ> o)
    where Ownᴛ : fmt.Stringer
{ return "<"u8 + o.Inner.String() + ">"u8; }

partial struct ints /*[]nint*/;

internal static nint Size⁔(/*this*/ ints x) { return len(x); }
internal static bool Same⁔(/*this*/ ints x, ints y) { return len(x) == len(y); }

internal static partial (nint, bool) size<V, E>(V v)
    where V : Vec<V, E>, ISlice<E>, ISupportMake<V>, ISliceWrap<V, E>, new()
{ return (v.Size(), v.Same(builtin.subslice<V, E>(v, 0, 1))); }

public static Same Same<Same>(Same x) {
    x = x.ΔCopy();

    return x;
}

partial struct text /*@string*/;

internal static @string String(this text t) { return strings.ToUpper((@string)t); }

internal static void ownNames() {
    ref var b = ref heap<Box<nint>>(new Box<nint>(v: 3), out var Ꮡb);
    var evalᴛ1 = Ꮡb.Set(4, 5, 6);
    var evalᴛ2 = b.Get();
    var evalᴛ3 = b.Zero();
    var evalᴛ4 = new Box<@string>(v: "s").Get();
    fmt.Println(evalᴛ1.Value, evalᴛ2, b.more, b.by["last"].Value, evalᴛ3, evalᴛ4);
    ref var n = ref heap<@string>("tail", out var Ꮡn);
    var c = new Chain<nint, @string>(1, Ꮡn);
    c.SetHead(2);
    var (ᴛ1, ᴛ2) = c.Swap();
    fmt.Println(ᴛ1, ᴛ2);
    var m = new Map<@string>(new map<@string, slice<@string>>{});
    m.Add((@string)"k");
    m.Add((@string)"k");
    fmt.Println(m, new Fn<nint>([GoFunc("ownNames.func1")] (nint x) => x * 3).Twice(2));
    fmt.Println(new Own<Own<text>>(new Own<text>((@string)"in")), Same((@string)"s"));
    var (ᴛ3, ᴛ4) = size<ints, nint>(new ints(new nint[]{1, 2}.slice()));
    fmt.Println(ᴛ3, ᴛ4);
    fmt.Printf("%T %T %+v\n"u8, b, c, new Box<Box<nint>>(v: new Box<nint>(v: 7)));
}

} // end main_package
