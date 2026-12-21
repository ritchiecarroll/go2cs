namespace go;

partial class main_package {

internal static @string started;
internal static void initᴛstarted() { started = boot(); }

internal static @string boot() {
    return "boot:"u8 + name;
}

internal static void init() {
    started += "+init"u8;
}

} // end main_package
