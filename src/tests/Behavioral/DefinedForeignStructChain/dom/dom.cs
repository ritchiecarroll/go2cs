global using Alias = go.DefinedForeignStructChain.dom_package.PostUser;

namespace go.DefinedForeignStructChain;

partial class dom_package {

partial struct User {
    public @string Name;
    public slice<@string> Tags;
}

internal static @string Hello⁔(/*this*/ User u) { return "hello "u8 + u.Name; }

partial struct Body /*User*/;
partial struct PostUser /*Body*/;
partial struct Deep /*PostUser*/;

partial struct Other /*User*/;
partial struct OtherBody /*Other*/;

partial struct Twin {
    public @string Name;
    public slice<@string> Tags;
}

partial struct TwinBody /*Twin*/;

partial struct Box {
    internal nint n;
    public @string Text;
}

internal static Box Set⁔(/*this*/ Box b, nint n) {
    b.n = n;
    return b;
}

internal static nint Get⁔(/*this*/ Box b) { return b.n; }

partial struct BoxOver /*Box*/;
partial struct BoxOver2 /*BoxOver*/;

partial struct Grid {
    public array<nint> Cells = new(2);
}

partial struct GridOver /*Grid*/;
partial struct GridOver2 /*GridOver*/;

public partial struct Nest_In /*dyn*/ {
    public nint A, B;
}

partial struct Nest {
    public Nest_In In;
}

partial struct NestOver /*Nest*/;
partial struct NestOver2 /*NestOver*/;

partial struct Gen<T> {
    public T V;
}
partial struct Pair<T> /*Gen<T>*/;
partial struct Rival<T> {
    public T V;
}

partial struct GenInt /*Gen<nint>*/;
partial struct GenInts /*GenInt*/;

partial struct Duo<K, V> {
    public K Key;
    public slice<V> Vals;
}
partial struct DuoInt /*Duo<@string, nint>*/;
partial struct DuoInts /*DuoInt*/;

} // end dom_package
