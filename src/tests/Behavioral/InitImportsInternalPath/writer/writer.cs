namespace go.InitImportsInternalPath;

using store = go.InitImportsInternalPath.store_package;
using go.InitImportsInternalPath;

partial class writer_package {

public static readonly ж<@string> ᏑName = new StaticBox<@string>("writer");
public static ref @string Name => ref ((StaticBox<@string>)ᏑName).ValueSlot;

internal static void init() {
    store.Log = append(store.Log, (@string)"writer-init");
}

} // end writer_package
