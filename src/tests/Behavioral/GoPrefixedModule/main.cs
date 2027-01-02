namespace go;

using fmt = fmt_package;
using @unsafe = unsafe_package;
using lib = global::go.go.example.org.lib_package;
using System.Runtime.InteropServices;
using global::go.arrays;
using global::go.go.example.org;
using global::go.golib;

partial class main_package {

partial struct objects<T> /*[]T*/
    where T : lib.Marshaler;

internal static void push<T>(this ref objects<T> os, T v)
    where T : lib.Marshaler
{ os = append(os, v.ΔCopy()); }

internal static partial @string marks<T>(this objects<T> os)
    where T : lib.Marshaler
{
    @string s = "";
    foreach (var (_, v) in range<T>(os)) {
        s += v.Mark();
    }
    return s;
}

partial struct level /*num:nint*/;
partial struct other /*num:nint*/;

partial struct wide /*num:uint64*/;
partial struct narrow /*num:int64*/;

[global::go.golib.GoInlineLayout(Size = 8, Align = 4), StructLayout(LayoutKind.Explicit, Size = 8)] partial struct link {
    [FieldOffset(0)] internal uint32 next;
    [FieldOffset(4)] internal uint32 prev;
}

[global::go.golib.GoInlineLayout(Size = 28, Align = 4), StructLayout(LayoutKind.Explicit, Size = 28)] partial struct node {
    [FieldOffset(0)] [GoAlignmentCarrier(typeof(array<array2<uint32>>))] internal readonly /*[0][2]*/ int _;
    [FieldOffset(0)] internal uint32 off;
    [FieldOffset(4)] internal array3<link> links;
}

internal static ж<node> nodeAt(slice<byte> arena, nint i) {
    return Ꮡ(arena, (uintptr)i * /* unsafe.Sizeof(node{}) */ (uintptr)28).Reinterpret<byte, node>();
}

internal static void main() {
    var os = Ꮡ(new objects<lib.Tag>(new lib.Tag[]{}.slice()));
    os.push((lib.Tag)((@string)"a"));
    os.push((lib.Tag)(@string)"b");
    fmt.Println(os.marks(), len(os.ValueSlot));

    level l = 7;
    other o = (other)(nint)l;
    fmt.Println(o + 1);

    wide w = 40;
    var n = (narrow)(int64)w;
    fmt.Println(n + 2);

    var arena = new slice<byte>((nint)(2 * /* unsafe.Sizeof(node{}) */ (uintptr)28));
    var (first, second) = (nodeAt(arena, 0), nodeAt(arena, 1));
    first.Value = new node(links: new array3<link>(new(1, 2), new(next: 3)));
    second.off = 9;
    second.links[2].prev = first.links[1].next + 4;
    var evalᴛ1 = len(arena);
    var evalᴛ2 = nodeAt(arena, 1);
    fmt.Println(evalᴛ1, first.links[0].prev, second.off, evalᴛ2.links[2].prev);
}

} // end main_package
