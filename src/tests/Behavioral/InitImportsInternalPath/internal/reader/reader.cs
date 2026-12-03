namespace go.InitImportsInternalPath.@internal;

using strings = strings_package;
using store = go.InitImportsInternalPath.store_package;
using writer = go.InitImportsInternalPath.writer_package;
using go.InitImportsInternalPath;

partial class reader_package {

internal static @string captured;

internal static void init() {
    store.Log = append(store.Log, (@string)"reader-init");
    captured = strings.Join(store.Log, " -> ");
}

public static @string Describe() {
    return "reader imports "u8 + writer.Name;
}

public static @string Captured() {
    return captured;
}

} // end reader_package
