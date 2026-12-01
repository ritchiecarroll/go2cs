namespace go.PackageVarConstImportInit;

partial class lib_package {

public static readonly ж<@string> ᏑUserAgent = new StaticBox<@string>(default(@string));
public static ref @string UserAgent => ref ((StaticBox<@string>)ᏑUserAgent).ValueSlot;
internal static void initᴛUserAgent() { UserAgent = "lib/" + Version; }

public static @string Agent() { return UserAgent; }

} // end lib_package
