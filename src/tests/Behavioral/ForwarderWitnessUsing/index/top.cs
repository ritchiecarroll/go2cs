namespace go.ForwarderWitnessUsing;

using tree = go.ForwarderWitnessUsing.tree_package;
using go.ForwarderWitnessUsing;
using loser = go.ForwarderWitnessUsing.loser_package;

partial class index_package {

public partial interface scored :
    loser.Ranked
{
    bool Next();
}

partial struct Top<T, TΔscored, TΔtreeꓸRanked>
    where TΔscored : struct, scoredΔshape<T>
    where TΔtreeꓸRanked : struct, tree.loserꓸRankedΔshape<T>
{
    internal ж<tree.Ranks<T, TΔtreeꓸRanked>> r;
}

public static ж<Top<T, TΔscored, TΔtreeꓸRanked>> NewTop<T, TΔscored, TΔtreeꓸRanked>(slice<T> p)
    where TΔscored : struct, scoredΔshape<T>
    where TΔtreeꓸRanked : struct, tree.loserꓸRankedΔshape<T>
{ return Ꮡ(new Top<T, TΔscored, TΔtreeꓸRanked>(r: tree.NewRanks<T, TΔtreeꓸRanked>(p))); }

internal static partial nint Best⁔<T, TΔscored, TΔtreeꓸRanked>(/*this*/ ref Top<T, TΔscored, TΔtreeꓸRanked> t)
    where TΔscored : struct, scoredΔshape<T>
    where TΔtreeꓸRanked : struct, tree.loserꓸRankedΔshape<T>
{ return t.r.Best(); }

} // end index_package
