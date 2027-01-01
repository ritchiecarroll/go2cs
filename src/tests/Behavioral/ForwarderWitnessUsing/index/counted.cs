namespace go.ForwarderWitnessUsing;

using tree = go.ForwarderWitnessUsing.tree_package;
using go.ForwarderWitnessUsing;
using loser = go.ForwarderWitnessUsing.loser_package;

partial class index_package {

partial struct Counted<T, TΔPostings, TΔloserꓸSequence>
    where TΔPostings : struct, PostingsΔshape<T>
    where TΔloserꓸSequence : struct, loser.SequenceΔshape<T, uint64>
{
    internal ж<tree.Tree<uint64, T, TΔloserꓸSequence>> t;
}

public static ж<Counted<T, TΔPostings, TΔloserꓸSequence>> NewCounted<T, TΔPostings, TΔloserꓸSequence>(slice<T> p)
    where TΔPostings : struct, PostingsΔshape<T>
    where TΔloserꓸSequence : struct, loser.SequenceΔshape<T, uint64>
{ return Ꮡ(new Counted<T, TΔPostings, TΔloserꓸSequence>(t: tree.New<uint64, T, TΔloserꓸSequence>(p))); }

internal static partial nint Count⁔<T, TΔPostings, TΔloserꓸSequence>(/*this*/ ref Counted<T, TΔPostings, TΔloserꓸSequence> c)
    where TΔPostings : struct, PostingsΔshape<T>
    where TΔloserꓸSequence : struct, loser.SequenceΔshape<T, uint64>
{ return c.t.Count(); }

} // end index_package
