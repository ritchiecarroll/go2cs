namespace go;

using fmt = fmt_package;
using os = os_package;
using reflect = reflect_package;
using @unsafe = unsafe_package;
using System.Runtime.CompilerServices;

partial class main_package {

public static @unsafe.Pointer Stride(@unsafe.Pointer ptr, uintptr size, nint offset) {
    return @unsafe.Add(ptr, (uintptr)((nint)size * offset));
}

partial struct Range {
    public uint32 Offset, Length;
}

partial struct Node {
    public nint Kind;
    public Range Raw;
    public slice<byte> Data;
    internal nint next;
    internal nint child;
}

public static ж<Node> Next(this ж<Node> Ꮡn) {
    ref var n = ref Ꮡn.DerefOrNull();

    if (n.next == 0) {
        return default;
    }
    return @unsafe.Pointer.To<Node>(Stride(@unsafe.Pointer.FromPinnedBox(Ꮡn), /* unsafe.Sizeof(Node{}) */ (uintptr)56, n.next));
}

public static ж<Node> Child(this ж<Node> Ꮡn) {
    ref var n = ref Ꮡn.DerefOrNull();

    if (n.child == 0) {
        return default;
    }
    return @unsafe.Pointer.To<Node>(Stride(@unsafe.Pointer.FromPinnedBox(Ꮡn), /* unsafe.Sizeof(Node{}) */ (uintptr)56, n.child));
}

partial struct eface {
    internal @unsafe.Pointer rtype;
    internal @unsafe.Pointer data;
}

internal static ж<eface> unpackEFace(any objʗp) {
    ref var obj = ref heap(objʗp, out var Ꮡobj);

    return Ꮡobj.Reinterpret<any, eface>();
}

internal static @unsafe.Pointer add(@unsafe.Pointer p, uintptr x, @string whySafe) {
    return @unsafe.Add(p, x);
}

partial struct TypeID /*global::go.unsafe_package.Pointer*/;

public static TypeID MakeTypeID(reflect.Type tʗp) {
    ref var t = ref heap(tʗp, out var Ꮡt);

    return (TypeID)(@unsafe.Pointer.ToArrayOf<@unsafe.Pointer>(@unsafe.Pointer.FromPinnedBox(Ꮡt), 2)).Value[1];
}

partial struct MyInt /*num:int64*/;

partial struct Rec {
    public nint N;
    public @string S;
    public MyInt M;
    public uint64 U;
    public bool Ok;
}

internal static partial void run(@string tag, Action f) { GoFrame ᒐ = default; try {
    defer([GoFunc("run.func1")] () => {
        var r = recover(); if (r != nil) {
            fmt.Println(tag, "PANIC:", r);
        }
    }, ref ᒐ);
    f();
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal partial struct main_W /*dyn*/ {
    public MyInt M;
    public @string S;
}

internal static partial void main() {
    @string which = "";
    if (len(os.Args) > 1) {
        which = os.Args[1];
    }
    [GoFunc("main.func1")] bool on(@string s) => which == ""u8 || which == s;
    var rt = reflect.TypeOf(new Rec());

    if (on("1")) {
        run("1", [GoFunc("main.func2")] () => {
            var nodes = slice<Node>([new(Kind: 10, next: 1, Data: slice<byte>("a"u8)), new(Kind: 11, child: 1), new(Kind: 12, child: -2)]);
            var n1 = Ꮡ(nodes, 0).Next();
            var n2 = n1.Child();
            fmt.Println("1 stride forward:", n1.Kind, n2.Kind);
            n2.Kind = 22;
            fmt.Println("1 write lands:", nodes[2].Kind, n2 == Ꮡ(nodes, 2));
        });
    }
    if (on("2")) {
        run("2", [GoFunc("main.func3")] () => {
            var nodes = slice<Node>([new(Kind: 10, Data: slice<byte>("a"u8)), new(Kind: 11), new(Kind: 12, child: -2)]);
            var back = Ꮡ(nodes, 2).Child();
            fmt.Println("2 stride backward:", back.Kind, (@string)back.Data, back == Ꮡ(nodes, 0));
        });
    }
    if (on("3")) {
        run("3", [GoFunc("main.func4")] () => {
            var nodes = slice<Node>([new(Kind: 10), new(Kind: 11, Data: slice<byte>("b"u8))]);
            var p = @unsafe.Pointer.To<Node>(@unsafe.Add(@unsafe.Pointer.FromPinnedBox(Ꮡ(nodes, 0)), /* unsafe.Sizeof(Node{}) */ (uintptr)56));
            fmt.Println("3 unsafe.Add:", p.Kind, (@string)p.Data);
        });
    }
    if (on("4")) {
        run("4", [GoFunc("main.func5")] () => {
            slice<Node> nodes = default;
            for (nint i = 0; i < 40; i++) {
                nodes = append(nodes, new Node(Kind: 100 + i, next: 1));
            }
            nodes[39].next = 0;
            nint c = 0;
            nint sum = 0;
            for (var n = Ꮡ(nodes, 0); n != nil; n = n.Next()) {
                c++;
                sum += n.Kind;
            }
            fmt.Println("4 appended backing:", c, sum);
        });
    }
    if (on("5")) {
        run("5", [GoFunc("main.func6")] () => {
            var nodes = new slice<Node>(4, 8);
            foreach (var i in range(len(nodes))) {
                nodes[i].Kind = i;
            }
            var sub = nodes[1..3];
            var p = @unsafe.Pointer.To<Node>(Stride(@unsafe.Pointer.FromPinnedBox(Ꮡ(sub, 0)), /* unsafe.Sizeof(Node{}) */ (uintptr)56, 2));
            fmt.Println("5 stride past a reslice:", p.Kind, p == Ꮡ(nodes, 3));
        });
    }
    if (on("6")) {
        run("6", [GoFunc("main.func7")] () => {
            var v = Ꮡ(new Rec(N: 7, S: "s", M: 8, U: 9, Ok: true));
            fmt.Println("6 int via *int64 at offset 0:", ~v.Reinterpret<Rec, int64>());
        });
    }
    if (on("7")) {
        var rtʗ1 = rt;
        run("7", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func8")] () => {
            var v = Ꮡ(new Rec(N: 7, S: "s", M: 8, U: 9, Ok: true));
            @unsafe.Pointer p = unpackEFace(v.OrTypedNil()).data;
            var n = ~@unsafe.Pointer.To<int64>(add(p, rtʗ1.Field(0).Offset, ""));
            var m = ~@unsafe.Pointer.To<int64>(add(p, rtʗ1.Field(2).Offset, ""));
            var u = ~@unsafe.Pointer.To<int64>(add(p, rtʗ1.Field(3).Offset, ""));
            fmt.Println("7 int, MyInt, uint64 via *int64 at field offsets:", n, m, u);
        });
    }
    if (on("8")) {
        var rtʗ2 = rt;
        run("8", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func9")] () => {
            var v = Ꮡ(new Rec(N: 7, S: "s", M: 8));
            @unsafe.Pointer p = unpackEFace(v.OrTypedNil()).data;
            (@unsafe.Pointer.To<int64>(add(p, rtʗ2.Field(2).Offset, ""))).Value = 80;
            (@unsafe.Pointer.To<int64>(p)).Value = 70;
            fmt.Println("8 writes land:", v.N, v.M);
        });
    }
    if (on("9")) {
        run("9", [GoFunc("main.func10")] () => {
            ref var w = ref heap<main_W>(new main_W(M: 5, S: "t"), out var Ꮡw);
            fmt.Println("9 MyInt via *int64 at offset 0:", ~@unsafe.Pointer.To<int64>(unpackEFace(Ꮡw).data));
        });
    }
    if (on("10")) {
        run("10", [GoFunc("main.func11")] () => {
            TypeID a = MakeTypeID(reflect.TypeOf(new Rec()));
            TypeID b = MakeTypeID(reflect.TypeOf(new Rec()));
            TypeID c = MakeTypeID(reflect.TypeOf(new Node()));
            var cache = new map<TypeID, @string>{[a] = "Rec", [c] = "Node"};
            var evalᴛ1 = a == b;
            var evalᴛ2 = a != c;
            var evalᴛ3 = a != default;
            var evalᴛ4 = new Node();
            var evalᴛ5 = reflect.TypeOf(evalᴛ4);
            var evalᴛ6 = MakeTypeID(evalᴛ5);
            fmt.Println("10 type ids:", evalᴛ1, evalᴛ2, evalᴛ3, cache[b], cache[evalᴛ6], len(cache));
        });
    }
}

} // end main_package
