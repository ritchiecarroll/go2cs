namespace go.ForeignGenericInstantiations;

using sync = sync_package;
using time = time_package;

partial class lib_package {

partial struct Guarded<K, V> {
    /*embed*/ public sync_package.Mutex Mutex;
    public map<K, V> Items;
}

partial struct Stamp<T> {
    /*embed*/ public time_package.Duration Duration;
    public T Tag;
}

partial struct Base {
    internal nint n;
}

internal static nint Next⁔(/*this*/ ref Base b) {
    b.n++;
    return b.n;
}

partial struct Named<T> {
    /*embed*/ public Base Base;
    public T Value;
}

partial struct Own<T> {
    public T Value;
}

internal static nint Next⁔<T>(/*this*/ ref Own<T> o) { return 100; }

partial struct holder<T> {
    internal T v;
}

internal static void Set⁔<T>(/*this*/ ref holder<T> h, T v) { global::go.golib.GoValueAssign.CopyInto(ref h.v, v); }

internal static T Value⁔<T>(/*this*/ holder<T> h) { return h.v.ΔCopy(); }

public partial struct source<T> {
    /*embed*/ internal holder<T> holder;
    /*embed*/ public ж<Base> Base;
    public T Tag;
}

partial struct Defined<T> /*source<T>*/;

// Go method set entry for 'Defined.Next()', which source promotes from an embedded field; Defined is defined over it.
internal static nint Next⁔<T>(/*this*/ Defined<T> recvᴛ) => global::System.Runtime.CompilerServices.Unsafe.As<Defined<T>, source<T>>(ref recvᴛ).Base.Value.Next();

// Go method set entry for 'Defined.Set()', which source promotes from an embedded field; Defined is defined over it.
internal static void Set⁔<T>(/*this*/ ref Defined<T> recvᴛ, T v) => global::System.Runtime.CompilerServices.Unsafe.As<Defined<T>, source<T>>(ref recvᴛ).holder.Set(v);

// Go method set entry for 'Defined.Value()', which source promotes from an embedded field; Defined is defined over it.
internal static T Value⁔<T>(/*this*/ Defined<T> recvᴛ) => global::System.Runtime.CompilerServices.Unsafe.As<Defined<T>, source<T>>(ref recvᴛ).holder.Value();

public static ж<Defined<T>> NewDefined<T>(T tag) { return Ꮡ(new Defined<T>(new source<T>(Base: Ꮡ(new Base()), Tag: tag.ΔCopy()))); }

} // end lib_package
