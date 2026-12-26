namespace go;

using errors = errors_package;
using fmt = fmt_package;

partial class main_package {

partial interface source<E> {
    slice<E> Get();
}

partial struct box<E> {
    internal slice<E> items;
}

internal static slice<E> Get<E>(this ref box<E> b) { return b.items; }

partial struct holder<S, E>
    where S : /* ~[]E */ ISlice<E>, ISupportMake<S>, ISliceWrap<S, E>, new()
{
    internal S value;
    internal map<@string, S> byKey;
}

internal static Action apply<T, S, E>(T target, ж<S> Ꮡdestination)
    where T : source<E>
    where S : /* ~[]E */ ISlice<E>, ISupportMake<S>, ISliceWrap<S, E>, new()
{
    target = target.ΔCopy();
    ref var destination = ref Ꮡdestination.DerefOrNull();

    destination = S.Wrap(target.Get());
    return [GoFunc("apply[...].func1")] () => {
        Ꮡdestination.ValueSlot = S.Wrap(target.Get());
    };
}

internal static slice<S> positions<S, E>(slice<E> @in, channel<S> ch)
    where S : /* ~[]E */ ISlice<E>, ISupportMake<S>, ISliceWrap<S, E>, new()
{
    S a = builtin.GoZero<S>();
    a = S.Wrap(@in);
    S b = S.Wrap(@in);
    var h = new holder<S, E>(value: S.Wrap(@in), byKey: new map<@string, S>{["lit"] = S.Wrap(@in)});
    h.value = S.Wrap(@in);
    h.byKey["set"] = S.Wrap(@in);
    var list = new slice<S>(3){[0] = S.Wrap(@in), [2] = S.Wrap(@in)};
    list[1] = S.Wrap(@in);
    list = append(list, S.Wrap(@in), (S.Wrap(@in)));
    (a, b) = (S.Wrap(@in), S.Wrap(@in));
    ch.ᐸꟷ(S.Wrap(@in));
    var inʗ1 = @in;
    global::go.golib.GoValueAssign.CopyInto(ref func([GoFunc("positions[...].func1")] S () => {
        return S.Wrap(inʗ1);
    })()[0], @in[0]);
    var evalᴛ1 = ᐸꟷ(ch);
    return append(list, a, b, h.value, h.byKey["lit"], h.byKey["set"], evalᴛ1);
}

internal static (S, S) made<S, E>(nint n, E e)
    where S : /* ~[]E */ ISlice<E>, ISupportMake<S>, ISliceWrap<S, E>, new()
{
    e = e.ΔCopy();

    return (S.Wrap(new slice<E>(n)), S.Wrap(slice<E>([e.ΔCopy()])));
}

internal static nint length<S, E>(S s, params variadic<S> moreʗp)
    where S : /* ~[]E */ ISlice<E>, ISupportMake<S>, ISliceWrap<S, E>, new()
{
    var more = moreʗp.sslice();

    nint n = len(s);
    foreach (var (_, m) in range(more)) {
        n += len(m);
    }
    return n;
}

internal static nint pass<S, E>(slice<E> @in)
    where S : /* ~[]E */ ISlice<E>, ISupportMake<S>, ISliceWrap<S, E>, new()
{ return length<S, E>(S.Wrap(@in), S.Wrap(@in), S.Wrap(@in)); }

internal static partial (slice<E>, error) fetch<E>(source<E> s, bool fail) {
    if (fail) {
        return (default, errors.New("no items"));
    }
    return (s.Get(), default);
}

internal static partial (S, error) forward<S, E>(source<E> s, bool fail)
    where S : /* ~[]E */ ISlice<E>, ISupportMake<S>, ISliceWrap<S, E>, new()
{
    var (ᴛ1, ᴛ2) = fetch(s, fail);
    return (S.Wrap(ᴛ1), ᴛ2);
}

internal static error /*err*/ tuples<S, E>(source<E> s, ref S @out)
    where S : /* ~[]E */ ISlice<E>, ISupportMake<S>, ISliceWrap<S, E>, new()
{
    error err = default;

    (var outᴛ1, err) = fetch(s, false);
    @out = S.Wrap(outᴛ1);
    var byKey = new map<@string, S>{};
    (var byKeyᴛ1, err) = fetch(s, false);
    byKey["k"] = S.Wrap(byKeyᴛ1);
    S last = builtin.GoZero<S>();
    for (nint i = 0; i < 2; ) {
        i++;
        slice<E> lastᴛ1;
        (lastᴛ1, err) = fetch(s, i == 2); last = S.Wrap(lastᴛ1);
    }
    fmt.Println(byKey, last.IsNil);
    return err;
}

internal static (slice<E>, error) back<S, E>(S s)
    where S : /* ~[]E */ ISlice<E>, ISupportMake<S>, ISliceWrap<S, E>, new()
{
    var (ᴛ3, ᴛ4) = keep(s);
    return (new slice<E>(ᴛ3), ᴛ4);
}

internal static (S, error) keep<S>(S s) {
    s = s.ΔCopy();

    return (s, default);
}

internal static S2 convert<S2, S1, E>(S1 s)
    where S2 : /* ~[]E */ ISlice<E>, ISupportMake<S2>, ISliceWrap<S2, E>, new()
    where S1 : /* ~[]E */ ISlice<E>, ISupportMake<S1>, ISliceWrap<S1, E>, new()
{ return S2.Wrap(new slice<E>(s)); }

internal static S text<S>(@string s)
    where S : /* ~[]byte */ ISlice<byte>, ISupportMake<S>, ISliceWrap<S, byte>, new()
{ return S.Wrap(slice<byte>(s)); }

internal static S runes<S>(@string s)
    where S : /* ~[]rune */ ISlice<rune>, ISupportMake<S>, ISliceWrap<S, rune>, new()
{ return S.Wrap(slice<rune>(s)); }

internal static S share<S, E>(slice<E> @in, E e)
    where S : /* ~[]E */ ISlice<E>, ISupportMake<S>, ISliceWrap<S, E>, new()
{
    S s = S.Wrap(@in);
    global::go.golib.GoValueAssign.CopyInto(ref @in[0], e);
    return s;
}

partial struct ints /*[]nint*/;

internal static nint /*n*/ Sum(this ints i) {
    nint n = default;

    foreach (var (_, v) in range<nint>(i)) {
        n += v;
    }
    return n;
}

partial interface summer<ΔT> {
    //  Type constraints: ~[]int
    // Derived operators: none
    nint Sum();
}

internal static partial nint sum<S>(slice<nint> @in)
    where S : summer<S>, ISlice<nint>, ISupportMake<S>, ISliceWrap<S, nint>, new()
{
    S s = S.Wrap(@in);
    return s.Sum();
}

internal static partial bool empty<S, E>(source<E> s)
    where S : /* ~[]E */ ISlice<E>, ISupportMake<S>, ISliceWrap<S, E>, new()
{
    S v = S.Wrap(s.Get());
    return v.IsNil;
}

internal static partial void main() {
    ref var d = ref heap<ints>(out var Ꮡd);
    var b = Ꮡ(new box<nint>([1, 2]));
    var update = apply<boxжsourceᴾ<nint>, ints, nint>(b, Ꮡd);
    var evalᴛ1 = d.Sum();
    fmt.Println(d, evalᴛ1);
    b.items = [3, 4, 5];
    update();
    var evalᴛ2 = d.Sum();
    fmt.Println(d, evalᴛ2);

    var all = positions(slice<nint>([6, 7]), new channel<ints>(1));
    fmt.Printf("%d %T %v\n"u8, len(all), all[len(all) - 1], all);

    var (zero, one) = made<ints, nint>(2, 8);
    fmt.Printf("%T %v %T %v\n"u8, zero, zero, one, one);
    fmt.Println(pass<ints, nint>(slice<nint>([1, 2])));

    var (f, err) = forward<ints, nint>(new boxжsource<nint>(b), false);
    fmt.Printf("%T %v %v\n"u8, f, f, err);
    (f, err) = forward<ints, nint>(new boxжsource<nint>(b), true);
    fmt.Println(f == nil, err);
    fmt.Println(tuples(new boxжsource<nint>(b), ref d), d);

    var (plain, _) = back<ints, nint>(d);
    fmt.Printf("%T %v\n"u8, plain, plain);
    fmt.Printf("%T %T\n"u8, convert<slice<nint>, ints, nint>(d), convert<ints, slice<nint>, nint>(plain));
    var evalᴛ3 = text<slice<byte>>("text");
    var evalᴛ4 = runes<slice<rune>>("héé");
    fmt.Println((@string)evalᴛ3, len(evalᴛ4));
    fmt.Println(share<ints, nint>(slice<nint>([1, 2]), 9), sum<ints>(slice<nint>([4, 5])), empty<ints, nint>(new boxжsource<nint>(Ꮡ(new box<nint>()))), empty<ints, nint>(new boxжsource<nint>(b)));
}

} // end main_package
