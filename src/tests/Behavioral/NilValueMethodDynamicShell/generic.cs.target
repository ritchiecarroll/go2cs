namespace go;

using fmt = fmt_package;
using time = time_package;
using lib = global::go.go.nilvaluelib_package;
using System.Runtime.CompilerServices;
using nilvaluelib = global::go.go.nilvaluelib_package;

partial class main_package {

partial struct list /*[]nint*/;

internal static @string Name(this list l) { return fmt.Sprint("list ", len(l)); }

partial struct table /*map[@string, nint]*/;

internal static @string Name(this table t) { return fmt.Sprint("table ", len(t)); }

partial struct pair /*[2]nint*/;

internal static @string Name(this pair p) {
    p = p.Clone();

    return fmt.Sprint("pair ", p[1]);
}

partial struct number /*num:nint*/;

internal static @string Name(this number n) { return fmt.Sprint("number ", (nint)n); }

internal delegate @string action();

internal static partial @string Name(this action a) { return a(); }

partial struct generic<E> {
    internal E e;
}

internal static @string Name<E>(this generic<E> g) {
    g = g.ΔClone();

    return fmt.Sprint("generic ", (g.e.ΔCopy()).OrTypedNilOf());
}

partial struct byPointer {
    internal @string s;
}

internal static @string Name(this ж<byPointer> Ꮡp) {
    ref var p = ref Ꮡp.DerefOrNull();

    if (Ꮡp == nil) {
        return "nil byPointer";
    }
    return p.s;
}

partial struct embedsPointer {
    /*embed*/ internal ж<inner> inner;
}

partial struct embedsNamer {
    /*embed*/ internal namer namer;
}

partial struct overDerived /*derived*/;

// Go method set entry for 'overDerived.Name()', which derived promotes from an embedded field; overDerived is defined over it.
[global::go.GoPromoted(Depth = 1)] internal static @string Name(this overDerived recvᴛ) => global::System.Runtime.CompilerServices.Unsafe.As<overDerived, derived>(ref recvᴛ).@base.Name();

partial struct shadows {
    /*embed*/ internal inner inner;
}

internal static @string Name(this shadows s) { return "own "u8 + s.inner.Name(); }

partial interface ordered<T> {
    bool Less(T _);
    @string Name();
}

partial struct ord {
    internal nint n;
}

internal static bool Less(this ord o, ж<ord> Ꮡp) {
    ref var p = ref Ꮡp.DerefOrNull();

    return o.n < p.n;
}

internal static @string Name(this ord o) { return fmt.Sprint("ord ", o.n); }

partial interface pointerTo<E> {
    //  Type constraints: *E
    // Derived operators: none
    @string Name();
}

internal static partial @string nameOf<T>(T v)
    where T : namer
{ return v.Name(); }

internal static partial @string bound<T>(T v)
    where T : namer
{
    v = v.ΔCopy();

    var f = v.ΔCopy().Name;
    return f();
}

internal static partial @string through<T>(T v)
    where T : namer
{ return nameOf(v); }

internal static partial @string deferred<T>(T v)
    where T : namer { GoFrame ᒐ = default; try
{
    v = v.ΔCopy();

    defer(ᴛ0 => ᴛ0.Name(), v.ΔCopy(), ref ᒐ);
    return "body ran";
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); return default; } finally { ᒐ.Run(); } }

internal static partial @string smaller<T>(T a, T b)
    where T : ordered<T>
{
    a = a.ΔCopy();

    return fmt.Sprint(a.Less(b), " ", a.Name());
}

internal static partial @string eventOf<T>(T v)
    where T : eventer
{ return v.@event(); }
internal static partial @string textOf<T>(T v)
    where T : fmt.Stringer
{ return v.String(); }
internal static partial @string elementName<E, PΔpointerTo>(ж<E> p)
    /* where P : pointerTo[E] (erased: P renders as ж<E>) */
    where PΔpointerTo : struct, pointerToΔshape<ж<E>, E>
{ return PΔpointerTo.Name(p); }
internal static partial @string /*s*/ joined<T, TΔnamer>(params variadic<T> vsʗp)
    where TΔnamer : struct, namerΔshape<T>
{
    @string s = default;
    var vs = vsʗp.sslice();

    foreach (var (_, v) in range(vs)) {
        s += TΔnamer.Name(v) + ";"u8;
    }
    return s;
}

partial struct holder<T, TΔnamer>
    where TΔnamer : struct, namerΔshape<T>
{
    internal T v;
}

internal static partial @string text<T, TΔnamer>(this holder<T, TΔnamer> h)
    where TΔnamer : struct, namerΔshape<T>
{ return TΔnamer.Name(h.v); }

internal static void genericCalls() {
    @try("generic: struct", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("genericCalls.func1")] () => nameOf<innerжnamerᴾ>((ж<inner>)nil));
    @try("generic: slice", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("genericCalls.func2")] () => nameOf<listжnamerᴾ>((ж<list>)nil));
    @try("generic: map", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("genericCalls.func3")] () => nameOf<tableжnamerᴾ>((ж<table>)nil));
    @try("generic: array", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("genericCalls.func4")] () => nameOf<pairжnamerᴾ>(ж<pair>.NilBoxOfDims(2L)));
    @try("generic: number", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("genericCalls.func5")] () => nameOf<numberжnamerᴾ>((ж<number>)nil));
    @try("generic: func", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("genericCalls.func6")] () => nameOf<actionжnamerᴾ>((ж<action>)nil));
    @try("generic: generic struct", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("genericCalls.func7")] () => nameOf<genericжnamerᴾ<nint>>((ж<generic<nint>>)nil));
    @try("generic: pointer method", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("genericCalls.func8")] () => nameOf<byPointerжnamerᴾ>((ж<byPointer>)nil));
    @try("generic: promoted", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("genericCalls.func9")] () => nameOf<outerжnamerᴾ>((ж<outer>)nil));
    @try("generic: promoted through a pointer", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("genericCalls.func10")] () => nameOf<embedsPointerжnamerᴾ>((ж<embedsPointer>)nil));
    @try("generic: promoted through a nil pointer", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("genericCalls.func11")] () => nameOf<embedsPointerжnamerᴾ>(Ꮡ(new embedsPointer())));
    @try("generic: promoted from an interface", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("genericCalls.func12")] () => nameOf<embedsNamerжnamerᴾ>((ж<embedsNamer>)nil));
    @try("generic: defined over an embed", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("genericCalls.func13")] () => nameOf<overDerivedжnamerᴾ>((ж<overDerived>)nil));
    @try("generic: shadows its embed", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("genericCalls.func14")] () => nameOf<shadowsжnamerᴾ>((ж<shadows>)nil));
    @try("generic: method value", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("genericCalls.func15")] () => bound<innerжnamerᴾ>((ж<inner>)nil));
    @try("generic: through another", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("genericCalls.func16")] () => through<innerжnamerᴾ>((ж<inner>)nil));
    @try("generic: deferred", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("genericCalls.func17")] () => deferred<innerжnamerᴾ>((ж<inner>)nil));
    @try("generic: variadic", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("genericCalls.func18")] () => joined<ж<inner>, innerжnamerΔshape>(Ꮡ(new inner(1)), (ж<inner>)(nil)));
    @try("generic: constraint over itself", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("genericCalls.func19")] () => smaller<ordжordered>((ж<ord>)nil, Ꮡ(new ord(1))));
    @try("generic: pointer constraint", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("genericCalls.func20")] () => elementName<inner, innerжpointerToΔshape>((ж<inner>)nil));
    @try("generic: pointer constraint, pointer method", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("genericCalls.func21")] () => elementName<byPointer, byPointerжpointerToΔshape>((ж<byPointer>)nil));
    @try("generic: field", [GoFunc("genericCalls.func22")] () => new holder<ж<inner>, innerжnamerΔshape>().text());
    @try("generic: keyword name", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("genericCalls.func23")] () => eventOf<Kжeventerᴾ>((ж<K>)nil));
    @try("generic: standard library's type", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("genericCalls.func24")] () => textOf<TimeжStringerᴾ>((ж<time.Time>)nil));
    @try("generic: sibling package's type", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("genericCalls.func25")] () => callGeneric<Tжshowerᴾ>((ж<lib.T>)nil));
    @try("generic: sibling package's generic type", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("genericCalls.func26")] () => callGeneric<FGжshowerᴾ<nint>>((ж<lib.FG<nint>>)nil));
    @try("generic: sibling package's promoted", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("genericCalls.func27")] () => callGeneric<Dжshowerᴾ>((ж<lib.D>)nil));
    @try("generic: sibling package's pointer method", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("genericCalls.func28")] () => callGeneric<Pжshowerᴾ>((ж<lib.P>)nil));
    @try("generic: sibling package's function", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("genericCalls.func29")] () => lib.ShowAny<TжShowerᴾ>((ж<lib.T>)nil));
    @try("generic: sibling package's function, own type", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("genericCalls.func30")] () => lib.ShowAny<mineжShowerᴾ>((ж<mine>)nil));
    @try("generic: not nil", [GoFunc("genericCalls.func31")] () => fmt.Sprint(nameOf<innerжnamerᴾ>(Ꮡ(new inner(2))), " ", nameOf<listжnamerᴾ>(Ꮡ(new list(new nint[]{1}.slice()))), " ", nameOf<shadowsжnamerᴾ>(Ꮡ(new shadows(new inner(3)))), " ", smaller<ordжordered>(Ꮡ(new ord(1)), Ꮡ(new ord(2))), " ",
            elementName<inner, innerжpointerToΔshape>(Ꮡ(new inner(4))), " ", new holder<ж<inner>, innerжnamerΔshape>(Ꮡ(new inner(5))).text(), " ", eventOf<Kжeventerᴾ>(Ꮡ(new K(6))), " ", callGeneric<Tжshowerᴾ>(lib.NewT(7)), " ", lib.ShowAny<mineжShowerᴾ>(Ꮡ(new mine()))));
}

partial struct mine {
}

internal static @string Show(this mine _) { return "mine"; }

internal static partial @string callGeneric<S>(S s)
    where S : shower
{ return s.Show(); }

} // end main_package
