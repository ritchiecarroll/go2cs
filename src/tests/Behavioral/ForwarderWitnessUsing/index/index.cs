namespace go.ForwarderWitnessUsing;

using loser = go.ForwarderWitnessUsing.loser_package;
using go.ForwarderWitnessUsing;

partial class index_package {

partial interface Postings {
    bool Next();
    uint64 At();
}

partial struct Merged<T, TΔPostings, TΔloserꓸSequence>
    where TΔPostings : struct, PostingsΔshape<T>
    where TΔloserꓸSequence : struct, loser.SequenceΔshape<T, uint64>
{
    internal slice<T> p;
    internal ж<loser.Tree<uint64, T, TΔloserꓸSequence>> h;
    internal uint64 n;
}

public static ж<Merged<T, TΔPostings, TΔloserꓸSequence>> New<T, TΔPostings, TΔloserꓸSequence>(slice<T> p)
    where TΔPostings : struct, PostingsΔshape<T>
    where TΔloserꓸSequence : struct, loser.SequenceΔshape<T, uint64>
{ return Ꮡ(new Merged<T, TΔPostings, TΔloserꓸSequence>(p: p, h: loser.New<uint64, T, TΔloserꓸSequence>(p))); }

internal static uint64 Sum⁔<T, TΔPostings, TΔloserꓸSequence>(/*this*/ ref Merged<T, TΔPostings, TΔloserꓸSequence> m)
    where TΔPostings : struct, PostingsΔshape<T>
    where TΔloserꓸSequence : struct, loser.SequenceΔshape<T, uint64>
{
    m.n = m.h.Sum();
    return m.n;
}

internal static error Err⁔<T, TΔPostings, TΔloserꓸSequence>(/*this*/ Merged<T, TΔPostings, TΔloserꓸSequence> m)
    where TΔPostings : struct, PostingsΔshape<T>
    where TΔloserꓸSequence : struct, loser.SequenceΔshape<T, uint64>
{ return default; }

} // end index_package
