namespace go;

using fmt = fmt_package;
using iplike = NamedSliceToNamedString.iplike_package;
using NamedSliceToNamedString;

partial class main_package {

partial struct IPFamily /*@string*/;

public static @string Kind(this IPFamily f) { return "family "u8 + ((@string)f); }

partial struct Bytes /*[]byte*/;

partial struct Letters /*[]rune*/;

public partial struct myByte /*num:byte*/;

partial struct Digits /*[]myByte*/;

internal static void main() {
    var ip = iplike.V4(65, 66);
    IPFamily f = (IPFamily)(@string)(slice<byte>)ip;
    fmt.Println(f, len(f), f.Kind());

    fmt.Println((IPFamily)(@string)(slice<byte>)new Bytes(new byte[]{67, 68}.slice()));
    fmt.Println((IPFamily)(@string)(slice<rune>)new Letters(new rune[]{'h', 'é'}.slice()));
    fmt.Println((IPFamily)(@string)(slice<rune>)new iplike.Runes(new rune[]{'中', '!'}.slice()));
    fmt.Println(((IPFamily)(@string)builtin.widen<myByte, byte>((slice<myByte>)new Digits(new myByte[]{(rune)'4', (rune)'2'}.slice()), elemᴛ0 => (byte)elemᴛ0)));

    fmt.Println((IPFamily)slice<byte>([69]), (IPFamily)slice<rune>([70]), (@string)(slice<byte>)ip, (@string)(slice<byte>)new Bytes(new byte[]{71}.slice()));

    var m = new map<IPFamily, nint>{[((IPFamily)(@string)(slice<byte>)ip)] = 4};
    var evalᴛ1 = ((IPFamily)(@string)(slice<byte>)ip) == "AB"u8;
    var evalᴛ2 = ip[1..];
    var evalᴛ3 = ((IPFamily)(@string)(slice<byte>)evalᴛ2).Kind();
    fmt.Println(m[(@string)"AB"], evalᴛ1, evalᴛ3);

    var b = new Bytes(new byte[]{(byte)'x', (byte)'y'}.slice());
    IPFamily s = (IPFamily)(@string)(slice<byte>)b;
    b[0] = (byte)'z';
    fmt.Println(s, (@string)(slice<byte>)b);
}

} // end main_package
