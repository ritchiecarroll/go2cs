namespace go;

using fmt = fmt_package;

partial class main_package {

partial struct Delim /*num:rune*/;

partial struct Code /*num:nint*/;

partial struct Character /*num:byte*/;

partial struct Label /*@string*/;

partial struct Rune /*num:rune*/;

public static Character SequenceEntryCharacter => /* '-' */ 45;
public static Character SpaceCharacter => /* ' ' */ 32;

public static Delim Star => /* '*' */ 42;

public static Code Han => 0x4E2D;

partial struct Token {
    public @string Value;
    public @string Origin;
}

public static @string String(this Delim d) { return (@string)(rune)d; }

internal static void main() {
    var d = (Delim)(rune)'{';
    fmt.Println(d.String());

    Delim d2 = 65;
    fmt.Println((@string)(rune)d2);

    Code c = 0x4E2D;
    fmt.Println((@string)(nint)c);
    fmt.Println(len((@string)(nint)c));

    fmt.Println((@string)(byte)SequenceEntryCharacter);
    fmt.Println((@string)(rune)Star);
    fmt.Println((@string)(nint)Han, len((@string)(nint)Han));
    fmt.Println(((@string)(byte)SequenceEntryCharacter) + ((@string)(byte)SpaceCharacter) + "x");
    fmt.Println((@string)((byte)(SequenceEntryCharacter + 1)));
    fmt.Println((Label)(@string)(byte)SequenceEntryCharacter);

    var tk = new Token(Value: ((@string)(byte)SequenceEntryCharacter), Origin: ((@string)(byte)SpaceCharacter));
    fmt.Printf("%q %q\n"u8, tk.Value, tk.Origin);

    var ch = SequenceEntryCharacter;
    fmt.Println((@string)(byte)ch, (@string)((byte)(ch + 2)));

    Character hi = 255;
    fmt.Printf("%q %q\n"u8, (@string)((byte)(hi + 2)), (Label)((@string)(byte)(hi + 3)));

    var r = (Rune)(rune)'a';
    fmt.Printf("%q %q\n"u8, (@string)((rune)(-r)), (Label)((@string)(rune)(-r)));
    Character cb = 0xBE;
    fmt.Printf("%q %q\n"u8, (@string)((byte)(~cb)), (Label)((@string)(byte)(~cb)));
}

} // end main_package
