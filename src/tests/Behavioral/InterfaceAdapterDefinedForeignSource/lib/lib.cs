namespace go.InterfaceAdapterDefinedForeignSource;

partial class lib_package {

partial interface Common {
    @string GetSelfLink();
}

partial interface ListInterface {
    @string GetSelfLink();
    @string GetContinue();
}

partial struct ListMeta {
    public @string SelfLink;
    public @string Continue;
}

internal static @string GetSelfLink⁔(/*this*/ ref ListMeta m) { return m.SelfLink; }
internal static @string GetContinue⁔(/*this*/ ref ListMeta m) { return m.Continue; }

partial interface Accessor {
    ListInterface GetListMeta();
}

} // end lib_package
