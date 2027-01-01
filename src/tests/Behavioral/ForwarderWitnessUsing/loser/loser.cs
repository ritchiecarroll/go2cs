namespace go.ForwarderWitnessUsing;

partial class loser_package {

partial interface Sequence<E> 
    where E : /* int | uint64 */ IAdditionOperators<E, E, E>, ISubtractionOperators<E, E, E>, IMultiplyOperators<E, E, E>, IDivisionOperators<E, E, E>, IIncrementOperators<E>, IDecrementOperators<E>, IUnaryNegationOperators<E, E>, IModulusOperators<E, E, E>, IBitwiseOperators<E, E, E>, IShiftOperators<E, int, E>, IEqualityOperators<E, E, bool>, IComparisonOperators<E, E, bool>, new(){
    E At();
    bool Next();
}

partial struct Tree<E, S, SΔSequence>
    where E : /* int | uint64 */ IAdditionOperators<E, E, E>, ISubtractionOperators<E, E, E>, IMultiplyOperators<E, E, E>, IDivisionOperators<E, E, E>, IIncrementOperators<E>, IDecrementOperators<E>, IUnaryNegationOperators<E, E>, IModulusOperators<E, E, E>, IBitwiseOperators<E, E, E>, IShiftOperators<E, int, E>, IEqualityOperators<E, E, bool>, IComparisonOperators<E, E, bool>, new()
    where SΔSequence : struct, SequenceΔshape<S, E>
{
    internal slice<S> seqs;
}

public static ж<Tree<E, S, SΔSequence>> New<E, S, SΔSequence>(slice<S> s)
    where E : /* int | uint64 */ IAdditionOperators<E, E, E>, ISubtractionOperators<E, E, E>, IMultiplyOperators<E, E, E>, IDivisionOperators<E, E, E>, IIncrementOperators<E>, IDecrementOperators<E>, IUnaryNegationOperators<E, E>, IModulusOperators<E, E, E>, IBitwiseOperators<E, E, E>, IShiftOperators<E, int, E>, IEqualityOperators<E, E, bool>, IComparisonOperators<E, E, bool>, new()
    where SΔSequence : struct, SequenceΔshape<S, E>
{ return Ꮡ(new Tree<E, S, SΔSequence>(s)); }

internal static partial E Sum⁔<E, S, SΔSequence>(/*this*/ ref Tree<E, S, SΔSequence> t)
    where E : /* int | uint64 */ IAdditionOperators<E, E, E>, ISubtractionOperators<E, E, E>, IMultiplyOperators<E, E, E>, IDivisionOperators<E, E, E>, IIncrementOperators<E>, IDecrementOperators<E>, IUnaryNegationOperators<E, E>, IModulusOperators<E, E, E>, IBitwiseOperators<E, E, E>, IShiftOperators<E, int, E>, IEqualityOperators<E, E, bool>, IComparisonOperators<E, E, bool>, new()
    where SΔSequence : struct, SequenceΔshape<S, E>
{
    E sum = builtin.GoZero<E>();
    foreach (var (_, vᴛ1) in range(t.seqs)) {
        var s = vᴛ1.ΔCopy();

        while (SΔSequence.Next(s)) {
            sum += SΔSequence.At(s);
        }
    }
    return sum;
}

} // end loser_package
