global using ExtensionDescriptor = go.AliasEmbedMapPtrAtomicStore.lib_package.FieldDescriptor;

namespace go.AliasEmbedMapPtrAtomicStore;

partial class lib_package {

partial interface Descriptor {
    @string Name();
}

partial interface FieldDescriptor :
    Descriptor
{
    nint Number();
    bool IsExtension();
}

partial interface ExtensionTypeDescriptor :
    ExtensionDescriptor
{
    @string Kind();
    ExtensionDescriptor Descriptor();
}

partial struct Field {
    public nint N;
    public @string Text;
}

internal static nint Number⁔(/*this*/ Field f) { return f.N; }
internal static @string Name⁔(/*this*/ Field f) { return f.Text; }
internal static bool IsExtension⁔(/*this*/ Field f) { return f.N > 0; }

} // end lib_package
