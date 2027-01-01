namespace go;

using fmt = fmt_package;

partial class main_package {

partial struct partialName /*@string*/;

partial struct fullName /*@string*/;

internal static readonly @string unknownPrefix = "*."u8;

internal static fullName fullName⁔(/*this*/ partialName s) {
    if (len(s) > 0 && s[0] == '.') {
        return (fullName)(@string)(s[1..]);
    }
    return (fullName)(@string)(((partialName)unknownPrefix) + s);
}

internal partial struct untypedConstArm_holder /*dyn*/ {
    internal partialName name;
}

internal static partial void untypedConstArm() {
    ref var s = ref heap<partialName>((partialName)(@string)"a.b", out var Ꮡs);
    fmt.Println(s.fullName(), ((partialName)(@string)".x.y").fullName());

    partialName t = s + ((partialName)unknownPrefix);
    partialName u = ((partialName)unknownPrefix) + s + ((partialName)unknownPrefix);
    partialName w = s + ((partialName)(unknownPrefix + "z"));
    partialName acc = s;
    acc += ((partialName)unknownPrefix);
    var h = Ꮡ(new untypedConstArm_holder(name: s));
    h.name += ((partialName)unknownPrefix);
    ref var esc = ref heap<partialName>(s, out var Ꮡesc);
    var escaped = Ꮡesc;
    esc += ((partialName)unknownPrefix);
    var names = new map<@string, partialName>{["k"] = s};
    names["k"] += ((partialName)unknownPrefix);
    fmt.Println(h.name, escaped.Value, names["k"]);

    [GoFunc("untypedConstArm.func1")] ж<partialName> @ref() => Ꮡesc;
    @ref().Value += ((partialName)unknownPrefix);
    acc += ((partialName)unknownPrefix);
    escaped.Value += ((partialName)unknownPrefix);
    fmt.Println(esc, acc);

    partialName folded = unknownPrefix + "q";
    fmt.Println(t, u, w, acc, folded, len(u), u == ((partialName)unknownPrefix) + s + ((partialName)unknownPrefix));
}

} // end main_package
