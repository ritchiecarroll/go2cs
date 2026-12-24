global using Index = go.GenericValueHomeWitness.dirty_package.Map<go.@string, go.GenericValueHomeWitness.dirty_package.CloneableMap<go.@string, nint>, go.GenericValueHomeWitness.dirty_package.CloneableΔshapeDyn<go.GenericValueHomeWitness.dirty_package.CloneableMap<go.@string, nint>, go.GenericValueHomeWitness.dirty_package.CloneableMap<go.@string, nint>>>;

namespace go.GenericValueHomeWitness;

using dirty = go.GenericValueHomeWitness.dirty_package;
using go.GenericValueHomeWitness;

partial class mid_package {

public static partial void Bump(ж<Index> Ꮡm, @string k) {
    ref var m = ref Ꮡm.DerefOrNull();

    m.Change(k, [GoFunc("Bump.func1")] (dirty.CloneableMap<@string, nint> v) => {
        v["bumped"]++;
    });
}

public static readonly ж<dirty.Marked<dirty.Tag, nint, dirty.MarkerΔshapeDyn<dirty.Tag, nint>>> ᏑMark = new StaticBox<dirty.Marked<dirty.Tag, nint, dirty.MarkerΔshapeDyn<dirty.Tag, nint>>>(default(dirty.Marked<dirty.Tag, nint, dirty.MarkerΔshapeDyn<dirty.Tag, nint>>));
public static ref dirty.Marked<dirty.Tag, nint, dirty.MarkerΔshapeDyn<dirty.Tag, nint>> Mark => ref ((StaticBox<dirty.Marked<dirty.Tag, nint, dirty.MarkerΔshapeDyn<dirty.Tag, nint>>>)ᏑMark).ValueSlot;

} // end mid_package
