namespace go.github.com.BurntSushi;

partial class toml_package {

partial interface tomlType {
    @string typeString();
}

internal static partial bool typeEqual(tomlType t1, tomlType t2) {
    if (t1 == nil || t2 == nil) {
        return false;
    }
    return t1.typeString() == t2.typeString();
}

internal static bool typeIsTable(tomlType t) {
    return typeEqual(t, tomlHash) || typeEqual(t, tomlArrayHash);
}

partial struct tomlBaseType /*@string*/;

internal static @string typeString⁔(/*this*/ tomlBaseType btype) { return (@string)btype; }
internal static @string String⁔(/*this*/ tomlBaseType btype) { return btype.typeString(); }

internal static tomlBaseType tomlInteger = (@string)"Integer";
internal static tomlBaseType tomlFloat = (@string)"Float";
internal static tomlBaseType tomlDatetime = (@string)"Datetime";
internal static tomlBaseType tomlString = (@string)"String";
internal static tomlBaseType tomlBool = (@string)"Bool";
internal static tomlBaseType tomlArray = (@string)"Array";
internal static tomlBaseType tomlHash = (@string)"Hash";
internal static tomlBaseType tomlArrayHash = (@string)"ArrayHash";

internal static tomlType typeOfPrimitive⁔(/*this*/ ref parser p, item lexItem) {
    switch (lexItem.typ) {
    case var ᴛ when ᴛ == itemInteger: {
        return tomlInteger;
    }
    case var ᴛ when ᴛ == itemFloat: {
        return tomlFloat;
    }
    case var ᴛ when ᴛ == itemDatetime: {
        return tomlDatetime;
    }
    case var ᴛ when ᴛ == itemString || ᴛ == itemStringEsc: {
        return tomlString;
    }
    case var ᴛ when ᴛ == itemMultilineString: {
        return tomlString;
    }
    case var ᴛ when ᴛ == itemRawString: {
        return tomlString;
    }
    case var ᴛ when ᴛ == itemRawMultilineString: {
        return tomlString;
    }
    case var ᴛ when ᴛ == itemBool: {
        return tomlBool;
    }}

    p.bug("Cannot infer primitive type of lex item '%s'.", lexItem);
    throw panic("unreachable");
}

} // end toml_package
