global using Set = go.map<go.array<byte>, bool>;
global using Points = go.map<go.@string, go.array<nint>>;

namespace go.ReflectEmptyAliasMap;

partial class lib_package {
// type Keyed[K comparable] = map[K]string

public static Set New() { return GoReflect.WithMapKeyDims(new Set{}, 16); }

} // end lib_package
