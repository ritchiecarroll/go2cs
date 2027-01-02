namespace go;

using fmt = fmt_package;
using System.Runtime.CompilerServices;
using System.Runtime.InteropServices;

partial class main_package {

partial interface @object<T> {
    //  Type constraints: *T
    // Derived operators: none
    void Set(@string s);
    @string Text();
}
partial interface @operator {
    @string Text();
}
partial interface @sealed {
    @string Text();
    nint Len();
}

partial struct @params {
    internal @string s;
}

internal static void Set(this ref @params p, @string s) { p.s = s; }
internal static @string Text(this ref @params p) { return "params "u8 + p.s; }

partial struct @event /*@string*/;

internal static @string Text(this @event e) { return "event "u8 + ((@string)e); }
internal static nint Len(this @event e) { return len(e); }

internal static partial T build<T, PΔobject>(@string s)
    /* where P : @object[T] (erased: P renders as ж<T>) */
    where PΔobject : struct, @objectΔshape<ж<T>, T>
{
    ref var v = ref heap(builtin.GoZero<T>(), out var Ꮡv);
    PΔobject.Set(Ꮡv, s);
    return v.ΔCopy();
}

internal static partial @string text<T, TΔoperator>(T v)
    where TΔoperator : struct, @operatorΔshape<T>
{ return TΔoperator.Text(v); }

internal static partial @string both<T, TΔsealed>(T v)
    where TΔsealed : struct, @sealedΔshape<T>
{
    v = v.ΔCopy();

    return fmt.Sprint(text<T, @operatorΔshapeViasealed<T, TΔsealed>>(v), TΔsealed.Len(v));
}

partial struct holder<T, TΔoperator>
    where TΔoperator : struct, @operatorΔshape<T>
{
    internal T v;
}

internal static partial @string Text<T, TΔoperator>(this holder<T, TΔoperator> h)
    where TΔoperator : struct, @operatorΔshape<T>
{ return "in "u8 + TΔoperator.Text(h.v); }

internal static partial @string /*s*/ put<T, TΔoperator>(this ж<holder<T, TΔoperator>> Ꮡh, T v)
    where TΔoperator : struct, @operatorΔshape<T> { @string s = default; GoFrame ᒐ = default; try
{
    v = v.ΔCopy();
    ref var h = ref Ꮡh.DerefOrNull();

    defer([MethodImpl(MethodImplOptions.NoInlining), GoFunc("(*holder[...]).put.func1")] () => {
        s = TΔoperator.Text(Ꮡh.Value.v);
    }, ref ᒐ);
    assign(ref h.v, v);
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } return s; }

partial struct @static {
}

internal static nint Size(this ref @static s) { return 0; }

[StructLayout(LayoutKind.Explicit, Size = 4)] partial struct @foreach {
    [FieldOffset(0)] /*embed*/ internal readonly @static @static;
    [FieldOffset(0)] internal int32 n;
}
[StructLayout(LayoutKind.Explicit, Size = 4)] partial struct @in {
    [FieldOffset(0)] internal readonly @static @params;
    [FieldOffset(0)] internal int32 n;
}
partial interface measured {
    nint Size();
}

partial struct @do {
    /*embed*/ internal @base @base;
    internal nint n;
}
partial struct @base {
    internal nint n;
}

internal static nint Inc(this ref @base b) {
    b.n++;
    return b.n;
}

internal static void shadowed() {
    var b = Ꮡ(new @do(n: 1));
    fmt.Println(b.Ꮡbase.Inc(), b.of(main_package.@do.Ꮡbase).Inc());
    var p = b.Ꮡbase;
    p.n = 5;

    var @do = Ꮡ(new @foreach(n: 2));
    var evalᴛ1 = @do.of(@foreach.Ꮡstatic).Size();
    fmt.Println(b.@base.n, evalᴛ1, @do.n);
}

internal static partial void composedNames() {
    ref var v = ref heap<@params>(build<@params, @paramsжobjectΔshape>("a"), out var Ꮡv);
    fmt.Println(v.Text(), text<ж<@params>, @paramsжoperatorΔshape>(Ꮡv), text<@event, @operatorΔshapeOf<@event>>((@event)(@string)"b"), both<@event, @sealedΔshapeOf<@event>>((@event)(@string)"cd"));
    var h = Ꮡ(new holder<ж<@params>, @paramsжoperatorΔshape>(Ꮡv));
    fmt.Println(h.Text(), h.put(Ꮡ(new @params("e"))), text<ж<holder<ж<@params>, @paramsжoperatorΔshape>>, @operatorΔshapeDyn<ж<holder<ж<@params>, @paramsжoperatorΔshape>>>>(h), text<holder<ж<@params>, @paramsжoperatorΔshape>, @operatorΔshapeOf<holder<ж<@params>, @paramsжoperatorΔshape>>>(h.Value), text<holder<@event, @operatorΔshapeOf<@event>>, @operatorΔshapeOf<holder<@event, @operatorΔshapeOf<@event>>>>(new holder<@event, @operatorΔshapeOf<@event>>((@string)"f")));

    ref var x = ref heap<@foreach>(out var Ꮡx);
    x = new @foreach(n: 1);
    ref var z = ref heap<@in>(out var Ꮡz);
    z = new @in(n: 3);
    fmt.Println(@foreach.Ꮡstatic(ref x).Size(), Ꮡx.of(@foreach.Ꮡstatic).Size(), @in.Ꮡparams(ref z).Size());
    @foreach.Ꮡstatic(ref x) = new @static();
    @in.Ꮡparams(ref z) = new @static();
    var q = Ꮡx;
    @foreach.Ꮡstatic(ref q.Value) = new @static();
    var size = Ꮡx.Ꮡstatic.Size;
    fmt.Println(q.Ꮡstatic.Size(), q.of(@foreach.Ꮡstatic).Size(), size(), ((measured)new foreachжmeasured(q)).Size(), ((measured)new staticжmeasured(Ꮡz.Ꮡparams)).Size(), x.n, z.n);

    shadowed();
}

} // end main_package
