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
global using cryptoꓸPublicKey = object;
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
[assembly: GoDynamicTypeLift("7374727563747b4120676f3263732f5265666c656374446566696e6564496e74657266616365536c6f742e416e797d", "main_i")]
[assembly: GoDynamicTypeLift("7374727563747b4120696e746572666163657b7d7d", "main_iᴛ1")]
[assembly: GoTypeAlias("Any", "object")]
[assembly: GoTypeAlias("Named", "go.main_package.Namer")]
[assembly: GoTypeAlias("Other", "object")]
// </ExportedTypeAliases>

// As types are cast to interfaces in Go source code, the go2cs code converter
// will generate an assembly level `GoImplement` attribute for each unique cast.
// This allows the interface to be implemented in the C# source code using source
// code generation (see go2cs-gen). Resolving each duck-typed cast at compile time
// this way is what keeps startup free of reflection.

// <InterfaceImplementations>
[assembly: GoImplement<user, Namer>]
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
[assembly: GoPositionMap("main.go", "main.cs", "ABguAAgSlIKCgqaClIKCkoKUkoKCgoKUkICSkoKClJKCgpSQgICSkoKCgpSSgpSSgoIACwiCgoKClIKCloKCkICmgoKWgoKCgoKUpIKUgqiCnoKCgpSClKCAgJKggICSoICAkrKClLKCgoKClLKCgoKClLKCgoKClLKCgoKCgqjSgoKCggAKBMKCggAdBpCAkpKygpSSkrSkpKiCoICSkICSoqKCoICSoICSoqCAzICApICApIKUpKyCgpSCgoKmgpSCsrKCkICSkICSkICSkICSkICSkICSkICSkICSkICSkICSkICSkICSgICSgICSkICSgICSkpCAkpCAkpCAkpKSkpKCkICSkICSkpKSkpKWkqSkpJSSlKSUlJKkpJSSlLSUlJKUpKS6goKClLS01MS0tLaCgg==", "35-39:1;45-48:1;49-55:2;56-56:3;57-61:4;62-66:5;67-67:6;68-73:7;74-77:8;75-75:8.1;78-82:9;98-98:1;124-130:1;139-139:2;140-140:3;141-141:4;142-145:5;146-152:6;153-159:7;160-166:8;167-174:9;168-168:9.1;177-183:10;184-189:11;190-190:12;191-191:13;192-195:14;196-196:15;197-205:16;209-209:17;210-210:18;211-211:19;212-212:20;212-212:20.1;214-214:21;215-215:22;216-216:23;217-217:24;239-241:1;240-240:1.1;242-251:2;243-247:2.1;255-255:3;256-256:4;257-257:5;258-258:6;259-259:7;260-260:8;261-261:9;262-262:10;263-263:11;264-264:12;265-265:13;266-266:14;267-267:15;268-268:16;269-269:17;270-270:18;271-271:19;272-272:20;273-273:21;274-274:22;275-275:23;276-276:24;277-277:25;278-278:26;279-279:27;280-280:28;281-281:29;282-282:30;283-283:31;284-284:32;285-285:33;286-286:34;287-289:35;290-298:36;299-307:37;308-314:38;315-323:39;324-332:40", "", "259=Invoke/3/5/1,Interface/9/12/1,Invoke/4/5/1,Interface/10/12/1,DeepEqual/1/2/1,Invoke/5/5/1,Interface/11/12/1,Interface/12/12/1,DeepEqual/2/2/1", "", "37:39,38:9,387:50,388:13")]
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
    [GoMemberRecord("A", GoMemberFact.Descriptor, typeof(Anyᴅ))] internal partial struct main_i {}
    internal partial struct main_iᴛ1 {}
    internal partial struct user {}
    [GoMemberRecord("A", GoMemberFact.Descriptor, typeof(Anyᴅ))] [GoMemberRecord("R", GoMemberFact.Descriptor, typeof(Namedᴅ))] [GoMemberRecord("K", GoMemberFact.Descriptor, typeof(go.crypto_package.PublicKeyᴅ))] internal partial struct Δrecord {}
    [GoLocalName("Any", Stored = typeof(object))] public partial interface Anyᴅ {}
    [GoLocalName("Named", Stored = typeof(go.main_package.Namer))] public partial interface Namedᴅ {}
    public partial interface Namer {}
    [GoLocalName("Other", Stored = typeof(object))] public partial interface Otherᴅ {}
    // </TypeAccessibility>

    // Go initializes an imported package before the importing package, for every import
    // form - not only the blank one. .NET would never load an assembly nothing has touched
    // yet, so each import that initializes anything is forced below: once per assembly, and
    // ahead of this package's own `init` functions, which this file being the first compile
    // item of the project guarantees.

    // <ImportInitializers>
    [GoInit] internal static void initᴛᴛimportꓸcrypto() => builtin.initPackage(typeof(crypto_package));
    [GoInit] internal static void initᴛᴛimportꓸencodingꓸjson() => builtin.initPackage(typeof(encoding.json_package));
    [GoInit] internal static void initᴛᴛimportꓸfmt() => builtin.initPackage(typeof(fmt_package));
    [GoInit] internal static void initᴛᴛimportꓸreflect() => builtin.initPackage(typeof(reflect_package));
    [GoInit] internal static void initᴛᴛimportꓸstrings() => builtin.initPackage(typeof(strings_package));
    // </ImportInitializers>
}
