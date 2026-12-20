namespace go;

using metav1 = DefinedTypeEntryAliasedImport.meta_package;
using DefinedTypeEntryAliasedImport;
using meta = DefinedTypeEntryAliasedImport.meta_package;

partial class main_package {

partial struct List /*global::go.DefinedTypeEntryAliasedImport.meta_package.List*/;

// Go method set entry for 'List.Bump()', which List promotes from an embedded field; List is defined over it.
[global::go.GoPromoted(Depth = 1)] public static nint Bump(this ж<List> Ꮡrecvᴛ) => Ꮡrecvᴛ.Reinterpret<List, metav1.List>().of(metav1.List.ᏑListMeta).Bump();

// Go method set entry for 'List.Describe()', which List promotes from an embedded field; List is defined over it.
[global::go.GoPromoted(Depth = 1)] public static @string Describe(this List recvᴛ) => global::System.Runtime.CompilerServices.Unsafe.As<List, metav1.List>(ref recvᴛ).ListMeta.Describe();

// Go method set entry for 'List.GetKind()', which List promotes from an embedded field; List is defined over it.
[global::go.GoPromoted(Depth = 1)] public static @string GetKind(this List recvᴛ) => global::System.Runtime.CompilerServices.Unsafe.As<List, metav1.List>(ref recvᴛ).TypeMeta.GetKind();

// Go method set entry for 'List.GetResourceVersion()', which List promotes from an embedded field; List is defined over it.
[global::go.GoPromoted(Depth = 1)] public static @string GetResourceVersion(this ref List recvᴛ) => global::System.Runtime.CompilerServices.Unsafe.As<List, metav1.List>(ref recvᴛ).ListMeta.GetResourceVersion();

// Go method set entry for 'List.Inc()', which List promotes from an embedded field; List is defined over it.
[global::go.GoPromoted(Depth = 1)] public static nint Inc(this List recvᴛ) => global::System.Runtime.CompilerServices.Unsafe.As<List, metav1.List>(ref recvᴛ).Counter.Value.Inc();

// Go method set entry for 'List.SetKind()', which List promotes from an embedded field; List is defined over it.
[global::go.GoPromoted(Depth = 1)] public static void SetKind(this ref List recvᴛ, @string kind) => global::System.Runtime.CompilerServices.Unsafe.As<List, metav1.List>(ref recvᴛ).TypeMeta.SetKind(kind);

// Go method set entry for 'List.SetResourceVersion()', which List promotes from an embedded field; List is defined over it.
[global::go.GoPromoted(Depth = 1)] public static void SetResourceVersion(this ref List recvᴛ, @string version) => global::System.Runtime.CompilerServices.Unsafe.As<List, metav1.List>(ref recvᴛ).ListMeta.SetResourceVersion(version);

// Go method set entry for 'List.Value()', which List promotes from an embedded field; List is defined over it.
[global::go.GoPromoted(Depth = 1)] public static nint Value(this List recvᴛ) => global::System.Runtime.CompilerServices.Unsafe.As<List, metav1.List>(ref recvᴛ).Counter.Value.Value();

} // end main_package
