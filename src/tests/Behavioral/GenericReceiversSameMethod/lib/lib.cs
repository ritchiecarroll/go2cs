namespace go.GenericReceiversSameMethod;

partial class lib_package {

partial interface Set<V> {
    /*<-*/channel<V> Iter();
    /*<-*/channel<V> Send();
    [return: GoSigDims("func()([2])")] array<V> Pair([GoArrayDims(2)] array<V> _);
}

partial struct Δsafe<V> {
    internal slice<V> v;
}

partial struct @unsafe<V> {
    internal slice<V> v;
}

public static Set<V> Safe<V>(params variadic<V> vʗp) {
    var v = vʗp.slice();

    return new ΔsafeжSet<V>(Ꮡ(new Δsafe<V>(v)));
}

public static Set<V> Unsafe<V>(params variadic<V> vʗp) {
    var v = vʗp.slice();

    return new unsafeжSet<V>(Ꮡ(new @unsafe<V>(v)));
}

internal static partial /*<-*/channel<V> Iter⁔<V>(/*this*/ ж<Δsafe<V>> Ꮡs) {
    var c = new channel<V>(0);

    var cʗ1 = c;
    goǃ([GoFunc("(*safe[...]).Iter.func1")] () => {
        foreach (var (_, vᴛ1) in range(Ꮡs.Value.v)) {
            var e = vᴛ1.ΔCopy();

            cʗ1.ᐸꟷ(e.ΔCopy());
        }

        close(cʗ1);
    });

    return c.AsRecvOnly();
}

internal static partial /*<-*/channel<V> Iter⁔<V>(/*this*/ ж<@unsafe<V>> Ꮡu) {
    var c = new channel<V>(0);

    var cʗ1 = c;
    goǃ([GoFunc("(*unsafe[...]).Iter.func1")] () => {
        foreach (var (_, vᴛ1) in range(Ꮡu.Value.v)) {
            var e = vᴛ1.ΔCopy();

            cʗ1.ᐸꟷ(e.ΔCopy());
        }

        close(cʗ1);
    });

    return c.AsRecvOnly();
}

internal static /*<-*/channel<V> Send⁔<V>(/*this*/ ref Δsafe<V> s) { return send(s.v); }

internal static /*<-*/channel<V> Send⁔<V>(/*this*/ ref @unsafe<V> u) { return send(u.v); }

internal static void Fill⁔<V>(/*this*/ ref Δsafe<V> s, channel/*<-*/<V> c, /*[2]*/ array<V> a) {
    a = a.Clone();

    c.ᐸꟷ(a[1].ΔCopy());
}

internal static void Fill⁔<V>(/*this*/ ref @unsafe<V> u, channel<V> c, /*[3]*/ array<V> a) {
    a = a.Clone();

    c.ᐸꟷ(a[2].ΔCopy());
}

internal static /*[2]*/ array<V> Pair⁔<V>(/*this*/ ref Δsafe<V> s, /*[2]*/ array<V> a) {
    a = a.Clone();

    return a.Clone();
}

internal static /*[2]*/ array<V> Pair⁔<V>(/*this*/ ref @unsafe<V> u, /*[2]*/ array<V> a) {
    a = a.Clone();

    return array<V>([a[1].ΔCopy(), a[0].ΔCopy()]);
}

public static slice<any> Exprs<V>() {
    return [global::go.golib.DeclaredType.Of<Func<ж<Δsafe<V>>, /*<-*/channel<V>>>(((Func<ж<Δsafe<V>>, /*<-*/channel<V>>)(lib_package.Iter⁔)), typeof(Func<ж<Δsafe<V>>, global::go.golib.RecvChanᴅ<V>>)), global::go.golib.DeclaredType.Of<Func<ж<@unsafe<V>>, /*<-*/channel<V>>>(((Func<ж<@unsafe<V>>, /*<-*/channel<V>>)(lib_package.Iter⁔)), typeof(Func<ж<@unsafe<V>>, global::go.golib.RecvChanᴅ<V>>)), global::go.golib.DeclaredType.Of<Func<ж<Δsafe<V>>, /*<-*/channel<V>>>(((Func<ж<Δsafe<V>>, /*<-*/channel<V>>)(libᴛΔsafe.Send)), typeof(Func<ж<Δsafe<V>>, global::go.golib.RecvChanᴅ<V>>)), global::go.golib.DeclaredType.Of<Func<ж<@unsafe<V>>, /*<-*/channel<V>>>(((Func<ж<@unsafe<V>>, /*<-*/channel<V>>)(libᴛunsafe.Send)), typeof(Func<ж<@unsafe<V>>, global::go.golib.RecvChanᴅ<V>>)), global::go.golib.DeclaredType.Of<Action<ж<Δsafe<V>>, channel/*<-*/<V>, array<V>>>(((Action<ж<Δsafe<V>>, channel/*<-*/<V>, array<V>>)(libᴛΔsafe.Fill)), typeof(Action<ж<Δsafe<V>>, global::go.golib.SendChanᴅ<V>, array<V>>)), ((Action<ж<@unsafe<V>>, channel<V>, array<V>>)(libᴛunsafe.Fill)), ((Func<ж<Δsafe<V>>, array<V>, array<V>>)(libᴛΔsafe.Pair)), ((Func<ж<@unsafe<V>>, array<V>, array<V>>)(libᴛunsafe.Pair))];
}

internal static /*<-*/channel<V> send<V>(slice<V> v) {
    var c = new channel<V>(len(v));

    foreach (var (_, vᴛ1) in range(v)) {
        var e = vᴛ1.ΔCopy();

        c.ᐸꟷ(e.ΔCopy());
    }

    close(c);

    return c.AsRecvOnly();
}

} // end lib_package
