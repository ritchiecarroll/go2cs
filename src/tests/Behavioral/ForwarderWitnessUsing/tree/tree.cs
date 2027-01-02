namespace go.ForwarderWitnessUsing;

using loser = go.ForwarderWitnessUsing.loser_package;
using go.ForwarderWitnessUsing;

partial class tree_package {

partial struct Tree<E, S, SΔSequence>
    where E : /* int | uint64 */ IAdditionOperators<E, E, E>, ISubtractionOperators<E, E, E>, IMultiplyOperators<E, E, E>, IDivisionOperators<E, E, E>, IIncrementOperators<E>, IDecrementOperators<E>, IUnaryNegationOperators<E, E>, IModulusOperators<E, E, E>, IBitwiseOperators<E, E, E>, IShiftOperators<E, int, E>, IEqualityOperators<E, E, bool>, IComparisonOperators<E, E, bool>, new()
    where SΔSequence : struct, loser.SequenceΔshape<S, E>
{
    internal slice<S> items;
}

public static ж<Tree<E, S, SΔSequence>> New<E, S, SΔSequence>(slice<S> items)
    where E : /* int | uint64 */ IAdditionOperators<E, E, E>, ISubtractionOperators<E, E, E>, IMultiplyOperators<E, E, E>, IDivisionOperators<E, E, E>, IIncrementOperators<E>, IDecrementOperators<E>, IUnaryNegationOperators<E, E>, IModulusOperators<E, E, E>, IBitwiseOperators<E, E, E>, IShiftOperators<E, int, E>, IEqualityOperators<E, E, bool>, IComparisonOperators<E, E, bool>, new()
    where SΔSequence : struct, loser.SequenceΔshape<S, E>
{
    return Ꮡ(new Tree<E, S, SΔSequence>(items: items));
}

internal static partial nint /*n*/ Count⁔<E, S, SΔSequence>(/*this*/ ref Tree<E, S, SΔSequence> t)
    where E : /* int | uint64 */ IAdditionOperators<E, E, E>, ISubtractionOperators<E, E, E>, IMultiplyOperators<E, E, E>, IDivisionOperators<E, E, E>, IIncrementOperators<E>, IDecrementOperators<E>, IUnaryNegationOperators<E, E>, IModulusOperators<E, E, E>, IBitwiseOperators<E, E, E>, IShiftOperators<E, int, E>, IEqualityOperators<E, E, bool>, IComparisonOperators<E, E, bool>, new()
    where SΔSequence : struct, loser.SequenceΔshape<S, E>
{
    nint n = default;

    foreach (var (_, vᴛ1) in range(t.items)) {
        var s = vᴛ1.ΔCopy();

        while (SΔSequence.Next(s)) {
            n++;
        }
    }
    return n;
}

} // end tree_package
