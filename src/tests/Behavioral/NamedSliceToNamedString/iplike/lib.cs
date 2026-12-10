namespace go.NamedSliceToNamedString;

partial class iplike_package {

partial struct IP /*[]byte*/;

partial struct Runes /*[]rune*/;

public static IP V4(byte a, byte b) { return new IP(new byte[]{a, b}.slice()); }

} // end iplike_package
