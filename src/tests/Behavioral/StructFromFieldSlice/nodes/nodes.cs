namespace go.StructFromFieldSlice;

using @unsafe = unsafe_package;

partial class nodes_package {

partial struct Node {
    public array<int32> Cells = new(4);
    public ж<Node> Next;
    public @string Tag;
}

public static ж<Node> Of(ж<int32> c) { return c.Reinterpret<int32, Node>(); }

internal static slice<int32> All⁔(/*this*/ ж<Node> Ꮡn) { return Ꮡn.ᏑCells.inItsPlace().slice(); }

internal static slice<int32> Tail⁔(/*this*/ Node nʗp) {
    ref var n = ref heap(nʗp.ΔClone(), out var Ꮡn);

    return Ꮡn.ᏑCells.inItsPlace().slice(1);
}

} // end nodes_package
