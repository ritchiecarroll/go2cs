namespace go.NamedForeignBasicBase;

using strconv = strconv_package;

partial class basics_package {

partial struct Digest /*@string*/;

internal static @string Algorithm⁔(/*this*/ Digest d) { return (@string)(d[..6]); }

partial struct Ticks /*num:int64*/;

internal static @string String⁔(/*this*/ Ticks t) { return strconv.FormatInt((int64)t, 10) + " ticks"u8; }

partial struct Ratio /*num:float64*/;

partial struct Flag /*bool*/;

partial struct Name /*@string*/;

} // end basics_package
