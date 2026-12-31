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
using System.ComponentModel;
using System.Diagnostics;
using System.Runtime.CompilerServices;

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
[assembly: GoImplement<item, source>(Pointer = true)]
[assembly: GoImplement<leaf, getter>(Pointer = true)]
// </InterfaceImplementations>

// <ImplicitConversions>
// </ImplicitConversions>

// The struct types whose fields this package reaches through a pointer, as Go spells it, `p.f`:
// go2cs-gen emits a field property on the pointer for each of their fields.
[assembly: GoFieldAccess(typeof(box))]
[assembly: GoFieldAccess(typeof(branch))]
[assembly: GoFieldAccess(typeof(holder))]
[assembly: GoFieldAccess(typeof(inner))]
[assembly: GoFieldAccess(typeof(item))]
[assembly: GoFieldAccess(typeof(node))]
[assembly: GoFieldAccess(typeof(tree))]

// Go source positions are recorded here, one `GoPositionMap` attribute per converted
// source file in this compilation, so that `runtime.Caller` and the tracebacks built on it
// can name the GO file and line a frame was converted from rather than the emitted C# one.
// Each record carries the Go file's identity and an encoded C#-line to Go-line table
// TOGETHER: a frame either has a record and reports a position that exists in the Go tree,
// or has none - golib, the BCL and hand-written conversions - and reports its own C# position.

// <GoSourcePositionMaps>
[assembly: GoPositionMap("boxed.go", "boxed.cs", "AA8YggAUJoCApKCAooCAooCAooCAooCAooCApIKCgoKCgoKClJCSkJKQkpCSkKKQkpCSkJKQkpCAkpCAkJKQwJKQopCSkJCikJCykJKQgIKQkpCSkJKQopCSkKKQspCikLKQkpCSkKKQkpCikKKQopCSkKKQkpCSkJKQkpCSkJKQgICykKKQopCikKKQopCikKKQopDCkKKQ", "51-51:1;52-52:2;53-53:3;54-54:4;55-55:5;56-56:6;57-57:7;58-58:8;59-59:9;60-60:10;61-61:11;62-62:12;63-63:13;64-64:14;65-65:15;65-65:15.1;66-66:16;66-66:16.1;67-67:17;68-68:18;69-69:19;70-70:20;71-71:21;72-72:22;73-73:23;74-74:24;75-75:25;76-76:26;77-77:27;78-78:28;79-79:29;80-80:30;81-81:31;82-82:32;83-83:33;84-84:34;85-85:35;86-86:36;87-87:37;88-88:38;89-89:39;90-90:40;91-91:41;92-92:42;93-93:43;93-93:43.1;94-94:44;95-95:45;96-96:46;97-97:47;98-98:48;99-99:49;100-100:50;101-101:51;102-102:52;103-103:53;104-104:54", "74=main.leaf.v;75=main.leaf.v;76=main.leaf.v;77=main.leaf.v", "", "173:27")]
[assembly: GoPositionMap("boxedValues.go", "boxedValues.cs", "AAsSggALFICAgKqAgICAgKKAgKKAgKKClKKClLTEyIKCgtiUgoCSgpSUgoCSgJKAkoCigKKAooCigLKAsoCygLKAsoCygLKAsoCygMKAwoDSgLKAkoCygICSgLKAwoDCgLKAwoDSgJKAooDCgMKAwoCygoKAgICSgpSCgoCAkoKStICAgICQooCAgICQgKKAgICAkKKAgICAkLKCgoCAkpKUgJKAkoCAgJKAgJCSgICQkoCwkoCAkoCwkoCAsoCAwoCA0oCSgJKAgLKAgICCgKCAgoKClIKylIKClICSgLKCgoLEgA==", "53-53:1;60-60:1;61-61:2;62-62:3;63-63:4;64-64:5;65-65:6;66-66:7;67-67:8;68-68:9;69-69:10;70-70:11;71-71:12;72-72:13;73-73:14;74-74:15;75-75:16;76-76:17;77-77:18;78-78:19;79-79:20;80-80:21;81-81:22;82-82:23;83-83:24;84-84:25;85-85:26;86-86:27;87-87:28;88-88:29;89-89:30;90-90:31;91-91:32;92-92:33;93-93:34;94-94:35;95-100:36;97-97:36.1;101-107:37;103-103:37.1;108-108:38;108-108:38.1;109-109:39;109-109:39.1;110-110:40;110-110:40.1;111-111:41;111-111:41.1;112-117:42;114-114:42.1;118-118:43;119-119:44;120-120:45;121-121:46;122-122:47;123-123:48;124-124:49;125-125:50;126-126:51;126-126:51.1;127-127:52;127-127:52.1;128-128:53;128-128:53.1;129-129:54;130-130:55;131-131:56;132-132:57;133-133:58;134-137:59;138-141:60;142-145:61;146-146:62;147-147:63;148-152:64;153-153:65", "63=main.item.v;64=main.item.v;67=main.item.v;68=main.item.v;72=main.item.v;73=main.item.v;75=main.item.v;76=main.item.v;77=main.item.v;78=main.item.v;84=main.item.v;85=main.item.v;87=main.item.v;88=main.item.v;90=main.item.v;92=main.item.v;93=main.item.v;109=main.item.v;110=main.item.v;111=main.item.v;115=main.item.v;121=main.item.v;122=main.item.v;123=main.item.v;125=main.item.v;127=main.item.v;128=main.item.v;131=main.item.v;133=main.item.v;139=main.item.v;147=main.item.v", "", "410:27,416:31", "84:40,85:9")]
[assembly: GoPositionMap("main.go", "main.cs", "AA0agrqCgJKCgpSCgJKCgqaCgJKCgqaCgJKCpoKAkpKCpoKAkoKmgoCSgqaCgJKCpoKAkoKmgoCSgqaCgJKCpoKAkpKmgoCSgoKWgoCSgqaCgJKCppSCgJKCloKAkoKmgoCSkqaCgJKCtqKAkoKClrKAkoKCpqKAkoKCloKAkoKSyIKAkpKUpoKAkpSYgoKUgpSClIKClIK4goKCgpCSkJKQkpCSkKKQkpCSkICSkKKQkpCSkKSCgKKAkoC0gJKAkoCAkoCSgKKAkpCSgJKAkoCSgJKAkoCSgJKQpIKQgICSgpKAkpKSgoKAkoKQkoKQkoKCgoKgkpCSkJKAkqCSoJKgkoKgkpbAgJKCgoKCgoKClqCSoJKCgoI=", "20-20:1;26-26:1;33-33:1;40-40:1;46-46:1;53-53:1;59-59:1;65-65:1;71-71:1;77-77:1;83-83:1;89-89:1;95-95:1;102-102:1;108-108:1;116-116:1;122-122:1;128-128:1;134-134:1;140-140:1;147-147:1;154-154:1;155-155:2;161-161:1;169-169:1;177-177:1;207-207:1;208-208:2;209-209:3;210-210:4;211-211:5;212-212:6;213-213:7;214-214:8;215-215:9;216-216:10;217-217:11;218-218:12;221-221:13;222-222:14;223-223:15;225-225:16;226-226:17;227-227:18;228-228:19;229-229:20;230-230:21;231-231:22;232-232:23;233-233:24;234-234:25;235-235:26;236-236:27;237-237:28;238-238:29;239-239:30;242-242:31;244-248:32;245-245:32.1;250-250:33;252-252:34;254-254:35;259-259:36;260-260:37;261-261:38;262-262:39;263-263:40;264-264:41;265-265:42;267-267:43;271-271:44;282-282:45;283-283:46", "", "388=Invoke/1/1/4", "", "20:39,21:9,28:41,29:9,37:42,38:9,46:42,47:9,54:44,55:9,64:42,65:9,72:41,73:9,80:41,81:9,88:41,89:9,96:43,97:9,104:41,105:9,112:42,113:9,121:43,122:9,129:42,130:9,137:40,138:9,147:41,148:9,154:42,155:9,162:41,163:9,171:40,172:9,182:39,183:9,193:41,194:9,204:38,205:9,212:40,213:9,224:40,225:9,235:42,236:9,390:47,391:13")]
[assembly: GoPositionMap("receivers.go", "receivers.cs", "AAwUgoKCAB4mgICkgICkgICkgoK4ooCSkpSigJKCspaCgoKCgoKCgoKCgoKUkKKQopCikKKQopCikKKQkoCSgICikKKQopCSkJKQopCikKKAopCikKKAopCykKKQsoCykoKCkJKSloCygOKAsoKCgtSAxJCggIKQoICCkKCAgpCggIKQoICCgKCAgpCgpJCikKKQooDCgMKAoICCkKKQopCigLSSkqaSgqaSoqaSpMaQkMSCgoKCgoKCgqaAgKaigJKSloKAkrKClIKAkpKWgoKCgpSCgpSkgoKUpIKClKSCgpSClMSkgoKUgoKkgpS01oKCgoKUpIKSlKSCgJKSlIKCgoKkgoKCgpKmgoKCgqSCgpKCpIKCktiWooCSgpI=", "45-45:1;50-50:1;70-70:1;71-71:2;72-72:3;73-73:4;74-74:5;75-75:6;76-76:7;77-77:8;78-78:9;79-79:10;80-80:11;81-81:12;82-82:13;83-83:14;84-84:15;85-85:16;86-86:17;87-87:18;88-88:19;89-89:20;90-90:21;91-91:22;92-92:23;93-93:24;94-94:25;95-100:26;98-98:26.1;103-103:27;104-104:28;105-105:29;106-110:30;111-111:31;113-113:32;114-114:33;115-115:34;116-116:35;117-117:36;118-118:37;119-119:38;121-121:39;122-122:40;123-123:41;124-124:42;125-125:43;126-126:44;127-127:45;128-128:46;129-129:47;130-130:48;132-136:49;137-141:50;142-146:51;147-152:52;153-153:53;153-153:53.1;170-170:1;176-176:1;182-182:1;188-192:1;193-198:2;199-204:3;205-210:4;211-221:5;222-229:6;230-237:7;238-245:8;246-251:9;252-256:10;253-253:10.1;257-262:11;263-270:12;271-276:13;277-282:14;283-287:15;294-294:1", "124=main.part.v;125=main.part.v", "", "288:27,349:27,454:23", "71:49,72:9,81:41,82:9,230:52,231:13,431:48,432:9,439:49,440:9,450:51,451:9,592:47,593:9")]
// </GoSourcePositionMaps>

namespace go;

using static go.main_package;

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
    internal partial interface face {}
    internal partial interface getter {}
    internal partial interface source {}
    internal partial struct anyPair {}
    [GoBoxViews] [GoValueClone("arr")] internal partial struct box {}
    [GoBoxViews] [GoValueClone("arr")] internal partial struct branch {}
    [GoBoxViews] internal partial struct deep {}
    [GoBoxViews] internal partial struct holder {}
    [GoBoxViews] internal partial struct inner {}
    internal partial struct item {}
    internal partial struct leaf {}
    [GoValueClone("a")] internal partial struct node {}
    [GoBoxViews] internal partial struct outer {}
    internal partial struct outerPtr {}
    internal partial struct part {}
    internal partial struct tail {}
    [GoBoxViews] [GoValueClone("branch")] internal partial struct tree {}
    internal partial struct twoAny {}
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

// A Go method is an extension method on its receiver type. The methods of one type are
// in a class of their own beside the package class, so that a method and a package-level
// type, constant or variable can share a name as they do in Go. Each class is declared
// below with the type it holds the methods of; its blocks are in the converted sources,
// in Go's declaration order.

// <MethodHolders>
[GoMethodHost(typeof(main_package.holder)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class mainᴛholder;
// </MethodHolders>

// A Go method's body sits in its package class beside its type, named with a trailing U+2054 (`String⁔`),
// which no Go identifier can spell. The Go-named extension method its holder declares is a one-line
// forwarder to that body: every call, interface and method set reads the forwarder, and the runtime names
// the body's frame as the Go method.
// <MethodForwarders>
partial class mainᴛholder {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static nint inc(this ref holder b) => main_package.inc⁔(ref b);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] internal static nint swap(this ref holder b) => main_package.swap⁔(ref b);
}
// </MethodForwarders>
