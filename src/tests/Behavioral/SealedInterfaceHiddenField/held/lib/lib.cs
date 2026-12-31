namespace go.SealedInterfaceHiddenField.held;

using fmt = fmt_package;

partial class lib_package {

partial interface I {
    @string m();
}
partial interface impl {
    @string m();
}
partial struct a {
    internal @string s;
}

internal static @string m⁔(/*this*/ a x) { return "a."u8 + x.s; }

partial struct T {
    /*embed*/ internal impl impl;
}

public static T NewT(@string s) { return new T(new a(s)); }

public static partial @string CallM(I i) { return i.m(); }

partial interface J<E> {
    E g();
}
partial struct Box<E> {
    public E V;
}

internal static E g⁔<E>(/*this*/ Box<E> b) { return b.V.ΔCopy(); }
internal static @string m⁔<E>(/*this*/ ref Box<E> b) { return fmt.Sprint("box ", (b.V.ΔCopy()).OrTypedNilOf()); }
public static partial E CallG<E>(J<E> j) { return j.g(); }
public static partial @string F<X>(X x)
    where X : I
{ return x.m(); }

partial interface getter<T> {
    T get();
}
partial interface Getter<T> {
    T get();
}
partial struct gv<T> {
    internal T v;
}

internal static T get⁔<T>(/*this*/ gv<T> g) { return g.v.ΔCopy(); }

partial struct H<T> {
    /*embed*/ internal getter<T> getter;
}

// Go method set entry for the promoted 'getter.get()' - provided ONLY by the embedded
// interface field in *H's method set; see the pointer-only satisfaction record.
internal static T get⁔<T>(/*this*/ H<T> recvᴛ) => recvᴛ.getter.get();

public static H<T> NewH<T>(T v) { return new H<T>(new gv<T>(v.ΔCopy())); }
public static partial T Get<T>(Getter<T> g) { return g.get(); }

} // end lib_package
