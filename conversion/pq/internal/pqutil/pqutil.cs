namespace go.github.com.lib.pq.@internal;

using strconv = strconv_package;
using strings = strings_package;

partial class pqutil_package {

public static (bool, error) ParseBool(@string str) {
    switch (ᐧ) {
    case {} when str == "1"u8 || str == "t"u8 || str == "T"u8 || str == "true"u8 || str == "TRUE"u8 || str == "True"u8 || str == "yes"u8 || str == "on"u8: {
        return (true, default);
    }
    case {} when str == "0"u8 || str == "f"u8 || str == "F"u8 || str == "false"u8 || str == "FALSE"u8 || str == "False"u8 || str == "no"u8 || str == "off"u8: {
        return (false, default);
    }}

    return (false, new strconv.NumErrorжerror(Ꮡ(new strconv.NumError(Func: "ParseBool", Num: str, Err: strconv.ErrSyntax))));
}

public static @string Join<S, E>(S s)
    where S : /* ~[]E */ ISlice<E>, ISupportMake<S>, ISliceWrap<S, E>, new()
    where E : /* ~string */ IByteSeq<E, byte>, IAdditionOperators<E, E, E>, IEqualityOperators<E, E, bool>, IComparisonOperators<E, E, bool>, new()
{
    ref var b = ref heap(new strings.Builder(), out var Ꮡb);
    foreach (var i in range(len(s))) {
        if (i > 0) {
            Ꮡb.WriteString(", ");
        }
        if (i == len(s) - 1) {
            Ꮡb.WriteString("or ");
        }
        Ꮡb.WriteString(s[i].ToGoString());
    }
    return b.String();
}

} // end pqutil_package
