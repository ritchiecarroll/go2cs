global using Scores = go.WitnessMethodValue.flow_package.MapLattice<go.@string, nint, go.WitnessMethodValue.flow_package.Highest, go.WitnessMethodValue.flow_package.SemilatticeΔshapeOf<go.WitnessMethodValue.flow_package.Highest, nint>>;

namespace go.WitnessMethodValue;

using maps = maps_package;
using ꓸꓸꓸnint = variadic<nint>;

partial class flow_package {

partial interface Semilattice<E> {
    E Ident();
    bool ΔEquals(E a, E b);
    E Merge(E a, E b);
}

partial struct MapLattice<K, E, L, LΔSemilattice>
    where LΔSemilattice : struct, SemilatticeΔshape<L, E>
{
    internal L l;
}

public static MapLattice<K, E, L, LΔSemilattice> Over<K, E, L, LΔSemilattice>(L l)
    where LΔSemilattice : struct, SemilatticeΔshape<L, E>
{
    return new MapLattice<K, E, L, LΔSemilattice>(l: l.ΔCopy());
}

internal static bool ΔEquals⁔<K, E, L, LΔSemilattice>(/*this*/ MapLattice<K, E, L, LΔSemilattice> m, map<K, E> a, map<K, E> b)
    where LΔSemilattice : struct, SemilatticeΔshape<L, E>
{
    m = m.ΔClone();

    var recvʗ1 = m.l.ΔReceiver();
    return maps.EqualFunc<map<K, E>, map<K, E>, K, E, E>(a, b, [GoWrapper("MapLattice[...].Equals.func1")] (E p1, E p2) => LΔSemilattice.ΔEquals(recvʗ1, p1, p2));
}

internal static Func<E, E, E> Merge⁔<K, E, L, LΔSemilattice>(/*this*/ ref MapLattice<K, E, L, LΔSemilattice> m)
    where LΔSemilattice : struct, SemilatticeΔshape<L, E>
{
    var recvʗ1 = m.l.ΔReceiver();
    return [GoWrapper("(*MapLattice[...]).Merge.func1")] (E p1, E p2) => LΔSemilattice.Merge(recvʗ1, p1, p2);
}

internal static void Replace⁔<K, E, L, LΔSemilattice>(/*this*/ ref MapLattice<K, E, L, LΔSemilattice> m, L l)
    where LΔSemilattice : struct, SemilatticeΔshape<L, E>
{ assign(ref m.l, l); }

partial struct Highest {
}

internal static nint Ident⁔(/*this*/ Highest _) { return 0; }
internal static bool ΔEquals⁔(/*this*/ Highest _, nint a, nint b) { return max(a, 0) == max(b, 0); }
internal static nint Merge⁔(/*this*/ Highest _, nint a, nint b) { return max(a, b, 0); }

public static bool SameScores(map<@string, nint> a, map<@string, nint> b) {
    Scores scores = default;
    return scores.ΔEquals(a, b);
}

partial interface Slot {
    @string Name();
    (@string, nint) Log(@string sep, params ꓸꓸꓸnint partsʗp);
}

public static (slice<Func<@string>>, map<nint, Funcꓸꓸꓸ<@string, nint, (@string, nint)>>) Names<T, TΔSlot>(slice<T> slots)
    where TΔSlot : struct, SlotΔshape<T>
{
    slice<Func<@string>> names = default;
    var logs = new map<nint, Funcꓸꓸꓸ<@string, nint, (@string, nint)>>{};

    foreach (var (i, vᴛ1) in range(slots)) {
        var slot = vᴛ1.ΔCopy();

        var slotʗ1 = slot.ΔReceiver();
        names = append(names, [GoWrapper("Names[...].func1")] () => TΔSlot.Name(slotʗ1));
        var recvʗ1 = slots[i].ΔReceiver();
        logs[i] = [GoWrapper("Names[...].func2")] (@string p1, params ꓸꓸꓸnint p2) => TΔSlot.Log(recvʗ1, p1, p2);
    }

    return (names, logs);
}

} // end flow_package
