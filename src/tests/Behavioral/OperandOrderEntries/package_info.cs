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
// </ExportedTypeAliases>

// As types are cast to interfaces in Go source code, the go2cs code converter
// will generate an assembly level `GoImplement` attribute for each unique cast.
// This allows the interface to be implemented in the C# source code using source
// code generation (see go2cs-gen). Resolving each duck-typed cast at compile time
// this way is what keeps startup free of reflection.

// <InterfaceImplementations>
// </InterfaceImplementations>

// <ImplicitConversions>
// </ImplicitConversions>

// The struct types whose fields this package reaches through a pointer, as Go spells it, `p.f`:
// go2cs-gen emits a field property on the pointer for each of their fields.
[assembly: GoFieldAccess(typeof(pt))]

// Go source positions are recorded here, one `GoPositionMap` attribute per converted
// source file in this compilation, so that `runtime.Caller` and the tracebacks built on it
// can name the GO file and line a frame was converted from rather than the emitted C# one.
// Each record carries the Go file's identity and an encoded C#-line to Go-line table
// TOGETHER: a frame either has a record and reports a position that exists in the Go tree,
// or has none - golib, the BCL and hand-written conversions - and reports its own C# position.

// <GoSourcePositionMaps>
[assembly: GoPositionMap("comparisons.go", "comparisons.cs", "AAwcggAJDIKCgoKUgICAgICSkICSkICSgpCApJDSkKKQopCikKKQopCioLKQopCikKKQopCykpKSsOKgopKikMKCkoKAoqSCkoKSgpI=", "21-26:1;27-27:2;28-28:3;29-29:4;30-30:5;31-31:6;33-33:7;34-34:8;35-35:9;36-36:10;37-37:11;38-38:12;39-39:13;40-40:14;41-41:15;42-42:16;43-43:17;44-44:18;45-45:19;46-46:20;47-47:21;48-48:22;49-49:23;50-50:24;51-51:25;52-52:26;53-53:27")]
[assembly: GoPositionMap("main.go", "main.cs", "AA0igoKCgoKCgqSogpKogoKCgoKCgoKCqJSAgKSwopKgooKUgoKCpoKAooCigKKAooCSgKKAkoCSgJKAkoCigJKAkoCSgJKAkoCSgJKAkoCAkoCSgJKAkoCSgJKAkoCigLKAkJKAkJKAkJKAoJKAgJCSgJCSgJCSgJCSgpKmgKKClLS0xoKUtLTGgpSCxoAADAKAsoCygPKAgLKAkoCSgJKAkoCigICAkoCAoPaCgoKQgICSkoKAgJKSlIKCgICSpICigKKA4oCigLKCgoCAkrKUgJCSgICygpKmgoKmgJCSgJCCgLKAooKEgICSlLS0tKSCpNqAgKKSsA==", "66-66:1;67-67:2;68-68:3;69-69:4;70-70:5;71-71:6;72-72:7;73-73:8;74-74:9;75-75:10;76-76:11;77-77:12;78-78:13;79-79:14;80-80:15;81-81:16;82-82:17;83-83:18;84-84:19;85-85:20;86-86:21;87-87:22;88-88:23;89-89:24;90-90:25;91-91:26;92-92:27;93-93:28;94-94:29;95-95:30;96-96:31;97-97:32;98-98:33;99-99:34;100-100:35;101-101:36;102-106:37;107-107:38;108-117:39;118-127:40;128-134:41;135-135:42;136-136:43;137-137:44;138-138:45;139-139:46;140-140:47;141-141:48;142-142:49;143-143:50;144-144:51;145-145:52;146-146:53;150-158:1;152-152:1.1;155-155:1.2;159-163:2;161-161:2.1;164-164:3;165-165:4;166-166:5;167-167:6;168-168:7;169-174:8;171-171:8.1;175-175:9;176-176:10;176-176:10.1;177-181:11;182-186:12;187-187:13;188-188:14;189-189:15;190-190:16;191-210:17;194-194:17.1", "", "", "432:21")]
[assembly: GoPositionMap("written.go", "written.cs", "AAsOggAGEoKCgKaCgrCAkqKwxILGlNiywICigoKClrKQgICykICAspCAgLKQgICykICAspKCpLaSgoKCxraQgIDEwICigpKClqKgog==", "18-18:1;19-19:2;24-24:3;25-25:4;26-26:5;26-26:5.1;29-29:6;34-34:7;39-39:8;47-47:9;47-47:9.1;48-48:10;48-48:10.1;49-49:11;49-49:11.1;50-50:12;50-50:12.1;51-51:13;51-51:13.1;52-58:14;53-57:14.1;59-68:15;60-67:15.1;69-69:16;69-69:16.1;71-71:17;78-81:18;79-79:18.1", "", "125=Invoke/1/2/4;135=Invoke/1/2/7;171=Invoke/1/1/3", "", "176:49,177:13")]
[assembly: GoPositionMap("writtenoldloop.go", "writtenoldloop.cs", "AAcQgpTCgrCAopSC", "13-13:1")]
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
    internal partial struct arr {}
    [GoValueClone("@in")] internal partial struct box {}
    [GoValueClone("a")] internal partial struct cell {}
    [GoLocalName("h")] [GoValueClone("a")] internal partial struct init_h {}
    internal partial struct key {}
    internal partial struct pt {}
    // </TypeAccessibility>

    // Go initializes the packages of a program, then runs main. This program's packages initialize from
    // ᴛᴛinit (package_init.cs), which the entry point runs before main, outside every
    // module initializer. Registering it here, first, tells the imported packages that it will.

    // <PackageInitializers>
    [GoInit] internal static void initᴛᴛprogram() => builtin.initProgram(ᴛᴛinit);
    // </PackageInitializers>

    // Go initializes an imported package before the importing package, for every import
    // form - not only the blank one. .NET would never load an assembly nothing has touched
    // yet, so each import that initializes anything is forced below: once per assembly, and
    // ahead of this package's own `init` functions, which this file being the first compile
    // item of the project guarantees.

    // <ImportInitializers>
    [GoInit] internal static void initᴛᴛimportꓸfmt() => builtin.initPackage(typeof(fmt_package));
    // </ImportInitializers>
}
