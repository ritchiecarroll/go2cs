namespace go.go;

partial class mnrvar_package {

public static readonly ж<@string> ᏑMain = new StaticBox<@string>("v");
public static ref @string Main => ref ((StaticBox<@string>)ᏑMain).ValueSlot;

public static void Set(@string s) { Main = s; }

} // end mnrvar_package
