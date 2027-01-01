namespace go.ForwarderWitnessUsing;

using loser = go.ForwarderWitnessUsing.loser_package;
using go.ForwarderWitnessUsing;

partial class tree_package {

partial struct Ranks<R, RΔRanked>
    where RΔRanked : struct, loserꓸRankedΔshape<R>
{
    internal slice<R> all;
}

public static ж<Ranks<R, RΔRanked>> NewRanks<R, RΔRanked>(slice<R> all)
    where RΔRanked : struct, loserꓸRankedΔshape<R>
{ return Ꮡ(new Ranks<R, RΔRanked>(all: all)); }

internal static partial nint /*best*/ Best⁔<R, RΔRanked>(/*this*/ ref Ranks<R, RΔRanked> r)
    where RΔRanked : struct, loserꓸRankedΔshape<R>
{
    nint best = default;

    foreach (var (_, x) in range(r.all)) {
        best = max(best, RΔRanked.Rank(x));
    }
    return best;
}

} // end tree_package
