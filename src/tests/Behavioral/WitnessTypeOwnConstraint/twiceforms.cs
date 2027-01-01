namespace go;

using fmt = fmt_package;
using lib = WitnessTypeOwnConstraint.lib_package;
using WitnessTypeOwnConstraint;
using ꓸꓸꓸstring = variadic<@string>;

partial class main_package {

partial interface sender {
    (nint, error) Send(@string to, params ꓸꓸꓸstring wordsʗp);
    @string Name();
}

partial interface sender2 {
    (nint, error) Send(@string to, params ꓸꓸꓸstring wordsʗp);
    nint Size();
}

partial interface sender3 {
    (nint, error) Send(@string to, params ꓸꓸꓸstring wordsʗp);
    @string Mark();
}

partial interface twoSenders :
    sender,
    sender2
{
    new (nint, error) Send(@string to, params ꓸꓸꓸstring wordsʗp);
}

partial interface threeSenders :
    sender,
    sender2,
    sender3,
    lib.Marked
{
    new (nint, error) Send(@string to, params ꓸꓸꓸstring wordsʗp);
    new @string Mark();
    new nint Size();
}

partial interface foreignSender :
    sender,
    lib.Sender
{
    new (nint, error) Send(@string to, params ꓸꓸꓸstring wordsʗp);
}

partial interface foreignTwo :
    lib.Sender,
    lib.Stamped,
    sender3
{
    new @string Mark();
    new (nint, error) Send(@string to, params ꓸꓸꓸstring wordsʗp);
}

partial interface maps<K, V> {
    (V, bool) Find(K _);
    nint Len();
}

partial interface finds<V> {
    (V, bool) Find(@string _);
    @string Name();
}

partial interface genericTwo<V> :
    maps<@string, V>,
    finds<V>
{
    new (V, bool) Find(@string _);
}

partial interface wider :
    sender,
    lib.Sender
{
    new (nint, error) Send(@string to, params ꓸꓸꓸstring wordsʗp);
}

partial interface embedsOther :
    sender,
    wider
{
}

partial struct two<S, SΔtwoSenders>
    where SΔtwoSenders : struct, twoSendersΔshape<S>
{
    internal S s;
}
partial struct three<S, SΔthreeSenders>
    where SΔthreeSenders : struct, threeSendersΔshape<S>
{
    internal S s;
}
partial struct foreign<S, SΔforeignSender>
    where SΔforeignSender : struct, foreignSenderΔshape<S>
{
    internal S s;
}
partial struct foreign2<S, SΔforeignTwo>
    where SΔforeignTwo : struct, foreignTwoΔshape<S>
{
    internal S s;
}
partial struct lookup<V, S, SΔgenericTwo>
    where SΔgenericTwo : struct, genericTwoΔshape<S, V>
{
    internal S s;
}
partial struct embeds<S, SΔembedsOther>
    where SΔembedsOther : struct, embedsOtherΔshape<S>
{
    internal S s;
}

internal static partial @string go1<S, SΔtwoSenders>(this two<S, SΔtwoSenders> x, params ꓸꓸꓸstring wʗp)
    where SΔtwoSenders : struct, twoSendersΔshape<S>
{
    var w = wʗp;
    x = x.ΔClone();

    var (n, err) = SΔtwoSenders.Send(x.s, "two"u8, w.ꓸꓸꓸ);
    return fmt.Sprint(n, err, SΔtwoSenders.Size(x.s));
}
internal static partial @string go1<S, SΔthreeSenders>(this three<S, SΔthreeSenders> x)
    where SΔthreeSenders : struct, threeSendersΔshape<S>
{
    x = x.ΔClone();

    var recvʗ1 = x.s.ΔReceiver();
    Funcꓸꓸꓸ<@string, @string, (nint, error)> send = [GoWrapper("three[...].go1.func1")] (@string p1, params ꓸꓸꓸstring p2) => SΔthreeSenders.Send(recvʗ1, p1, p2);
    var (n, err) = send("three", "a", "b");
    return fmt.Sprint(n, err, SΔthreeSenders.Mark(x.s));
}

internal static partial @string go1<S, SΔforeignSender>(this foreign<S, SΔforeignSender> x)
    where SΔforeignSender : struct, foreignSenderΔshape<S>
{
    x = x.ΔClone();

    var (n, err) = SΔforeignSender.Send(x.s, "foreign");
    return fmt.Sprint(n, err, SΔforeignSender.Len(x.s));
}

internal static partial @string go1<S, SΔforeignTwo>(this foreign2<S, SΔforeignTwo> x)
    where SΔforeignTwo : struct, foreignTwoΔshape<S>
{
    x = x.ΔClone();

    var (n, _) = SΔforeignTwo.Send(x.s, "foreign2", "c");
    return fmt.Sprint(n, SΔforeignTwo.Mark(x.s), SΔforeignTwo.Label(x.s));
}
internal static partial @string go1<V, S, SΔgenericTwo>(this lookup<V, S, SΔgenericTwo> x)
    where SΔgenericTwo : struct, genericTwoΔshape<S, V>
{
    x = x.ΔClone();

    var (v, ok) = SΔgenericTwo.Find(x.s, (@string)"k");
    return fmt.Sprintf("%T %v %v %s"u8, (v.ΔCopy()).OrTypedNilOf(), (v).OrTypedNilOf(), ok, SΔgenericTwo.Name(x.s));
}
internal static partial @string go1<S, SΔembedsOther>(this embeds<S, SΔembedsOther> x)
    where SΔembedsOther : struct, embedsOtherΔshape<S>
{
    x = x.ΔClone();

    var (n, err) = SΔembedsOther.Send(x.s, "embeds", "d");
    return fmt.Sprint(n, err, SΔembedsOther.Name(x.s));
}

partial struct post {
    internal slice<@string> sent;
}

internal static (nint, error) Send(this ref post p, @string to, params ꓸꓸꓸstring wordsʗp) {
    var words = wordsʗp.sslice();

    p.sent = appendꓸꓸꓸ(p.sent, words);
    return (len(p.sent), fmt.Errorf("to %s"u8, to));
}
internal static @string Name(this ref post p) { return "post"; }
internal static @string Label(this ref post p) { return "label"; }
internal static nint Size(this ref post p) { return len(p.sent); }
internal static nint Len(this ref post p) { return -len(p.sent); }
internal static @string Mark(this ref post p) { return "mark"; }
internal static (nint, bool) Find(this ref post p, @string k) { return (len(k), true); }

partial struct card /*@string*/;

internal static (nint, error) Send(this card c, @string to, params ꓸꓸꓸstring wordsʗp) {
    var words = wordsʗp.sslice();

    return (len(words), default);
}

internal static @string Name(this card c) { return (@string)c; }
internal static @string Label(this card c) { return "card"; }
internal static nint Size(this card c) { return len(c); }
internal static nint Len(this card c) { return 1; }
internal static @string Mark(this card c) { return "!"; }
internal static (slice<@string>, bool) Find(this card c, @string k) { return (slice<@string>([k, (@string)c]), false); }

internal partial interface forms_S /*dyn*/ :
    threeSenders,
    foreignTwo,
    foreignSender,
    embedsOther
{
    new nint Len();
    new @string Mark();
    new (nint, error) Send(@string to, params ꓸꓸꓸstring wordsʗp);
    new nint Size();
}

internal static void forms<S, SΔforms_S, SΔembedsOther, SΔforeignSender, SΔforeignTwo, SΔthreeSenders, SΔtwoSenders, SΔlibꓸStamped>(@string name, S s)
    where SΔforms_S : struct, forms_SΔshape<S>
    where SΔembedsOther : struct, embedsOtherΔshape<S>
    where SΔforeignSender : struct, foreignSenderΔshape<S>
    where SΔforeignTwo : struct, foreignTwoΔshape<S>
    where SΔthreeSenders : struct, threeSendersΔshape<S>
    where SΔtwoSenders : struct, twoSendersΔshape<S>
    where SΔlibꓸStamped : struct, lib.StampedΔshape<S>
{
    s = s.ΔCopy();

    fmt.Println(name, new two<S, SΔtwoSenders>(s.ΔCopy()).go1("x", "y"), new two<S, SΔtwoSenders>(s.ΔCopy()).go1());
    fmt.Println(name, new three<S, SΔthreeSenders>(s.ΔCopy()).go1());
    fmt.Println(name, new foreign<S, SΔforeignSender>(s.ΔCopy()).go1());
    fmt.Println(name, new foreign2<S, SΔforeignTwo>(s.ΔCopy()).go1());
    fmt.Println(name, new embeds<S, SΔembedsOther>(s.ΔCopy()).go1());
    fmt.Println(name, lib.Sealed<S, SΔlibꓸStamped>(s).Text(), new lib.Seal<S, SΔlibꓸStamped>(ΔS: s.ΔCopy()).Text());
}

internal static void twiceForms() {
    var p = Ꮡ(new post());
    fmt.Println("pointer", new two<ж<post>, postжtwoSendersΔshape>(p).go1("x", "y"), new three<ж<post>, postжthreeSendersΔshape>(p).go1(), new foreign<ж<post>, postжforeignSenderΔshape>(p).go1(), new foreign2<ж<post>, postжforeignTwoΔshape>(p).go1(), new embeds<ж<post>, postжembedsOtherΔshape>(p).go1());
    fmt.Println("pointer", new lookup<nint, ж<post>, postжgenericTwoΔshape>(p).go1(), lib.Sealed<ж<post>, lib.StampedΔshapeDyn<ж<post>>>(p).Text());
    card c = (card)(@string)"c";
    fmt.Println("value", new two<card, twoSendersΔshapeOf<card>>(c).go1("x", "y"), new three<card, threeSendersΔshapeOf<card>>(c).go1(), new foreign<card, foreignSenderΔshapeOf<card>>(c).go1(), new foreign2<card, foreignTwoΔshapeOf<card>>(c).go1(), new embeds<card, embedsOtherΔshapeOf<card>>(c).go1());
    fmt.Println("value", new lookup<slice<@string>, card, genericTwoΔshapeOf<card, slice<@string>>>(c).go1(), lib.Sealed<card, lib.StampedΔshapeDyn<card>>(c).Text());
    forms<ж<post>, postжforms_SΔshape, postжembedsOtherΔshape, postжforeignSenderΔshape, postжforeignTwoΔshape, postжthreeSendersΔshape, postжtwoSendersΔshape, lib.StampedΔshapeDyn<ж<post>>>("forms pointer", p);
    forms<card, forms_SΔshapeOf<card>, embedsOtherΔshapeOf<card>, foreignSenderΔshapeOf<card>, foreignTwoΔshapeOf<card>, threeSendersΔshapeOf<card>, twoSendersΔshapeOf<card>, lib.StampedΔshapeDyn<card>>("forms value", c);
}

} // end main_package
