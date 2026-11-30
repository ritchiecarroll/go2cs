namespace go;

using fmt = fmt_package;
using time = time_package;
using levellib = ForeignDefinedConversion.levellib_package;
using ForeignDefinedConversion;

partial class main_package {

partial struct Level /*num:uint32*/;

public static @string String(this Level l) { return fmt.Sprintf("Level(%d)"u8, (uint32)((levellib.Level)(uint32)l)); }

partial struct Dur /*num:int64*/;

internal static fmt.Stringer _ᴛ1ʗ = ((Level)0);

internal static void main() {
    fmt.Println((Level)0, (Level)3);

    uint32 u = 5;
    fmt.Println((Level)u);

    nint n = 7;
    fmt.Println((Level)(uint32)n, (Level)(uint32)(n + 1));

    fmt.Println((time.Duration)(int64)((Dur)5), (time.Duration)(int64)(((Dur)2) * ((Dur)(int64)time.Second)));

    fmt.Println(((levellib.Level)(uint32)((Level)4)).Double());
}

} // end main_package
