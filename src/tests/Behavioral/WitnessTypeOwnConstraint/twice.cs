namespace go;

using fmt = fmt_package;

partial class main_package {

partial interface source {
    nint Next();
    error Close();
}

partial interface sink {
    void Put(nint n);
    error Close();
}

partial interface pipe :
    source,
    sink
{
    new error Close();
}

partial interface deep :
    pipe,
    source,
    named
{
    new error Close();
}

partial interface named {
    @string Name();
    error Close();
}

partial interface respelled :
    source,
    sink
{
    new error Close();
}

partial interface converts<T> {
    T Convert(T _);
    error Close();
}

partial interface measures<T> {
    T Convert(T _);
    nint Len();
}

partial interface generic<T> :
    converts<T>,
    measures<T>
{
    new T Convert(T _);
}

partial struct queue {
    internal slice<nint> items;
    internal nint closed;
}

internal static nint Next(this ref queue q) {
    nint n = q.items[0];
    q.items = q.items[1..];
    return n;
}

internal static void Put(this ref queue q, nint n) { q.items = append(q.items, n); }

internal static error Close(this ref queue q) {
    q.closed++;
    return fmt.Errorf("closed %d"u8, q.closed);
}

internal static @string Name(this ref queue q) { return "queue"; }
internal static @string Convert(this ref queue q, @string s) { return s + "!"u8; }
internal static nint Len(this ref queue q) { return len(q.items); }

partial struct @fixed {
    internal nint n;
}

internal static nint Next(this @fixed f) { return f.n; }
internal static void Put(this @fixed f, nint _) { }
internal static error Close(this @fixed f) { return fmt.Errorf("fixed %d"u8, f.n); }

partial struct Δchannel<S, SΔpipe>
    where SΔpipe : struct, pipeΔshape<S>
{
    internal S s;
}

internal static partial error send<S, SΔpipe>(this Δchannel<S, SΔpipe> c, nint n)
    where SΔpipe : struct, pipeΔshape<S>
{
    c = c.ΔClone();

    SΔpipe.Put(c.s, n);
    return SΔpipe.Close(c.s);
}

internal static Func<error> closer<S, SΔpipe>(this ref Δchannel<S, SΔpipe> c)
    where SΔpipe : struct, pipeΔshape<S>
{
    var recvʗ1 = c.s.ΔReceiver();
    return [GoWrapper("(*channel[...]).closer.func1")] () => SΔpipe.Close(recvʗ1);
}

partial struct tunnel<S, SΔdeep, SΔpipe>
    where SΔdeep : struct, deepΔshape<S>
    where SΔpipe : struct, pipeΔshape<S>
{
    /*embed*/ internal Δchannel<S, SΔpipe> Δchannel;
    internal S other;
}

internal static partial @string all<S, SΔdeep, SΔpipe>(this tunnel<S, SΔdeep, SΔpipe> t)
    where SΔdeep : struct, deepΔshape<S>
    where SΔpipe : struct, pipeΔshape<S>
{
    t = t.ΔClone();

    return fmt.Sprint(t.send(1), SΔdeep.Close(t.other), SΔdeep.Name(t.other), t.Δchannel.closer()());
}

internal static partial error drain<S, SΔpipe>(S s)
    where SΔpipe : struct, pipeΔshape<S>
{
    s = s.ΔCopy();

    SΔpipe.Put(s, 7);
    _ = SΔpipe.Next(s);
    return onlySource<S, SΔpipe>(s);
}

internal static partial error onlySource<S, SΔsource>(S s)
    where SΔsource : struct, sourceΔshape<S>
{ return SΔsource.Close(s); }
internal static partial @string through<S, SΔdeep, SΔpipe>(S s)
    where SΔdeep : struct, deepΔshape<S>
    where SΔpipe : struct, pipeΔshape<S>
{
    s = s.ΔCopy();

    return fmt.Sprint(SΔdeep.Close(s), new tunnel<S, SΔdeep, SΔpipe>(new Δchannel<S, SΔpipe>(s.ΔCopy()), s.ΔCopy()).all(), drain<S, SΔpipe>(s));
}

internal static partial error redeclared<S>(S s)
    where S : respelled
{
    s = s.ΔCopy();

    s.Put(1);
    return s.Close();
}

internal static partial @string texts<S>(S s)
    where S : generic<@string>
{
    s = s.ΔCopy();

    return fmt.Sprint(s.Convert((@string)"q"), s.Len(), s.Close());
}

internal static void twice() {
    var q = Ꮡ(new queue());
    fmt.Println("twice", through<ж<queue>, queueжdeepΔshape, queueжpipeΔshape>(q));
    fmt.Println("twice", drain<ж<queue>, queueжpipeΔshape>(q), redeclared<queueжrespelledᴾ>(q), texts<queueжgenericᴾ>(q));
    fmt.Println("twice", drain<@fixed, pipeΔshapeOf<@fixed>>(new @fixed(4)), redeclared(new @fixed(5)), new Δchannel<@fixed, pipeΔshapeOf<@fixed>>(new @fixed(6)).send(1));
    fmt.Println("twice", drain<pipe, pipeΔshapeOf<pipe>>(new @fixed(7)), through<deep, deepΔshapeOf<deep>, pipeΔshapeOf<deep>>(new queueжdeep(q)), new Δchannel<pipe, pipeΔshapeOf<pipe>>(new queueжpipe(q)).send(2));
}

} // end main_package
