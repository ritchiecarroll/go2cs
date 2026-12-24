namespace go.GenericValueHomeWitness;

using maps = maps_package;
using slices = slices_package;

partial class dirty_package {

partial interface Cloneable<T> {
    T Clone();
}

partial struct CloneableMap<K, V> /*map[K, V]*/;

internal static CloneableMap<K, V> Clone⁔<K, V>(/*this*/ CloneableMap<K, V> m) { return maps.Clone<CloneableMap<K, V>, K, V>(m); }

partial struct List<E> {
    public slice<E> Elems;
}

internal static slice<E> Clone⁔<E>(/*this*/ List<E> l) { return slices.Clone<slice<E>, E>(l.Elems); }

partial struct Map<K, V, VΔCloneable>
    where VΔCloneable : struct, CloneableΔshape<V, V>
{
    internal map<K, V> @base;
    internal map<K, V> dirty;
}

public static ж<Map<K, V, VΔCloneable>> NewMap<K, V, VΔCloneable>(map<K, V> @base)
    where VΔCloneable : struct, CloneableΔshape<V, V>
{
    return Ꮡ(new Map<K, V, VΔCloneable>(@base: @base, dirty: new map<K, V>{}));
}

internal static (V, bool) Get⁔<K, V, VΔCloneable>(/*this*/ ref Map<K, V, VΔCloneable> d, K k)
    where VΔCloneable : struct, CloneableΔshape<V, V>
{
    var (vΔ1, okΔ1) = d.dirty[k, ꟷ].ΔCopy(); if (okΔ1) {
        return (vΔ1, true);
    }
    var (v, ok) = d.@base[k, ꟷ].ΔCopy();
    return (v, ok);
}

internal static partial void Change⁔<K, V, VΔCloneable>(/*this*/ ref Map<K, V, VΔCloneable> d, K k, Action<V> apply)
    where VΔCloneable : struct, CloneableΔshape<V, V>
{
    k = k.ΔCopy();

    var (v, ok) = d.dirty[k, ꟷ].ΔCopy();
    if (!ok) {
        v = VΔCloneable.Clone(d.@base[k]);
        d.dirty[k] = v.ΔCopy();
    }
    apply(v);
}

partial struct Holder<T, U, TΔCloneable>
    where TΔCloneable : struct, CloneableΔshape<T, U>
{
    public T V;
}

internal static partial U Copy⁔<T, U, TΔCloneable>(/*this*/ Holder<T, U, TΔCloneable> h)
    where TΔCloneable : struct, CloneableΔshape<T, U>
{ return TΔCloneable.Clone(h.V); }

public static ж<Map<@string, CloneableMap<@string, nint>, CloneableΔshapeDyn<CloneableMap<@string, nint>, CloneableMap<@string, nint>>>> Shared = NewMap<@string, CloneableMap<@string, nint>, CloneableΔshapeDyn<CloneableMap<@string, nint>, CloneableMap<@string, nint>>>(new map<@string, CloneableMap<@string, nint>>{["a"] = new map<@string, nint>{["x"] = 1}});

public static ж<Map<@string, CloneableMap<@string, nint>, CloneableΔshapeDyn<CloneableMap<@string, nint>, CloneableMap<@string, nint>>>> Default() { return Shared; }

public static Holder<List<nint>, slice<nint>, CloneableΔshapeDyn<List<nint>, slice<nint>>> Lists() { return new Holder<List<nint>, slice<nint>, CloneableΔshapeDyn<List<nint>, slice<nint>>>(new List<nint>([1, 2])); }

partial interface Marker<U> {
    @string Name();
}

partial struct Tag /*@string*/;

internal static @string Name⁔(/*this*/ Tag t) { return "tag "u8 + ((@string)t); }

partial struct Marked<T, U, TΔMarker>
    where TΔMarker : struct, MarkerΔshape<T, U>
{
    public T V;
    public U ΔU;
}

internal static partial @string Name⁔<T, U, TΔMarker>(/*this*/ Marked<T, U, TΔMarker> m)
    where TΔMarker : struct, MarkerΔshape<T, U>
{ return TΔMarker.Name(m.V); }

public static Marked<Tag, nint, MarkerΔshapeDyn<Tag, nint>> Tagged() { return new Marked<Tag, nint, MarkerΔshapeDyn<Tag, nint>>(V: (@string)"home", ΔU: 1); }

} // end dirty_package
