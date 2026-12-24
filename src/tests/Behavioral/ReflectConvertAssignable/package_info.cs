// go2cs code converter defines `global using` statements here for imported type
// aliases as package references are encountered via `import' statements. Exported
// type aliases that need a `global using` declaration will be loaded from the
// referenced package by parsing its 'package_info.cs' source file and reading its
// defined `GoTypeAlias` attributes.

// Package name separator "dot" used in imported type aliases is extended Unicode
// character '\uA4F8' which is a valid character in a C# identifier name. This is
// used to simulate Go's package level type aliases since C# does not yet support
// importing type aliases at a namespace level.

// <ImportedTypeAliases>
// </ImportedTypeAliases>

using go;
using static go.main_package;

// For encountered type alias declarations, e.g., `type Table = map[string]int`,
// go2cs code converter will generate a `global using` statement for the alias in
// the converted source, e.g.: `global using Table = go.map<go.@string, nint>;`.
// Although scope of `global using` is available to all files in the project, all
// converted Go code for the project targets the same package, so `global using`
// statements will effectively have package level scope.

// Additionally, `GoTypeAlias` attributes will be generated here for exported type
// aliases. This allows the type alias to be imported and used from other packages
// when referenced.

// <ExportedTypeAliases>
[assembly: GoDynamicTypeLift("696e746572666163657b4572726f72282920737472696e677d", "holder_E")]
[assembly: GoDynamicTypeLift("696e746572666163657b49735a65726f282920626f6f6c7d", "interfaces_type")]
[assembly: GoDynamicTypeLift("696e746572666163657b4d2829205b335d696e747d", "interfaces_typeᴛ1")]
[assembly: GoDynamicTypeLift("696e746572666163657b4d2829206368616e20696e747d", "interfaces_typeᴛ2")]
[assembly: GoDynamicTypeLift("696e746572666163657b4d28662066756e63285b325d696e7429205b335d696e74297d", "interfaces_typeᴛ3")]
[assembly: GoDynamicTypeLift("696e746572666163657b4d2866756e63285b325d696e7429205b335d696e74297d", "interfaces_typeᴛ3")]
[assembly: GoDynamicTypeLift("7374727563747b42205b5d627974653b204d206d61705b737472696e675d696e747d", "main_i")]
[assembly: GoDynamicTypeLift("7374727563747b4e20696e747d", "oneField_type")]
[assembly: GoDynamicTypeLift("7374727563747b53205b5d696e747d", "oneField_typeᴛ1")]
// </ExportedTypeAliases>

// As types are cast to interfaces in Go source code, the go2cs code converter
// will generate an assembly level `GoImplement` attribute for each unique cast.
// This allows the interface to be implemented in the C# source code using source
// code generation (see go2cs-gen). Resolving each duck-typed cast at compile time
// this way is what keeps startup free of reflection.

// <InterfaceImplementations>
[assembly: GoImplement<error, holder_E>]
[assembly: GoImplement<failure, zeroer>(Pointer = true)]
[assembly: GoImplement<number, alsoZeroer>]
[assembly: GoImplement<number, zeroStringer>]
[assembly: GoImplement<number, zeroer>]
// </InterfaceImplementations>

// <ImplicitConversions>
// </ImplicitConversions>

// Go source positions are recorded here, one `GoPositionMap` attribute per converted
// source file in this compilation, so that `runtime.Caller` and the tracebacks built on it
// can name the GO file and line a frame was converted from rather than the emitted C# one.
// Each record carries the Go file's identity and an encoded C#-line to Go-line table
// TOGETHER: a frame either has a record and reports a position that exists in the Go tree,
// or has none - golib, the BCL and hand-written conversions - and reports its own C# position.

// <GoSourcePositionMaps>
[assembly: GoPositionMap("declared.go", "declared.cs", "ABgqlJSUgoKC8pSCgoKCgoKClKCAkqCAkqCAkqCAkqCAkqCAkqCAkoKggJKggJKUoICSoICSoICSoICSoICSoICSoICSoICkgpKCgoKmgoKCgoKCgoKCgoKUkqSCsrCAkrCAkrCAkqCAkqKikqSCkJKiopa0gqCAkqKggJKigpSSkg==", "31-31:1;42-42:2;43-43:3;44-44:4;45-45:5;46-46:6;47-47:7;48-48:8;50-50:9;51-51:10;54-54:11;55-55:12;56-56:13;57-57:14;58-58:15;59-59:16;60-60:17;61-61:18;63-70:19;64-69:19.1;84-84:20;85-85:21;89-89:22;90-90:23;91-91:24;92-92:25;93-93:26;94-94:27;95-95:28;96-96:29;98-98:30;99-99:31;100-100:32;101-101:33;102-104:34;103-103:34.1;105-105:35;108-108:36;109-109:37;110-110:38;111-114:39;115-118:40;116-116:40.1")]
[assembly: GoPositionMap("ifaces.go", "ifaces.cs", "AGWIAZQACBKigoKUpoKCgqaCABEEgoKEgoKCgoKCgoKCgoKCgoKCgoaUooKigICSgICSgoCAkoKClIKCkICSkICSkoKUhoKCgqY=", "88-92:1;124-124:1;125-125:2;127-127:3;128-131:4;134-134:5;135-135:6;136-139:7;137-137:7.1;140-142:8;143-147:9", "", "150=TypeFor/4/7/1,TypeFor/5/7/1,TypeFor/6/7/1,TypeFor/7/7/1;167=TypeFor/3/3/2", "", "124:43,125:9")]
[assembly: GoPositionMap("main.go", "main.cs", "AC9wAAkIgoKCgpyCgoKagoKCgoKCgpaCgoKCnIKCgoKClJqCAAEcgoKEhIKYgoKCggABEoKCgoKCgoKCjIKIgoIAARaCgoKCggABFoKCgoKUgg==", "181-181:1;182-182:2;183-183:3;184-184:4")]
[assembly: GoPositionMap("onefield.go", "onefield.cs", "ADEwgpyUgoKCuIKmooKClKaigoLMgoKCgoI=", "31-31:1;36-38:2;44-48:3;49-51:4;52-56:5", "", "51=TypeFor/1/13/1,TypeFor/2/13/1,TypeFor/3/13/1,TypeFor/4/13/1,TypeFor/5/13/2,TypeFor/6/13/2,TypeFor/7/13/2,TypeFor/8/13/2,TypeFor/9/13/3,TypeFor/10/13/3,TypeFor/11/13/3,TypeFor/12/13/4,TypeFor/13/13/4")]
// </GoSourcePositionMaps>

namespace go;

[GoPackage("main")]
[GoTestMatchingConsoleOutput]
public static partial class main_package
{
    // C# nested types declared with no access modifier are always private, and the
    // Go type declarations in this package's converted sources are deliberately
    // bare so they read more like the original Go code. The real accessibility for
    // the types - public for a Go-exported name, internal otherwise - are defined
    // via declarations below.

    // <TypeAccessibility>
    internal partial interface alsoSendOnly {}
    internal partial interface alsoThree {}
    internal partial interface anyWay {}
    internal partial interface countsZeros {}
    internal partial interface doCloser {}
    internal partial interface doer {}
    internal partial interface embedsBoth {}
    internal partial interface givesChannel {}
    internal partial interface givesFour {}
    internal partial interface givesReceiver {}
    internal partial interface givesThree {}
    internal partial interface holder_E {}
    internal partial interface interfaces_type {}
    internal partial interface interfaces_typeᴛ1 {}
    internal partial interface interfaces_typeᴛ2 {}
    internal partial interface interfaces_typeᴛ3 {}
    internal partial interface sendOnly {}
    internal partial interface sliceDoer {}
    internal partial interface takesFour {}
    internal partial interface takesFunc {}
    internal partial interface takesOtherFunc {}
    internal partial interface takesThree {}
    internal partial struct cells {}
    internal partial struct count {}
    internal partial struct counts {}
    internal partial struct failure {}
    internal partial struct fieldsA {}
    internal partial struct fieldsRenamed {}
    internal partial struct fieldsShort {}
    internal partial struct fieldsTagged {}
    internal partial struct fieldsWideElem {}
    internal partial struct holder {}
    internal partial struct main_i {}
    internal partial struct mute {}
    internal partial struct myArray {}
    internal partial struct myBytes {}
    internal partial struct myChan {}
    internal partial struct myInts {}
    internal partial struct myKeyMap {}
    internal partial struct myMap {}
    internal partial struct myOtherBytes {}
    internal partial struct myPtr {}
    internal partial struct myWideArray {}
    internal partial struct myWideMap {}
    internal partial struct myWidePtr {}
    internal partial struct namedFieldsA {}
    internal partial struct number {}
    internal partial struct oneAny {}
    [GoValueClone("A")] internal partial struct oneArray {}
    internal partial struct oneEmbedded {}
    internal partial struct oneField_type {}
    internal partial struct oneField_typeᴛ1 {}
    internal partial struct oneFunc {}
    internal partial struct oneInt {}
    internal partial struct oneIntAgain {}
    internal partial struct oneMap {}
    [GoValueClone("V")] internal partial struct oneOf<T> {}
    internal partial struct oneSlice {}
    internal partial struct oneString {}
    internal partial struct overOneInt {}
    internal partial struct speaker {}
    public partial interface alsoZeroer {}
    public partial interface zeroStringer {}
    public partial interface zeroer {}
    // </TypeAccessibility>

    // Go initializes an imported package before the importing package, for every import
    // form - not only the blank one. .NET would never load an assembly nothing has touched
    // yet, so each import that initializes anything is forced below: once per assembly, and
    // ahead of this package's own `init` functions, which this file being the first compile
    // item of the project guarantees.

    // <ImportInitializers>
    [GoInit] internal static void initᴛᴛimportꓸerrors() => builtin.initPackage(typeof(errors_package));
    [GoInit] internal static void initᴛᴛimportꓸfmt() => builtin.initPackage(typeof(fmt_package));
    [GoInit] internal static void initᴛᴛimportꓸio() => builtin.initPackage(typeof(io_package));
    [GoInit] internal static void initᴛᴛimportꓸreflect() => builtin.initPackage(typeof(reflect_package));
    // </ImportInitializers>
}

// A Go method is an extension method on its receiver type. The methods of one type are
// in a class of their own beside the package class, so that a method and a package-level
// type, constant or variable can share a name as they do in Go. Each class is declared
// below with the type it holds the methods of; its blocks are in the converted sources,
// in Go's declaration order.

// <MethodHolders>
// </MethodHolders>
