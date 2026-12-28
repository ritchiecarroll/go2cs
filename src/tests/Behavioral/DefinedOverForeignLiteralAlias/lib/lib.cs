global using F0 = System.Action;
global using F1 = System.Func<go.DefinedOverForeignLiteralAlias.far_package.T, go.ж<go.DefinedOverForeignLiteralAlias.far_package.T>, (nint sum, go.error err)>;
global using F2 = go.Funcꓸꓸꓸ<go.@string, go.DefinedOverForeignLiteralAlias.far_package.T, go.@string>;
global using F3 = System.Func<System.Func<nint, go.@string>, go.map<go.@string, go.slice<go.DefinedOverForeignLiteralAlias.far_package.Pair<nint, go.@string>>>, go.array<nint>>;
global using F4 = System.Func<go.io_package.Reader, go.time_package.Duration, (go.channel/*<-*/<nint>, go./*<-*/channel<go.DefinedOverForeignLiteralAlias.far_package.I>)>;
global using F5 = System.Func<go.unsafe_package.Pointer, object, byte, int, go.uintptr>;
global using F6 = System.Func<nint, nint, go.@string, (nint x, nint y)>;
global using S0 = go.EmptyStruct;
global using S1 = go.DefinedOverForeignLiteralAlias.lib_package.S1ᴛ1;
global using S2 = go.DefinedOverForeignLiteralAlias.lib_package.S2ᴛ1;
global using S3 = go.DefinedOverForeignLiteralAlias.lib_package.S3ᴛ1;
global using S4 = go.DefinedOverForeignLiteralAlias.lib_package.S4ᴛ1;
global using F7 = System.Func<go.DefinedOverForeignLiteralAlias.lib_package.S5ᴛ1_V, nint, object>;
global using S5 = go.DefinedOverForeignLiteralAlias.lib_package.S5ᴛ1;
global using Self = go.DefinedOverForeignLiteralAlias.lib_package.Selfᴛ1;

namespace go.DefinedOverForeignLiteralAlias;

using io = io_package;
using time = time_package;
using @unsafe = unsafe_package;
using far = go.DefinedOverForeignLiteralAlias.far_package;
using go.DefinedOverForeignLiteralAlias;

partial class lib_package {

partial struct Base {
    public nint ID;
}

internal static @string Hello⁔(/*this*/ Base b) { return "hello"; }
internal static void Inc⁔(/*this*/ ref Base b) { b.ID++; }

public partial struct S1ᴛ1 /*dyn*/ {
    public nint A, B;
    public slice<far.T> C; /*`json:"c,omitempty" xml:"x"`*/
    public map<@string, ж<far.T>> D;
    public error E; /*`json:"-"`*/
}

public partial struct S2ᴛ1 /*dyn*/ {
    /*embed*/ public Base Base;
    /*embed*/ public ж<go.DefinedOverForeignLiteralAlias.far_package.T> T;
    /*embed*/ public io_package.Writer Writer;
    public nint N;
}

public partial struct S3ᴛ1_In /*dyn*/ {
    public nint X, Y;
}

public partial struct S3ᴛ1_Arr /*dyn*/ {
    public @string Z;
}

public partial struct S3ᴛ1_P /*dyn*/ {
    public nint Q;
}

public partial struct S3ᴛ1_Fn /*dyn*/ {
    public nint W;
}

public partial struct S3ᴛ1 /*dyn*/ {
    public S3ᴛ1_In In;
    public array<S3ᴛ1_Arr> Arr = new(3);
    public ж<S3ᴛ1_P> P;
    public Func<S3ᴛ1_Fn, nint> Fn;
}

public partial struct S4ᴛ1 /*dyn*/ {
    /*embed*/ public go.DefinedOverForeignLiteralAlias.far_package.Pair<nint, @string> Pair;
    public F2 F;
    public time.Duration Du;
    public array<byte> G = new(4);
}
// type G1[T any] = func(T, []T) T
// type G2[K comparable, V any] = struct { 	Key	K 	Val	V 	M	map[K]V }

public partial interface S5ᴛ1_V /*dyn*/ {
    nint Get();
}

public partial struct S5ᴛ1 /*dyn*/ {
    public S5ᴛ1_V V;
    /*embed*/ public io_package.Writer Writer;
}

public partial struct Selfᴛ1 /*dyn*/ {
    public ж<Node> Next;
}
partial struct Node {
    /*embed*/ public Self Self;
    public nint V;
}

public static partial nint Call(F1 f) {
    var (n, _) = f(new far.T(V: 1), Ꮡ(new far.T(V: 2)));
    return n;
}

public static nint Take(S1 s) { return s.A + s.B + len(s.C); }
public static S1 Make() { return new S1(A: 1, B: 2, C: [new(V: 3)]); }

public static nint Take3(S3 s) {
    s = s.ΔClone();

    return s.In.X;
}

public static partial nint Get(S5 s) { return s.V.Get(); }

} // end lib_package
