namespace go.ConstraintFuncValue;

using lib = go.ConstraintFuncValue.lib_package;
using go.ConstraintFuncValue;

partial class other_package {

partial struct Item {
    public @string N;
}

internal static @string Name⁔(/*this*/ ref Item i) { return i.N; }

public static Func<ж<Item>, @string> Taken() { return global::go.golib.GoFuncValue.Of<Func<ж<Item>, @string>>("ConstraintFuncValue/lib.One[*ConstraintFuncValue/other.Item]", [GoWrapper("One[...]", "ConstraintFuncValue/lib")] (ж<Item> ᴛ0) => lib.One<ItemжNamerᴾ>(ᴛ0)); }

} // end other_package
