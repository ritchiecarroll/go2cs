namespace go;

using fmt = fmt_package;
using index = ForwarderWitnessUsing.index_package;
using ForwarderWitnessUsing;
using loser = ForwarderWitnessUsing.loser_package;
using tree = ForwarderWitnessUsing.tree_package;

partial class main_package {

partial struct list {
    internal slice<uint64> v;
    internal uint64 cur;
}

internal static uint64 At(this ref list l) { return l.cur; }

internal static bool Next(this ref list l) {
    if (len(l.v) == 0) {
        return false;
    }
    (l.cur, l.v) = (l.v[0], l.v[1..]);
    return true;
}

internal static nint Rank(this ref list l) { return len(l.v); }

internal static void main() {
    var m = index.New<ж<list>, index.PostingsΔshapeDyn<ж<list>>, loser.SequenceΔshapeDyn<ж<list>, uint64>>(slice<ж<list>>([Ꮡ(new list(v: slice<uint64>([1, 2]))), Ꮡ(new list(v: slice<uint64>([4])))]));
    fmt.Println(m.Sum(), m.Err());
    var n = index.New<index.Postings, index.PostingsΔshapeOf<index.Postings>, loser.SequenceΔshapeDyn<index.Postings, uint64>>(slice<index.Postings>([new listжPostings(Ꮡ(new list(v: [5])))]));
    fmt.Println(n.Sum(), n.Err());
    var c = index.NewCounted<ж<list>, index.PostingsΔshapeDyn<ж<list>>, loser.SequenceΔshapeDyn<ж<list>, uint64>>(slice<ж<list>>([Ꮡ(new list(v: slice<uint64>([1, 2]))), Ꮡ(new list(v: slice<uint64>([4])))]));
    fmt.Println(c.Count());
    fmt.Println(index.NewTop<ж<list>, index.scoredΔshapeDyn<ж<list>>, tree.loserꓸRankedΔshapeDyn<ж<list>>>(slice<ж<list>>([Ꮡ(new list(v: slice<uint64>([1, 2]))), Ꮡ(new list(v: slice<uint64>([4])))])).Best());
}

} // end main_package
