namespace go;

using fmt = fmt_package;
using Δsync = sync_package;
using time = time_package;
using lib = ForeignGenericInstantiations.lib_package;
using ForeignGenericInstantiations;

partial class main_package {

partial struct counter {
    internal nint n;
}

internal static nint Add(this ref counter c, nint n) {
    c.n += n;
    return c.n;
}

internal static nint Get(this counter c) { return c.n; }

partial struct gbase<T> {
    /*embed*/ internal counter counter;
    internal T tag;
}

internal static nint Get<T>(this gbase<T> g) { return -1; }

partial struct gdefined<T> /*gbase<T>*/;

// Go method set entry for 'gdefined.Add()', which gbase promotes from an embedded field; gdefined is defined over it.
[global::go.GoPromoted(Depth = 1)] internal static nint Add<T>(this ref gdefined<T> recvᴛ, nint n) => global::System.Runtime.CompilerServices.Unsafe.As<gdefined<T>, gbase<T>>(ref recvᴛ).counter.Add(n);

// Go method set entry for 'gdefined.Get()', which gbase promotes from an embedded field; gdefined is defined over it.
[global::go.GoPromoted(Depth = 1)] internal static nint Get<T>(this gdefined<T> recvᴛ) => global::System.Runtime.CompilerServices.Unsafe.As<gdefined<T>, gbase<T>>(ref recvᴛ).counter.Get();

internal static (bool, nint) Tagged<T>(this ref gdefined<T> g, T t) {
    t = t.ΔCopy();

    var evalᴛ1 = g.counter.Add(1);
    return (AreEqual(g.tag, t), evalᴛ1);
}

partial interface getter {
    nint Get();
    nint Add(nint _);
}

internal static partial (bool, nint) use<T>(ж<gdefined<T>> Ꮡg, T t) { GoFrame ᒐ = default; try {
    t = t.ΔCopy();
    ref var g = ref Ꮡg.DerefOrNull();

    getter i = new gdefinedжgetter<T>(Ꮡg);
    i.Add(10);
    var recvʗ1 = Ꮡg.of(gdefined<T>.Ꮡcounter);
    var f = [GoWrapper("(*counter).Add-fm")] (nint p1) => recvʗ1.Add(p1);
    f(100);
    defer(Ꮡg.Add, (nint)1000, ref ᒐ);
    return g.Tagged(t);
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); return default; } finally { ᒐ.Run(); } }

partial struct labels<T, TΔStringer>
    where TΔStringer : struct, fmtꓸStringerΔshape<T>
{
    /*embed*/ internal ж<counter> counter;
    /*embed*/ public sync_package.RWMutex RWMutex;
    internal T item;
}

internal static partial @string Item<T, TΔStringer>(this labels<T, TΔStringer> l)
    where TΔStringer : struct, fmtꓸStringerΔshape<T>
{ return TΔStringer.String(l.item); }

partial struct tagged<T, TΔStringer> /*labels<T, TΔStringer>*/
    where TΔStringer : struct, fmtꓸStringerΔshape<T>;

// Go method set entry for 'tagged.Add()', which labels promotes from an embedded field; tagged is defined over it.
[global::go.GoPromoted(Depth = 1)] internal static nint Add<T, TΔStringer>(this tagged<T, TΔStringer> recvᴛ, nint n)
    where TΔStringer : struct, fmtꓸStringerΔshape<T> => global::System.Runtime.CompilerServices.Unsafe.As<tagged<T, TΔStringer>, labels<T, TΔStringer>>(ref recvᴛ).counter.Value.Add(n);

// Go method set entry for 'tagged.Get()', which labels promotes from an embedded field; tagged is defined over it.
[global::go.GoPromoted(Depth = 1)] internal static nint Get<T, TΔStringer>(this tagged<T, TΔStringer> recvᴛ)
    where TΔStringer : struct, fmtꓸStringerΔshape<T> => global::System.Runtime.CompilerServices.Unsafe.As<tagged<T, TΔStringer>, labels<T, TΔStringer>>(ref recvᴛ).counter.Value.Get();

// Go method set entry for 'tagged.Lock()', which labels promotes from an embedded field; tagged is defined over it.
[global::go.GoPromoted(Depth = 1)] internal static void Lock<T, TΔStringer>(this ж<tagged<T, TΔStringer>> Ꮡrecvᴛ)
    where TΔStringer : struct, fmtꓸStringerΔshape<T> => Ꮡrecvᴛ.Reinterpret<tagged<T, TΔStringer>, labels<T, TΔStringer>>().of(labels<T, TΔStringer>.ᏑRWMutex).Lock();

// Go method set entry for 'tagged.RLock()', which labels promotes from an embedded field; tagged is defined over it.
[global::go.GoPromoted(Depth = 1)] internal static void RLock<T, TΔStringer>(this ж<tagged<T, TΔStringer>> Ꮡrecvᴛ)
    where TΔStringer : struct, fmtꓸStringerΔshape<T> => Ꮡrecvᴛ.Reinterpret<tagged<T, TΔStringer>, labels<T, TΔStringer>>().of(labels<T, TΔStringer>.ᏑRWMutex).RLock();

// Go method set entry for 'tagged.RLocker()', which labels promotes from an embedded field; tagged is defined over it.
[global::go.GoPromoted(Depth = 1)] internal static Δsync.Locker RLocker<T, TΔStringer>(this ж<tagged<T, TΔStringer>> Ꮡrecvᴛ)
    where TΔStringer : struct, fmtꓸStringerΔshape<T> => Ꮡrecvᴛ.Reinterpret<tagged<T, TΔStringer>, labels<T, TΔStringer>>().of(labels<T, TΔStringer>.ᏑRWMutex).RLocker();

// Go method set entry for 'tagged.RUnlock()', which labels promotes from an embedded field; tagged is defined over it.
[global::go.GoPromoted(Depth = 1)] internal static void RUnlock<T, TΔStringer>(this ж<tagged<T, TΔStringer>> Ꮡrecvᴛ)
    where TΔStringer : struct, fmtꓸStringerΔshape<T> => Ꮡrecvᴛ.Reinterpret<tagged<T, TΔStringer>, labels<T, TΔStringer>>().of(labels<T, TΔStringer>.ᏑRWMutex).RUnlock();

// Go method set entry for 'tagged.TryLock()', which labels promotes from an embedded field; tagged is defined over it.
[global::go.GoPromoted(Depth = 1)] internal static bool TryLock<T, TΔStringer>(this ж<tagged<T, TΔStringer>> Ꮡrecvᴛ)
    where TΔStringer : struct, fmtꓸStringerΔshape<T> => Ꮡrecvᴛ.Reinterpret<tagged<T, TΔStringer>, labels<T, TΔStringer>>().of(labels<T, TΔStringer>.ᏑRWMutex).TryLock();

// Go method set entry for 'tagged.TryRLock()', which labels promotes from an embedded field; tagged is defined over it.
[global::go.GoPromoted(Depth = 1)] internal static bool TryRLock<T, TΔStringer>(this ж<tagged<T, TΔStringer>> Ꮡrecvᴛ)
    where TΔStringer : struct, fmtꓸStringerΔshape<T> => Ꮡrecvᴛ.Reinterpret<tagged<T, TΔStringer>, labels<T, TΔStringer>>().of(labels<T, TΔStringer>.ᏑRWMutex).TryRLock();

// Go method set entry for 'tagged.Unlock()', which labels promotes from an embedded field; tagged is defined over it.
[global::go.GoPromoted(Depth = 1)] internal static void Unlock<T, TΔStringer>(this ж<tagged<T, TΔStringer>> Ꮡrecvᴛ)
    where TΔStringer : struct, fmtꓸStringerΔshape<T> => Ꮡrecvᴛ.Reinterpret<tagged<T, TΔStringer>, labels<T, TΔStringer>>().of(labels<T, TΔStringer>.ᏑRWMutex).Unlock();

internal static partial @string Text<T, TΔStringer>(this ref tagged<T, TΔStringer> t)
    where TΔStringer : struct, fmtꓸStringerΔshape<T>
{ return TΔStringer.String(t.item); }

partial struct wrapped {
    /*embed*/ internal tagged<time_package.Month, timeꓸMonthᴠfmtꓸStringerΔshape> tagged;
}

partial struct plain {
    /*embed*/ internal counter counter;
}

partial struct phantom<T> /*plain*/;

// Go method set entry for 'phantom.Add()', which plain promotes from an embedded field; phantom is defined over it.
[global::go.GoPromoted(Depth = 1)] internal static nint Add<T>(this ref phantom<T> recvᴛ, nint n) => global::System.Runtime.CompilerServices.Unsafe.As<phantom<T>, plain>(ref recvᴛ).counter.Add(n);

// Go method set entry for 'phantom.Get()', which plain promotes from an embedded field; phantom is defined over it.
[global::go.GoPromoted(Depth = 1)] internal static nint Get<T>(this phantom<T> recvᴛ) => global::System.Runtime.CompilerServices.Unsafe.As<phantom<T>, plain>(ref recvᴛ).counter.Get();

partial struct chain<K, T> /*cache<K, map<K, T>>*/;

// Go method set entry for 'chain.Lock()', which cache promotes from an embedded field; chain is defined over it.
[global::go.GoPromoted(Depth = 1)] internal static void Lock<K, T>(this ж<chain<K, T>> Ꮡrecvᴛ) => Ꮡrecvᴛ.Reinterpret<chain<K, T>, cache<K, map<K, T>>>().of(cache<K, map<K, T>>.ᏑMutex).Lock();

// Go method set entry for 'chain.TryLock()', which cache promotes from an embedded field; chain is defined over it.
[global::go.GoPromoted(Depth = 1)] internal static bool TryLock<K, T>(this ж<chain<K, T>> Ꮡrecvᴛ) => Ꮡrecvᴛ.Reinterpret<chain<K, T>, cache<K, map<K, T>>>().of(cache<K, map<K, T>>.ᏑMutex).TryLock();

// Go method set entry for 'chain.Unlock()', which cache promotes from an embedded field; chain is defined over it.
[global::go.GoPromoted(Depth = 1)] internal static void Unlock<K, T>(this ж<chain<K, T>> Ꮡrecvᴛ) => Ꮡrecvᴛ.Reinterpret<chain<K, T>, cache<K, map<K, T>>>().of(cache<K, map<K, T>>.ᏑMutex).Unlock();

partial struct chained<T> /*chain<@string, T>*/;

// Go method set entry for 'chained.Lock()', which chain promotes from an embedded field; chained is defined over it.
[global::go.GoPromoted(Depth = 1)] internal static void Lock<T>(this ж<chained<T>> Ꮡrecvᴛ) => Ꮡrecvᴛ.Reinterpret<chained<T>, chain<@string, T>>().of(chain<@string, T>.ᏑMutex).Lock();

// Go method set entry for 'chained.TryLock()', which chain promotes from an embedded field; chained is defined over it.
[global::go.GoPromoted(Depth = 1)] internal static bool TryLock<T>(this ж<chained<T>> Ꮡrecvᴛ) => Ꮡrecvᴛ.Reinterpret<chained<T>, chain<@string, T>>().of(chain<@string, T>.ᏑMutex).TryLock();

// Go method set entry for 'chained.Unlock()', which chain promotes from an embedded field; chained is defined over it.
[global::go.GoPromoted(Depth = 1)] internal static void Unlock<T>(this ж<chained<T>> Ꮡrecvᴛ) => Ꮡrecvᴛ.Reinterpret<chained<T>, chain<@string, T>>().of(chain<@string, T>.ᏑMutex).Unlock();

internal partial interface total_T<E> /*dyn*/ :
    getter
{
    //  Type constraints: *E
    // Derived operators: none
}

internal static partial nint total<E, TΔtotal_T>(nint n)
    /* where T : total_T<E> (erased: T renders as ж<E>) */
    where TΔtotal_T : struct, total_TΔshape<ж<E>, E>
{
    ref var e = ref heap(builtin.GoZero<E>(), out var Ꮡe);
    TΔtotal_T.Add(Ꮡe, n);
    return TΔtotal_T.Get(Ꮡe);
}

// Hoisted @string literals (single allocation; Go keeps these in RODATA)
private static readonly @string tagˢ = "tag"u8;
private static readonly @string libˢ = "lib"u8;

internal static partial void definedTypes() {
    ref var g = ref heap(new gdefined<@string>(), out var Ꮡg);
    ref var h = ref heap(new gdefined<float64>(), out var Ꮡh);
    g.tag = "t";
    var add = Ꮡg.Add;
    
    var gʗ1 = g;
    var get = [GoWrapper("counter.Get-fm")] () => gʗ1.Get();
    add(1);
    Ꮡg.of(gdefined<@string>.Ꮡcounter).Add(1);
    fmt.Println(add(1), get(), g.Get(), ((gbase<@string>)g).Get(), ((Func<gdefined<@string>, nint>)(main_package.Get))(g), ((Func<ж<gdefined<@string>>, nint, nint>)(main_package.Add))(Ꮡg, 5));
    var (ᴛ1, ᴛ2) = use(Ꮡg, (@string)"t");
    fmt.Println(ᴛ1, ᴛ2);
    var (ᴛ3, ᴛ4) = use(Ꮡh, 1.5D);
    fmt.Println(ᴛ3, ᴛ4);
    any any1 = Ꮡg;
    var (i, ok) = any1._<getter>(ᐧ);
    fmt.Println(ok, i.Get(), h.Get());
    (_, ok) = ((any)g)._<getter>(ᐧ);
    fmt.Println(ok);

    ref var t = ref heap<tagged<time.Month, timeꓸMonthᴠfmtꓸStringerΔshape>>(new tagged<time.Month, timeꓸMonthᴠfmtꓸStringerΔshape>(new labels<time.Month, timeꓸMonthᴠfmtꓸStringerΔshape>(counter: Ꮡ(new counter(5)), item: time.May)), out var Ꮡt);
    i = t;
    i.Add(2);
    Δsync.Locker l = new taggedжLocker<time_package.Month, timeꓸMonthᴠfmtꓸStringerΔshape>(Ꮡt);
    l.Lock();
    fmt.Println(Ꮡt.of(tagged<time.Month, timeꓸMonthᴠfmtꓸStringerΔshape>.ᏑRWMutex).TryRLock(), t.Get(), t.Text(), t.counter.n);
    l.Unlock();
    ref var w = ref heap<wrapped>(new wrapped(t), out var Ꮡw);
    i = new wrappedжgetter(Ꮡw);
    fmt.Println(w.Get(), i.Add(3), Ꮡw.of(wrapped.Ꮡtagged).Text(), Ꮡw.of(wrapped.ᏑRWMutex).TryLock(), ((labels<time.Month, timeꓸMonthᴠfmtꓸStringerΔshape>)w.tagged).Item());

    ref var p = ref heap(new phantom<nint>(), out var Ꮡp);
    Ꮡp.of(phantom<nint>.Ꮡcounter).Add(3);
    i = new phantomжgetter<nint>(Ꮡp);
    fmt.Println(i.Get(), total<phantom<bool>, phantomжtotal_TΔshape<bool>>(4), total<gdefined<nint>, gdefinedжtotal_TΔshape<nint>>(5));
    ref var c = ref heap(new chained<nint>(), out var Ꮡc);
    locked(new chainedжLocker<nint>(Ꮡc), [GoFunc("definedTypes.func1")] () => {
        Ꮡc.Value.items = new map<@string, map<@string, nint>>{["a"] = new map<@string, nint>{["b"] = 1}};
    });
    var evalᴛ1 = Ꮡc.of(chained<nint>.ᏑMutex).TryLock();
    fmt.Println(c.items, evalᴛ1);

    var o = lib.NewDefined(tagˢ);
    o.Set(libˢ);
    var n = ((nexter)new lib_Definedжnexter(o));
    
    var oʗ1 = o;
    var set = [GoWrapper("(*holder[...]).Set-fm", "ForeignGenericInstantiations/lib", TypeArguments = "string")] (@string p1) => oʗ1.Set(p1);
    set(o.Value() + "!"u8);
    fmt.Println(n.Next(), n.Next(), o.Value(), o.Tag);
}

} // end main_package
