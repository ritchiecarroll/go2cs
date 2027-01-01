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
using context = go.context_package;
using flag = go.github.com.spf13.pflag_package;
using io = go.io_package;
// </ImportedTypeAliases>

using go;
using static go.github.com.spf13.cobra_package;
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
[assembly: GoDynamicTypeLift("7374727563747b6e616d6520737472696e673b2063616c6c656420626f6f6c7d", "Command_commandCalledAs")]
[assembly: GoTypeAlias("Completion", "go.@string")]
[assembly: GoTypeAlias("CompletionFunc", "System.Func<go.ж<go.github.com.spf13.cobra_package.Command>, go.slice<go.@string>, go.@string, (go.slice<go.@string>, go.github.com.spf13.cobra_package.ShellCompDirective)>")]
// </ExportedTypeAliases>

// As types are cast to interfaces in Go source code, the go2cs code converter
// will generate an assembly level `GoImplement` attribute for each unique cast.
// This allows the interface to be implemented in the C# source code using source
// code generation (see go2cs-gen). Resolving each duck-typed cast at compile time
// this way is what keeps startup free of reflection.

// <InterfaceImplementations>
[assembly: GoImplement<bytes_package.Buffer, io_package.StringWriter>(Pointer = true)]
[assembly: GoImplement<bytes_package.Buffer, io_package.Writer>(Pointer = true)]
[assembly: GoImplement<commandSorterByName, sort_package.Interface>]
[assembly: GoImplement<flagCompError, error>(Pointer = true)]
[assembly: GoImplement<os_package.File, io_package.Reader>(Pointer = true)]
[assembly: GoImplement<os_package.File, io_package.StringWriter>(Pointer = true)]
[assembly: GoImplement<strings_package.Builder, io_package.Writer>(Pointer = true)]
// </InterfaceImplementations>

// <ImplicitConversions>
// </ImplicitConversions>

// The struct types whose fields this package reaches through a pointer, as Go spells it, `p.f`:
// go2cs-gen emits a field property on the pointer for each of their fields.
[assembly: GoFieldAccess(typeof(Command))]
[assembly: GoFieldAccess(typeof(Group))]
[assembly: GoFieldAccess(typeof(go.github.com.spf13.pflag_package.Flag))]
[assembly: GoFieldAccess(typeof(go.github.com.spf13.pflag_package.FlagSet))]
[assembly: GoFieldAccess(typeof(tmplFunc))]

// Go source positions are recorded here, one `GoPositionMap` attribute per converted
// source file in this compilation, so that `runtime.Caller` and the tracebacks built on it
// can name the GO file and line a frame was converted from rather than the emitted C# one.
// Each record carries the Go file's identity and an encoded C#-line to Go-line table
// TOGETHER: a frame either has a record and reports a position that exists in the Go tree,
// or has none - golib, the BCL and hand-written conversions - and reports its own C# position.

// <GoSourcePositionMaps>
[assembly: GoPositionMap("github.com/spf13/cobra@v1.10.2/active_help.go", "active_help.cs", "AB1MggACEIKCgpSsgg==")]
[assembly: GoPositionMap("github.com/spf13/cobra@v1.10.2/args.go", "args.cs", "ABs4pIKogrSoooKkqrKGgoKUgoK4qIKogoKClLqCgoKUuoKCgpS6goKClLqikoKCpgADEII=", "75-80:1;85-90:1;95-100:1;105-110:1;115-122:1")]
[assembly: GoPositionMap("github.com/spf13/cobra@v1.10.2/bash_completions.go", "bash_completions.cs", "ACNIgoIA7wLcBYKCggAfPAAIDqaigoKClIKUpoKClJSCgpSUtJSCgpTGlIKClJQACA6CgoKClIKCpoKCgoKUgoKCgpSmgoKCgpSCgrqCgoKKgpTEAAwEooIAARCCpoKSgpSCgpiCpoKClIKCuKaCgoKCgpSCgoKUgpSC3IKCgqaClIK4ooKmlIKCgpSClIKCgoK4ooKClJSCgpSClKaCgoKUgoKCgoKoooKCgpSClIKmgqiCgoKUpA==", "566-579:1;580-588:2;596-612:1", "", "38=activeHelpEnvVar/1/1/363", "729:17")]
[assembly: GoPositionMap("github.com/spf13/cobra@v1.10.2/bash_completionsV2.go", "bash_completionsV2.cs", "ABowgoKCgqaCgoKmALED4gaigoKUpKqC", "", "", "", "482:17")]
[assembly: GoPositionMap("github.com/spf13/cobra@v1.10.2/cobra.go", "cobra.cs", "ACFAAChqgqqCgryiqqIAAhCCgpSUtLS2lJS0tLasgoKUlLSkpKaCrIKClKiCgqaCpoKCksyCgoKUgoKClIKUgoKClIKClIKUuqaCgoKmqIKCgrqCgg==", "182-187:1")]
[assembly: GoPositionMap("github.com/spf13/cobra@v1.10.2/command.go", "command.cs", "AHyaBIKqgqqCroKCqoKqgqqCqIKogoKClKqCqIKogqiCgpaohKiCgoKUqIKCgpSogqqCgoKUgrqCqIKogqiCpoKClIKUpoKClIKUpoKClIKUqqKClIKUgoKCgoKUvIKCpoKUrIKqooKUgpSCgoaCgs6CgqaCpqyCgqikgpSCgpSWgpSsgoKmgpQABBCCgpTMgoKUzIKClKqCgqaClKqCgqaClKqCgqaClKqCgqaClKiCgqaClKaCgoKUpqKCpoKClKaygpSUgpSCgoKClqiogpSCtui8ooKUgpSCgoKWpKiCqIKCgoLopoKsgpSCgoKUlIKClKaCgpSmgoKUgpSCgoKCpqaigoKCgpSCuIamqrKClIKYgoK2goK2goK2graCgqaClJSogoKCgoKCgoKUgoLKqIKCgrqigpSqguaygqaCqoKUgoKqgoaCpoKogoKCgpSCgoKClLiCppSUgoKmgqaCgoiWpoKCgpSClIKCgriCgpSCpoKUgqaCgqaUgoKUgpSCgoKUgpSCgoLKpoKCuIKCvqKCrIKCrKKCqMKCqIKogqiUloKolpiUgoKUlISClIKClKaCgqqCpoKGgoKqgqqCpqaigpSogoKmgoKCgoKUgriClKqChIK2vqKCgoKCgpSUggADEKKCpoKCgoKUlIKUlL6igqaCAAgMgoKClISUgoKCuLaCgoKWgqaCgtyCqIKCgoLMgoKWhIKClKiygoKUhIKClIKClIKCloKUgrqCqIKCgqaogoKCpqiiqLKCgoKCgoKmtJSCgoKCgoKUgoKUgoLMoqiiqKKooqiiqKKogoKUqoKClKiCgqKClJSClIKU2qKClIKClIKCgpS4goKCgqa4goKCyqiCgoKClKiCgoKmqoKClKqCgoKUgoKCpqiCqIKogqiCqqKCpoKmgqYAAhCEgqiCgrqshIKCuqqGgoK8qIKogqqCgoKClKaqopSCooKmqqKUgoKClJSSgqaEgqaCgqqilIKCgpSmgoKmkoKmqoKogoKCgpSUqIKCgoKCgpSCgqiCqIKogqiCqoKogqqCqoKospSCpqiygqaCgpSoooKmgpSClpSEgqaogqqigoKsooKCgqaCppSCzoKCpgAoUoKCgoKUgpSCgpSCgpSCgoKCgoK4goKCgriCgoKC3IKClIKClIKCgoK4gpSCAAgQgoKCgpSCgoKUgpT+goKC", "451-459:1;491-500:1;555-557:1;760-772:1;1187-1195:1;1274-1292:1;1293-1308:2;1505-1535:1;1510-1516:1.1;1519-1527:1.2;1706-1710:1;1731-1736:1;1760-1764:1;1920-1922:1", "", "1038=DisplayName/1/1/4")]
[assembly: GoPositionMap("github.com/spf13/cobra@v1.10.2/command_win.go", "command_win.cs", "ABw4xKKCgoKUgpQ=")]
[assembly: GoPositionMap("github.com/spf13/cobra@v1.10.2/completions.go", "completions.cs", "ACdMlgAIFoIAGIwBogACJIIAAhCCAAIQggADEoKCgpSClIKUgqiCgoKmgpSCqKKCgpSClIKUgpSClIKUgqaClKiiAAoWgoKsgoKCpoKCooSUhK6elqyYpoKCjAAHGLaClIKChoKegoKmlISUnoKCrpyCgpaCpoKEloSCvIKqgqaEgoQAAxKChJa4gpYAARCEloKCgpqGzpKekriChqaKpoSCgoK4goaEgpKCzIiCgoK0zKiChIKCppiCgoIABRAABBSCgoKClJSGgoKmpqKElISUpoKCpoKChAACIIKCpqaClIKChAAFEJKUkqamooamgoKCmoKEhJyUgpa4goKCiIKEnJjchKaChKaCiIK4AAIQsoKmgoS4loKChIK4AAwWlI6ChoK4goKCAB8+gqYAHzqClKaCpgAVKoKmABEegpSogqamooKGgpSCgpS4roKYgIKUgpLIhJScgqiCgqiCAAUSmoSCggACEIKCgpQ=", "161-163:1;242-294:1;444-456:1;461-463:2;469-471:3;505-509:4;632-639:1;644-646:2;647-649:3;828-830:1;864-869:2;892-894:3;914-920:4", "", "159=Sprintf/1/2/1,MinimumNArgs/1/1/6,Sprintf/2/2/8;300=Type/1/3/1,Contains/1/2/1,Type/2/3/2,Contains/2/2/2,Type/3/3/3,HasPrefix/1/1/3;543=Root/1/1/5,Name/1/1/5,Sprintf/1/1/3;560=Name/2/2/1;569=Sprintf/1/2/2,Root/1/1/23,Name/1/1/23,Sprintf/2/2/3;605=Sprintf/1/2/2,Root/1/1/25,Name/1/1/25,Sprintf/2/2/3;647=Sprintf/1/2/2,Root/1/1/14,Name/1/1/14,Sprintf/2/2/3;673=Sprintf/1/2/2,Root/1/1/11,Name/1/1/11,Sprintf/2/2/3", "732:29")]
[assembly: GoPositionMap("github.com/spf13/cobra@v1.10.2/fish_completions.go", "fish_completions.cs", "ABsyhIKClIKClIIA8AHgA4KCgoKoooKClKQ=", "", "", "38=activeHelpEnvVar/1/1/236", "294:17")]
[assembly: GoPositionMap("github.com/spf13/cobra@v1.10.2/flag_groups.go", "flag_groups.cs", "ACFCsoKCgoKUpM6ygoKCgpSkzrKCgoKClqLOgoKmmIKCgsKCgqaAgqSAgqSAgqSmooKCgqamgoKCgoKWgqaCgrjKgoKClIKCgqaCqIKmpqKCgoKCgoKmgqiClKaCgoKCgoKCpoKogpSmgoKCgoKUggACEIKCpoKCgoLCgoKqgoKEggAFEIKUooK8goLOgoKIgoKC", "93-97:1;234-238:1")]
[assembly: GoPositionMap("github.com/spf13/cobra@v1.10.2/powershell_completions.go", "powershell_completions.cs", "ABs4hIKClIKClACcAqYEgoKCgqaigoKUpKiCqoKogqqC", "", "", "37=activeHelpEnvVar/1/1/272", "337:17")]
[assembly: GoPositionMap("github.com/spf13/cobra@v1.10.2/shell_completions.go", "shell_completions.cs", "ABkwgqyCrIKqogACEoKsoqqiAAISgqqCrIKqgg==")]
[assembly: GoPositionMap("github.com/spf13/cobra@v1.10.2/zsh_completions.go", "zsh_completions.cs", "ABsygqqCqIKqggACGKIAAhSipqKCgpSkpoKCgoKmgoKClA==", "", "", "", "64:17")]
// </GoSourcePositionMaps>

namespace go.github.com.spf13;

using static go.github.com.spf13.cobra_package;
using context = go.context_package;
using flag = go.github.com.spf13.pflag_package;
using io = go.io_package;
using ꓸꓸꓸany = variadic<any>;
using ꓸꓸꓸstring = variadic<@string>;
using ꓸꓸꓸжCommand = variadic<ж<cobra_package.Command>>;
using ꓸꓸꓸжGroup = variadic<ж<cobra_package.Group>>;

[GoPackage("cobra", ImportPath = "github.com/spf13/cobra")]
public static partial class cobra_package
{
    // C# nested types declared with no access modifier are always private, and the
    // Go type declarations in this package's converted sources are deliberately
    // bare so they read more like the original Go code. The real accessibility for
    // the types - public for a Go-exported name, internal otherwise - are defined
    // via declarations below.

    // <TypeAccessibility>
    internal partial struct commandSorterByName {}
    internal partial struct flagCompError {}
    internal partial struct tmplFunc {}
    public partial interface SliceValue {}
    public partial struct Command {}
    public partial struct Command_commandCalledAs {}
    public partial struct CompletionOptions {}
    public partial struct FParseErrWhitelist {}
    public partial struct Group {}
    public partial struct ShellCompDirective {}
    // </TypeAccessibility>

    // This package initializes from ᴛᴛinit (package_init.cs). A program's entry point runs
    // it before main; with no Go main to do that (a library used from C#, a test host), this runs it.

    // <PackageInitializers>
    [GoInit] internal static void initᴛᴛpackage() => builtin.initLibrary(ᴛᴛinit);
    // </PackageInitializers>

    // Go initializes an imported package before the importing package, for every import
    // form - not only the blank one. .NET would never load an assembly nothing has touched
    // yet, so each import that initializes anything is forced below: once per assembly, and
    // ahead of this package's own `init` functions, which this file being the first compile
    // item of the project guarantees.

    // <ImportInitializers>
    [GoInit] internal static void initᴛᴛimportꓸbytes() => builtin.initPackage(typeof(bytes_package));
    [GoInit] internal static void initᴛᴛimportꓸcontext() => builtin.initPackage(typeof(context_package));
    [GoInit] internal static void initᴛᴛimportꓸerrors() => builtin.initPackage(typeof(errors_package));
    [GoInit] internal static void initᴛᴛimportꓸfmt() => builtin.initPackage(typeof(fmt_package));
    [GoInit] internal static void initᴛᴛimportꓸgithub_comꓸinconshreveableꓸmousetrap() => builtin.initPackage(typeof(go.github.com.inconshreveable.mousetrap_package));
    [GoInit] internal static void initᴛᴛimportꓸgithub_comꓸspf13ꓸpflag() => builtin.initPackage(typeof(go.github.com.spf13.pflag_package));
    [GoInit] internal static void initᴛᴛimportꓸio() => builtin.initPackage(typeof(io_package));
    [GoInit] internal static void initᴛᴛimportꓸos() => builtin.initPackage(typeof(os_package));
    [GoInit] internal static void initᴛᴛimportꓸpathꓸfilepath() => builtin.initPackage(typeof(path.filepath_package));
    [GoInit] internal static void initᴛᴛimportꓸreflect() => builtin.initPackage(typeof(reflect_package));
    [GoInit] internal static void initᴛᴛimportꓸregexp() => builtin.initPackage(typeof(regexp_package));
    [GoInit] internal static void initᴛᴛimportꓸsort() => builtin.initPackage(typeof(sort_package));
    [GoInit] internal static void initᴛᴛimportꓸstrconv() => builtin.initPackage(typeof(strconv_package));
    [GoInit] internal static void initᴛᴛimportꓸstrings() => builtin.initPackage(typeof(strings_package));
    [GoInit] internal static void initᴛᴛimportꓸsync() => builtin.initPackage(typeof(sync_package));
    [GoInit] internal static void initᴛᴛimportꓸtextꓸtemplate() => builtin.initPackage(typeof(text.template_package));
    [GoInit] internal static void initᴛᴛimportꓸtime() => builtin.initPackage(typeof(time_package));
    [GoInit] internal static void initᴛᴛimportꓸunicode() => builtin.initPackage(typeof(unicode_package));
    // </ImportInitializers>
}

// A Go method is an extension method on its receiver type. The methods of one type are
// in a class of their own beside the package class, so that a method and a package-level
// type, constant or variable can share a name as they do in Go. Each class is declared
// below with the type it holds the methods of; its blocks are in the converted sources,
// in Go's declaration order.

// <MethodHolders>
[GoMethodHost(typeof(cobra_package.Command)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class cobraᴛCommand;
[GoMethodHost(typeof(cobra_package.CompletionOptions)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class cobraᴛCompletionOptions;
[GoMethodHost(typeof(cobra_package.ShellCompDirective)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class cobraᴛShellCompDirective;
[GoMethodHost(typeof(cobra_package.commandSorterByName)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class cobraᴛcommandSorterByName;
[GoMethodHost(typeof(cobra_package.flagCompError)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class cobraᴛflagCompError;
// </MethodHolders>

// A Go method's body sits in its package class beside its type, named with a trailing U+2054 (`String⁔`),
// which no Go identifier can spell. The Go-named extension method its holder declares is a one-line
// forwarder to that body: every call, interface and method set reads the forwarder, and the runtime names
// the body's frame as the Go method.
// <MethodForwarders>
partial class cobraᴛCommand {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static error GenBashCompletion(this ж<Command> Ꮡc, io.Writer w) => cobra_package.GenBashCompletion⁔(Ꮡc, w);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static error GenBashCompletionFile(this ж<Command> Ꮡc, @string filename) => cobra_package.GenBashCompletionFile⁔(Ꮡc, filename);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error genBashCompletion(this ref Command c, io.Writer w, bool includeDesc) => cobra_package.genBashCompletion⁔(ref c, w, includeDesc);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static error GenBashCompletionFileV2(this ж<Command> Ꮡc, @string filename, bool includeDesc) => cobra_package.GenBashCompletionFileV2⁔(Ꮡc, filename, includeDesc);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static error GenBashCompletionV2(this ref Command c, io.Writer w, bool includeDesc) => cobra_package.GenBashCompletionV2⁔(ref c, w, includeDesc);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static context.Context Context(this ref Command c) => cobra_package.Context⁔(ref c);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void SetContext(this ref Command c, context.Context ctx) => cobra_package.SetContext⁔(ref c, ctx);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void SetArgs(this ref Command c, slice<@string> a) => cobra_package.SetArgs⁔(ref c, a);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void SetOutput(this ref Command c, io.Writer output) => cobra_package.SetOutput⁔(ref c, output);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void SetOut(this ref Command c, io.Writer newOut) => cobra_package.SetOut⁔(ref c, newOut);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void SetErr(this ref Command c, io.Writer newErr) => cobra_package.SetErr⁔(ref c, newErr);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void SetIn(this ref Command c, io.Reader newIn) => cobra_package.SetIn⁔(ref c, newIn);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void SetUsageFunc(this ref Command c, Func<ж<Command>, error> f) => cobra_package.SetUsageFunc⁔(ref c, f);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void SetUsageTemplate(this ref Command c, @string s) => cobra_package.SetUsageTemplate⁔(ref c, s);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void SetFlagErrorFunc(this ref Command c, Func<ж<Command>, error, error> f) => cobra_package.SetFlagErrorFunc⁔(ref c, f);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void SetHelpFunc(this ref Command c, Action<ж<Command>, slice<@string>> f) => cobra_package.SetHelpFunc⁔(ref c, f);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void SetHelpCommand(this ref Command c, ж<Command> Ꮡcmd) => cobra_package.SetHelpCommand⁔(ref c, Ꮡcmd);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void SetHelpCommandGroupID(this ref Command c, @string groupID) => cobra_package.SetHelpCommandGroupID⁔(ref c, groupID);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void SetCompletionCommandGroupID(this ж<Command> Ꮡc, @string groupID) => cobra_package.SetCompletionCommandGroupID⁔(Ꮡc, groupID);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void SetHelpTemplate(this ref Command c, @string s) => cobra_package.SetHelpTemplate⁔(ref c, s);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void SetVersionTemplate(this ref Command c, @string s) => cobra_package.SetVersionTemplate⁔(ref c, s);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void SetErrPrefix(this ref Command c, @string s) => cobra_package.SetErrPrefix⁔(ref c, s);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void SetGlobalNormalizationFunc(this ref Command c, Func<ж<flag.FlagSet>, @string, flag.NormalizedName> n) => cobra_package.SetGlobalNormalizationFunc⁔(ref c, n);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static io.Writer OutOrStdout(this ref Command c) => cobra_package.OutOrStdout⁔(ref c);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static io.Writer OutOrStderr(this ref Command c) => cobra_package.OutOrStderr⁔(ref c);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static io.Writer ErrOrStderr(this ref Command c) => cobra_package.ErrOrStderr⁔(ref c);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static io.Reader InOrStdin(this ref Command c) => cobra_package.InOrStdin⁔(ref c);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static io.Writer getOut(this ref Command c, io.Writer def) => cobra_package.getOut⁔(ref c, def);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static io.Writer getErr(this ref Command c, io.Writer def) => cobra_package.getErr⁔(ref c, def);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static io.Reader getIn(this ref Command c, io.Reader def) => cobra_package.getIn⁔(ref c, def);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static Func<ж<Command>, error> /*f*/ UsageFunc(this ж<Command> Ꮡc) => cobra_package.UsageFunc⁔(Ꮡc);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static Func<io.Writer, any, error> getUsageTemplateFunc(this ref Command c) => cobra_package.getUsageTemplateFunc⁔(ref c);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static error Usage(this ж<Command> Ꮡc) => cobra_package.Usage⁔(Ꮡc);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static Action<ж<Command>, slice<@string>> HelpFunc(this ж<Command> Ꮡc) => cobra_package.HelpFunc⁔(Ꮡc);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static Func<io.Writer, any, error> getHelpTemplateFunc(this ref Command c) => cobra_package.getHelpTemplateFunc⁔(ref c);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static error Help(this ж<Command> Ꮡc) => cobra_package.Help⁔(Ꮡc);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string UsageString(this ж<Command> Ꮡc) => cobra_package.UsageString⁔(Ꮡc);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static Func<ж<Command>, error, error> /*f*/ FlagErrorFunc(this ref Command c) => cobra_package.FlagErrorFunc⁔(ref c);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static nint UsagePadding(this ref Command c) => cobra_package.UsagePadding⁔(ref c);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static nint CommandPathPadding(this ref Command c) => cobra_package.CommandPathPadding⁔(ref c);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static nint NamePadding(this ref Command c) => cobra_package.NamePadding⁔(ref c);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string UsageTemplate(this ref Command c) => cobra_package.UsageTemplate⁔(ref c);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string HelpTemplate(this ref Command c) => cobra_package.HelpTemplate⁔(ref c);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string VersionTemplate(this ref Command c) => cobra_package.VersionTemplate⁔(ref c);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static Func<io.Writer, any, error> getVersionTemplateFunc(this ref Command c) => cobra_package.getVersionTemplateFunc⁔(ref c);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string ErrPrefix(this ref Command c) => cobra_package.ErrPrefix⁔(ref c);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static slice<@string> argsMinusFirstX(this ж<Command> Ꮡc, slice<@string> args, @string x) => cobra_package.argsMinusFirstX⁔(Ꮡc, args, x);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static (ж<Command>, slice<@string>, error) Find(this ж<Command> Ꮡc, slice<@string> args) => cobra_package.Find⁔(Ꮡc, args);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string findSuggestions(this ref Command c, @string arg) => cobra_package.findSuggestions⁔(ref c, arg);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static ж<Command> findNext(this ref Command c, @string next) => cobra_package.findNext⁔(ref c, next);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static (ж<Command>, slice<@string>, error) Traverse(this ж<Command> Ꮡc, slice<@string> args) => cobra_package.Traverse⁔(Ꮡc, args);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static slice<@string> SuggestionsFor(this ref Command c, @string typedName) => cobra_package.SuggestionsFor⁔(ref c, typedName);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static void VisitParents(this ref Command c, Action<ж<Command>> fn) => cobra_package.VisitParents⁔(ref c, fn);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static ж<Command> Root(this ж<Command> Ꮡc) => cobra_package.Root⁔(Ꮡc);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static nint ArgsLenAtDash(this ref Command c) => cobra_package.ArgsLenAtDash⁔(ref c);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error /*err*/ execute(this ж<Command> Ꮡc, slice<@string> a) => cobra_package.execute⁔(Ꮡc, a);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void preRun(this ref Command c) => cobra_package.preRun⁔(ref c);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void postRun(this ref Command c) => cobra_package.postRun⁔(ref c);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static error ExecuteContext(this ж<Command> Ꮡc, context.Context ctx) => cobra_package.ExecuteContext⁔(Ꮡc, ctx);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static error Execute(this ж<Command> Ꮡc) => cobra_package.Execute⁔(Ꮡc);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static (ж<Command>, error) ExecuteContextC(this ж<Command> Ꮡc, context.Context ctx) => cobra_package.ExecuteContextC⁔(Ꮡc, ctx);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static (ж<Command> cmd, error err) ExecuteC(this ж<Command> Ꮡc) => cobra_package.ExecuteC⁔(Ꮡc);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static error ValidateArgs(this ж<Command> Ꮡc, slice<@string> args) => cobra_package.ValidateArgs⁔(Ꮡc, args);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static error ValidateRequiredFlags(this ref Command c) => cobra_package.ValidateRequiredFlags⁔(ref c);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void checkCommandGroups(this ref Command c) => cobra_package.checkCommandGroups⁔(ref c);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void InitDefaultHelpFlag(this ж<Command> Ꮡc) => cobra_package.InitDefaultHelpFlag⁔(Ꮡc);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void InitDefaultVersionFlag(this ж<Command> Ꮡc) => cobra_package.InitDefaultVersionFlag⁔(Ꮡc);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void InitDefaultHelpCmd(this ж<Command> Ꮡc) => cobra_package.InitDefaultHelpCmd⁔(Ꮡc);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void ResetCommands(this ref Command c) => cobra_package.ResetCommands⁔(ref c);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static slice<ж<Command>> Commands(this ref Command c) => cobra_package.Commands⁔(ref c);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void AddCommand(this ж<Command> Ꮡc, params ꓸꓸꓸжCommand cmdsʗp) => cobra_package.AddCommand⁔(Ꮡc, cmdsʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static slice<ж<Group>> Groups(this ref Command c) => cobra_package.Groups⁔(ref c);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static bool AllChildCommandsHaveGroup(this ref Command c) => cobra_package.AllChildCommandsHaveGroup⁔(ref c);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static bool ContainsGroup(this ref Command c, @string groupID) => cobra_package.ContainsGroup⁔(ref c, groupID);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void AddGroup(this ref Command c, params ꓸꓸꓸжGroup groupsʗp) => cobra_package.AddGroup⁔(ref c, groupsʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void RemoveCommand(this ref Command c, params ꓸꓸꓸжCommand cmdsʗp) => cobra_package.RemoveCommand⁔(ref c, cmdsʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void Print(this ref Command c, params ꓸꓸꓸany iʗp) => cobra_package.Print⁔(ref c, iʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void Println(this ref Command c, params ꓸꓸꓸany iʗp) => cobra_package.Println⁔(ref c, iʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void Printf(this ref Command c, @string format, params ꓸꓸꓸany iʗp) => cobra_package.Printf⁔(ref c, format, iʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void PrintErr(this ref Command c, params ꓸꓸꓸany iʗp) => cobra_package.PrintErr⁔(ref c, iʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void PrintErrln(this ref Command c, params ꓸꓸꓸany iʗp) => cobra_package.PrintErrln⁔(ref c, iʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void PrintErrf(this ref Command c, @string format, params ꓸꓸꓸany iʗp) => cobra_package.PrintErrf⁔(ref c, format, iʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string CommandPath(this ref Command c) => cobra_package.CommandPath⁔(ref c);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string DisplayName(this ref Command c) => cobra_package.DisplayName⁔(ref c);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string UseLine(this ref Command c) => cobra_package.UseLine⁔(ref c);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void DebugFlags(this ж<Command> Ꮡc) => cobra_package.DebugFlags⁔(Ꮡc);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string Name(this ref Command c) => cobra_package.Name⁔(ref c);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static bool HasAlias(this ref Command c, @string s) => cobra_package.HasAlias⁔(ref c, s);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string CalledAs(this ref Command c) => cobra_package.CalledAs⁔(ref c);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static bool hasNameOrAliasPrefix(this ref Command c, @string prefix) => cobra_package.hasNameOrAliasPrefix⁔(ref c, prefix);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string NameAndAliases(this ref Command c) => cobra_package.NameAndAliases⁔(ref c);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static bool HasExample(this ref Command c) => cobra_package.HasExample⁔(ref c);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static bool Runnable(this ref Command c) => cobra_package.Runnable⁔(ref c);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static bool HasSubCommands(this ref Command c) => cobra_package.HasSubCommands⁔(ref c);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static bool IsAvailableCommand(this ж<Command> Ꮡc) => cobra_package.IsAvailableCommand⁔(Ꮡc);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static bool IsAdditionalHelpTopicCommand(this ref Command c) => cobra_package.IsAdditionalHelpTopicCommand⁔(ref c);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static bool HasHelpSubCommands(this ref Command c) => cobra_package.HasHelpSubCommands⁔(ref c);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static bool HasAvailableSubCommands(this ref Command c) => cobra_package.HasAvailableSubCommands⁔(ref c);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static bool HasParent(this ref Command c) => cobra_package.HasParent⁔(ref c);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static Func<ж<flag.FlagSet>, @string, flag.NormalizedName> GlobalNormalizationFunc(this ref Command c) => cobra_package.GlobalNormalizationFunc⁔(ref c);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static ж<flag.FlagSet> Flags(this ref Command c) => cobra_package.Flags⁔(ref c);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static ж<flag.FlagSet> LocalNonPersistentFlags(this ж<Command> Ꮡc) => cobra_package.LocalNonPersistentFlags⁔(Ꮡc);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static ж<flag.FlagSet> LocalFlags(this ж<Command> Ꮡc) => cobra_package.LocalFlags⁔(Ꮡc);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static ж<flag.FlagSet> InheritedFlags(this ж<Command> Ꮡc) => cobra_package.InheritedFlags⁔(Ꮡc);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static ж<flag.FlagSet> NonInheritedFlags(this ж<Command> Ꮡc) => cobra_package.NonInheritedFlags⁔(Ꮡc);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static ж<flag.FlagSet> PersistentFlags(this ref Command c) => cobra_package.PersistentFlags⁔(ref c);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void ResetFlags(this ref Command c) => cobra_package.ResetFlags⁔(ref c);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static bool HasFlags(this ref Command c) => cobra_package.HasFlags⁔(ref c);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static bool HasPersistentFlags(this ref Command c) => cobra_package.HasPersistentFlags⁔(ref c);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static bool HasLocalFlags(this ж<Command> Ꮡc) => cobra_package.HasLocalFlags⁔(Ꮡc);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static bool HasInheritedFlags(this ж<Command> Ꮡc) => cobra_package.HasInheritedFlags⁔(Ꮡc);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static bool HasAvailableFlags(this ref Command c) => cobra_package.HasAvailableFlags⁔(ref c);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static bool HasAvailablePersistentFlags(this ref Command c) => cobra_package.HasAvailablePersistentFlags⁔(ref c);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static bool HasAvailableLocalFlags(this ж<Command> Ꮡc) => cobra_package.HasAvailableLocalFlags⁔(Ꮡc);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static bool HasAvailableInheritedFlags(this ж<Command> Ꮡc) => cobra_package.HasAvailableInheritedFlags⁔(Ꮡc);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static ж<flag.Flag> /*flag*/ Flag(this ж<Command> Ꮡc, @string name) => cobra_package.Flag⁔(Ꮡc, name);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static ж<flag.Flag> /*flag*/ persistentFlag(this ж<Command> Ꮡc, @string name) => cobra_package.persistentFlag⁔(Ꮡc, name);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static error ParseFlags(this ж<Command> Ꮡc, slice<@string> args) => cobra_package.ParseFlags⁔(Ꮡc, args);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static ж<Command> Parent(this ref Command c) => cobra_package.Parent⁔(ref c);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void mergePersistentFlags(this ж<Command> Ꮡc) => cobra_package.mergePersistentFlags⁔(Ꮡc);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void updateParentsPflags(this ж<Command> Ꮡc) => cobra_package.updateParentsPflags⁔(Ꮡc);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static error RegisterFlagCompletionFunc(this ж<Command> Ꮡc, @string flagName, CompletionFunc f) => cobra_package.RegisterFlagCompletionFunc⁔(Ꮡc, flagName, f);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static (CompletionFunc, bool) GetFlagCompletionFunc(this ж<Command> Ꮡc, @string flagName) => cobra_package.GetFlagCompletionFunc⁔(Ꮡc, flagName);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void initCompleteCmd(this ж<Command> Ꮡc, slice<@string> args) => cobra_package.initCompleteCmd⁔(Ꮡc, args);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (ж<Command>, slice<Completion>, ShellCompDirective, error) getCompletions(this ж<Command> Ꮡc, slice<@string> args) => cobra_package.getCompletions⁔(Ꮡc, args);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void InitDefaultCompletionCmd(this ж<Command> Ꮡc, params ꓸꓸꓸstring argsʗp) => cobra_package.InitDefaultCompletionCmd⁔(Ꮡc, argsʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static error GenFishCompletion(this ref Command c, io.Writer w, bool includeDesc) => cobra_package.GenFishCompletion⁔(ref c, w, includeDesc);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static error GenFishCompletionFile(this ж<Command> Ꮡc, @string filename, bool includeDesc) => cobra_package.GenFishCompletionFile⁔(Ꮡc, filename, includeDesc);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void MarkFlagsRequiredTogether(this ж<Command> Ꮡc, params ꓸꓸꓸstring flagNamesʗp) => cobra_package.MarkFlagsRequiredTogether⁔(Ꮡc, flagNamesʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void MarkFlagsOneRequired(this ж<Command> Ꮡc, params ꓸꓸꓸstring flagNamesʗp) => cobra_package.MarkFlagsOneRequired⁔(Ꮡc, flagNamesʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void MarkFlagsMutuallyExclusive(this ж<Command> Ꮡc, params ꓸꓸꓸstring flagNamesʗp) => cobra_package.MarkFlagsMutuallyExclusive⁔(Ꮡc, flagNamesʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static error ValidateFlagGroups(this ref Command c) => cobra_package.ValidateFlagGroups⁔(ref c);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void enforceFlagGroupsForCompletion(this ref Command c) => cobra_package.enforceFlagGroupsForCompletion⁔(ref c);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error genPowerShellCompletion(this ref Command c, io.Writer w, bool includeDesc) => cobra_package.genPowerShellCompletion⁔(ref c, w, includeDesc);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error genPowerShellCompletionFile(this ж<Command> Ꮡc, @string filename, bool includeDesc) => cobra_package.genPowerShellCompletionFile⁔(Ꮡc, filename, includeDesc);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static error GenPowerShellCompletionFile(this ж<Command> Ꮡc, @string filename) => cobra_package.GenPowerShellCompletionFile⁔(Ꮡc, filename);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static error GenPowerShellCompletion(this ref Command c, io.Writer w) => cobra_package.GenPowerShellCompletion⁔(ref c, w);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static error GenPowerShellCompletionFileWithDesc(this ж<Command> Ꮡc, @string filename) => cobra_package.GenPowerShellCompletionFileWithDesc⁔(Ꮡc, filename);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static error GenPowerShellCompletionWithDesc(this ref Command c, io.Writer w) => cobra_package.GenPowerShellCompletionWithDesc⁔(ref c, w);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static error MarkFlagRequired(this ref Command c, @string name) => cobra_package.MarkFlagRequired⁔(ref c, name);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static error MarkPersistentFlagRequired(this ref Command c, @string name) => cobra_package.MarkPersistentFlagRequired⁔(ref c, name);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static error MarkFlagFilename(this ref Command c, @string name, params ꓸꓸꓸstring extensionsʗp) => cobra_package.MarkFlagFilename⁔(ref c, name, extensionsʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static error MarkFlagCustom(this ref Command c, @string name, @string f) => cobra_package.MarkFlagCustom⁔(ref c, name, f);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static error MarkPersistentFlagFilename(this ref Command c, @string name, params ꓸꓸꓸstring extensionsʗp) => cobra_package.MarkPersistentFlagFilename⁔(ref c, name, extensionsʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static error MarkFlagDirname(this ref Command c, @string name) => cobra_package.MarkFlagDirname⁔(ref c, name);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static error MarkPersistentFlagDirname(this ref Command c, @string name) => cobra_package.MarkPersistentFlagDirname⁔(ref c, name);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static error GenZshCompletionFile(this ж<Command> Ꮡc, @string filename) => cobra_package.GenZshCompletionFile⁔(Ꮡc, filename);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static error GenZshCompletion(this ref Command c, io.Writer w) => cobra_package.GenZshCompletion⁔(ref c, w);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static error GenZshCompletionFileNoDesc(this ж<Command> Ꮡc, @string filename) => cobra_package.GenZshCompletionFileNoDesc⁔(Ꮡc, filename);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static error GenZshCompletionNoDesc(this ref Command c, io.Writer w) => cobra_package.GenZshCompletionNoDesc⁔(ref c, w);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static error MarkZshCompPositionalArgumentFile(this ref Command c, nint argPosition, params ꓸꓸꓸstring patternsʗp) => cobra_package.MarkZshCompPositionalArgumentFile⁔(ref c, argPosition, patternsʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static error MarkZshCompPositionalArgumentWords(this ref Command c, nint argPosition, params ꓸꓸꓸstring wordsʗp) => cobra_package.MarkZshCompPositionalArgumentWords⁔(ref c, argPosition, wordsʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error genZshCompletionFile(this ж<Command> Ꮡc, @string filename, bool includeDesc) => cobra_package.genZshCompletionFile⁔(Ꮡc, filename, includeDesc);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error genZshCompletion(this ref Command c, io.Writer w, bool includeDesc) => cobra_package.genZshCompletion⁔(ref c, w, includeDesc);
}
partial class cobraᴛCompletionOptions {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void SetDefaultShellCompDirective(this ref CompletionOptions receiver, ShellCompDirective directiveʗp) => cobra_package.SetDefaultShellCompDirective⁔(ref receiver, directiveʗp);
}
partial class cobraᴛShellCompDirective {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string @string(this ShellCompDirective d) => cobra_package.string⁔(d);
}
partial class cobraᴛcommandSorterByName {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static nint Len(this commandSorterByName c) => cobra_package.Len⁔(c);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void Swap(this commandSorterByName c, nint i, nint j) => cobra_package.Swap⁔(c, i, j);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static bool Less(this commandSorterByName c, nint i, nint j) => cobra_package.Less⁔(c, i, j);
}
partial class cobraᴛflagCompError {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string Error(this ref flagCompError e) => cobra_package.Error⁔(ref e);
}
// </MethodForwarders>
