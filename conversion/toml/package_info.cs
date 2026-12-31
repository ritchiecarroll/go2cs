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
using encoding = go.encoding_package;
using reflect = go.reflect_package;
// </ImportedTypeAliases>

using go;
using static go.github.com.BurntSushi.toml_package;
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
[assembly: GoDynamicTypeLift("696e746572666163657b5573616765282920737472696e677d", "ErrorWithUsage_type")]
[assembly: GoDynamicTypeLift("7374727563747b666d7420737472696e673b207a6f6e65202a74696d652e4c6f636174696f6e7d", "dtTypesᴛ1")]
[assembly: GoDynamicTypeLift("7374727563747b73796e632e52574d757465783b206d206d61705b7265666c6563742e547970655d5b5d6769746875622e636f6d2f4275726e7453757368692f746f6d6c2e6669656c647d", "fieldCacheᴛ1")]
[assembly: GoTypeAlias("TextMarshaler", "go.encoding_package.TextMarshaler")]
[assembly: GoTypeAlias("TextUnmarshaler", "go.encoding_package.TextUnmarshaler")]
// </ExportedTypeAliases>

// As types are cast to interfaces in Go source code, the go2cs code converter
// will generate an assembly level `GoImplement` attribute for each unique cast.
// This allows the interface to be implemented in the C# source code using source
// code generation (see go2cs-gen). Resolving each duck-typed cast at compile time
// this way is what keeps startup free of reflection.

// <InterfaceImplementations>
[assembly: GoImplement<ParseError, error>]
[assembly: GoImplement<bufio_package.Writer, io_package.Writer>(Pointer = true)]
[assembly: GoImplement<byIndex, sort_package.Interface>]
[assembly: GoImplement<byName, sort_package.Interface>]
[assembly: GoImplement<bytes_package.Buffer, io_package.Writer>(Pointer = true)]
[assembly: GoImplement<bytes_package.Reader, io_package.Reader>(Pointer = true)]
[assembly: GoImplement<errLexControl, error>]
[assembly: GoImplement<errLexEscape, error>]
[assembly: GoImplement<errLexStringNL, error>]
[assembly: GoImplement<errLexUTF8, error>]
[assembly: GoImplement<errParseDate, error>]
[assembly: GoImplement<errParseDuration, error>]
[assembly: GoImplement<errParseRange, error>]
[assembly: GoImplement<errUnsafeFloat, error>]
[assembly: GoImplement<go.io.fs_package.File, io_package.Reader>]
[assembly: GoImplement<os_package.File, io_package.Reader>(Pointer = true)]
[assembly: GoImplement<strings_package.Builder, io_package.Writer>(Pointer = true)]
[assembly: GoImplement<strings_package.Reader, io_package.Reader>(Pointer = true)]
[assembly: GoImplement<tomlBaseType, tomlType>]
[assembly: GoImplement<tomlEncodeError, error>(Promoted = true)]
// </InterfaceImplementations>

// <ImplicitConversions>
// </ImplicitConversions>

// The struct types whose fields this package reaches through a pointer, as Go spells it, `p.f`:
// go2cs-gen emits a field property on the pointer for each of their fields.
[assembly: GoFieldAccess(typeof(field))]
[assembly: GoFieldAccess(typeof(lexer))]
[assembly: GoFieldAccess(typeof(parser))]
[assembly: GoFieldAccess(typeof(strconv_package.NumError))]

// Go source positions are recorded here, one `GoPositionMap` attribute per converted
// source file in this compilation, so that `runtime.Caller` and the tracebacks built on it
// can name the GO file and line a frame was converted from rather than the emitted C# one.
// Each record carries the Go file's identity and an encoded C#-line to Go-line table
// TOGETHER: a frame either has a record and reports a position that exists in the Go tree,
// or has none - golib, the BCL and hand-written conversions - and reports its own C# position.

// <GoSourcePositionMaps>
[assembly: GoPositionMap("github.com/BurntSushi/toml@v1.6.0/decode.go", "decode.cs", "ABg2goKsgqiCgoKUkqqCgoKUggAOiAGCqIKCmIKCgoKCppSCqoKChqqCgqaCgqYABxAAAxqigoCSqoKCooKCgpSCgoKCAAUWpoaCgrimgoCCgoKYgIKkgoKmpICCAAMWlIKUlKSkpKSkpIKUpKSmooKCgpSmgoKCgoKCgpSCpoKCgqaCopSCgpSCgrimooKCuIKCgpSUgpSCopSUgoKUlJSUtLaUpqKCgoKUlIKUpqKCgoKUlIKClIKmgoKCgoKmpoKCgoKCgpSUpoKClKaClICClIKUpKSktoCChJSCtqaCgoaCgoKUgriCgqaClIaUtIKGlLS0poKCgpSmgoKmgoKUgoKUtIKClLS0tLS0xJSAgqSmgqaCgoIACRSigoKCkoKmqIIAAhSCgoKCgoKUgqaUgpSmgoKUgoKUgpSogg==", "195-195:1", "", "89=Kind/3/3/1,NumMethod/1/1/1,Implements/1/2/2,Implements/2/2/2;275=Type/1/1/1;535=Error/1/1/1,withCol/1/1/4", "40:17", "119:63,120:9")]
[assembly: GoPositionMap("github.com/BurntSushi/toml@v1.6.0/deprecated.go", "deprecated.cs", "AAsqmoKC")]
[assembly: GoPositionMap("github.com/BurntSushi/toml@v1.6.0/encode.go", "encode.cs", "ABowgoKCpgAlTpKSAAUYgoKClAAIYIKuooKCgpSmgoKCkoKUpoKmiJSCpIKmgpy0kpTGgpS0gpS0gpS0tNqilIKUtLS0lLS0pIKClIKUgqSCgpSClIKkgqSUgoKCgoKCgoKUtpSCpLS0tLSCgoKUgoKClJTGgoKClIKCgpSUxrS0tLTcgoKClIKmpoKmooKCgoKCgqamooKUgoKClIKCgriihpSCgpSmgpS0ttiigoKqgoKClLiikoKCgqaCgoKmyoKUgoKCuIKClKYAAhC6goKCgoKUgoKmnoKCnIKCgriClLiUsoKClIKClIKmlIKmgoKmgqaCgoKmyoKmgoKCggADFoKCpoKClIKUpoKmlKqkpIKUpKSkpILYgqiCgqaCgoSCpoKmAAkUgoKClIKCgoKUtMamgpSkpKSmgpSkggABEIKCpqSkpKaCggADHqaCgpSCgoK4goKClKaigoKUpoKmgqiCgoKUgoKmpoKmpoKUpA==", "154-162:1;419-436:1;420-420:1.1;468-508:1;511-548:2", "", "", "", "111:57,112:9")]
[assembly: GoPositionMap("github.com/BurntSushi/toml@v1.6.0/error.go", "error.cs", "ABmWAYKYgoKCgoKUlJSmgoKUvoKCrJiCpqaClIIAAhCClIKC7oKCgoKCgqaUpoKogoKUloKClIKCtILGACYqgpSUgoKCgoKCgoKCgoKCgpSCgg==", "166-172:1")]
[assembly: GoPositionMap("github.com/BurntSushi/toml@v1.6.0/lex.go", "lex.cs", "ACtYggAXRKKCpKTcgu6mgqaCgpSCgqaCpqLKgpSmpIKClKKmorKmsoKUgoKmgpSCgoKCpoKCgqiCgqaCgqiCqIKCgpSClIKCgoKUgoK6ooKUgqiigoKoooKCgpSCggADEKKClJKuooKCgoKCqKKCgoKCqLKCgoKUgoKSlKKmoqiigoKUlIKkpIaUgqqCgqyigpaCpKSCpIKkAAIQooKCgpSClKaCgqaCgpSCpqKCpKSkgoKkgsyigqSCpKQABBSigoKUgoKuooKUgqSCqKSkyqKCpKSkgqSC2KKCpIKkgoKopMyigqSkpIKkgqSClM6mgpSkgqSUgoKkgoKkgoKClJSCpIKCgpSUgqSkgoLGpIqClIKUgpSqooKUpIKkpKaCgqyipKSCpIKkpMyigoKqooKUpKSCpKSkgoKsoqSkpIKkgoKClKSkyIKClKqigoKqooKUpKSCpIKCgpSUgoKkqqKClKSkpoKIAAAagpSCgqaCgoKCgoKCgoKUlMyigpSkpKSCgoKCzqKClKSmgoiGgpSCgqaCgoKCgoKCgpSUzKKClIKCpqKCgpSkpKSkpKSopKSkpKSmooKCgoKmpqKCgoKCpqaigoKCgqaugoKUqKKCgpSUpKSmgoKqooKClJSmgoKoooKClJSmgoKoooKClJSmgoKoooKClJSmgoKoooKClJSkpoKCAAIQopaUgpSCpIKUgqSClNamgqasooaClJqkpIKClKSCgpSkgoKUpoKCrKKCgpSUpoKCqLKCgoKCgpSUgpSCpKqigoKsoqSCgqTKooKmgoKUgoKUpoKUpKSkpKSkpKSkpKSkpKSkpKSkpKaCpoKCgpSktoKCgoKC")]
[assembly: GoPositionMap("github.com/BurntSushi/toml@v1.6.0/meta.go", "meta.cs", "ABA4ooKmqoKClIKmrqKSlAACFIIAAhyCgoKSps6EgoKCgoKUgpSEgoKCgqbGpoKClIKClJSogoKCgqaC")]
[assembly: GoPositionMap("github.com/BurntSushi/toml@v1.6.0/parse.go", "parse.cs", "AB9AgoKCkoKClL6CgoKsgoKUggAHEO6CgoKUpqaCAAgSogAHEKIAChCChIKCAAgSlKaCgoKmoqaCgoKmgoK4opS0lIKClJSCgrSUgoKUlIKCtISCgoKUlpiCgpSmgoKCloK02oKUpoKktLbOgpSkpKSkpKSkpKSk5qSkpLSmgoKUgqaCjIKUpqaCgpSklIKCpoKUipSCgoKClIKCgpSmgpQACAYACRqCgqqCgoKClIKmgpQAAhCCgoKUgqamgpSMgoKCpoKelKaivIKClIKWgoKCqIKCgpSWmIKClKaCgpSCgoKCgpSCgqaWlIKCqoKClIKUqoKUpIKCgoK8lKiCgoKClJQAAhCEgpaCgpaCggACEJS0xMiChoKCqoKUppS8gryCgoKUmLTEtpQAABSCgoKmgoKUgoKYpgACEKKCgoKagpS6gLKAsoCQooCygICmgoKUgpSmgoKUgpQAAhKCmIKCgoKClJSEgpaCgoLG5oSClIaClIKCuIKYgoKCgpSCgqaCgpSUtLSCtIK0grSCtIK0grSCtIK4goK0goK0goLGpoKCgpSClA==", "33-42:1;303-309:1", "", "64=lex/1/1/3;83=Error/1/1/1,withCol/1/1/3,current/1/1/5;95=Sprintf/1/1/1,withCol/1/1/2,current/1/1/4;106=Sprintf/1/1/1,withCol/1/1/2,current/1/1/4;121=Error/1/1/1,withCol/1/1/3,current/1/1/5", "", "33:41,34:9")]
[assembly: GoPositionMap("github.com/BurntSushi/toml@v1.6.0/type_fields.go", "type_fields.cs", "ABE4goKCgpSClIKUzIKCgoKClIKmrISCloKWlpSCgpSCgpSWgoKClIKClIKClIKEqIKCgoKUgoqUqIKCgtwAARCChoKCgoKCpoKClIKCuIKUAAISiIKCgoKClIKGlKaCmoKUAAoSgoKCgoKqgoKmgoKUgoI=")]
[assembly: GoPositionMap("github.com/BurntSushi/toml@v1.6.0/type_toml.go", "type_toml.cs", "AAgYgoKUpoLKggAKJIKUpKSkpKSkpKSC")]
// </GoSourcePositionMaps>

namespace go.github.com.BurntSushi;

using static go.github.com.BurntSushi.toml_package;
using encoding = go.encoding_package;
using reflect = go.reflect_package;
using ꓸꓸꓸany = variadic<any>;
using ꓸꓸꓸstring = variadic<@string>;

[GoPackage("toml", ImportPath = "github.com/BurntSushi/toml")]
public static partial class toml_package
{
    // C# nested types declared with no access modifier are always private, and the
    // Go type declarations in this package's converted sources are deliberately
    // bare so they read more like the original Go code. The real accessibility for
    // the types - public for a Go-exported name, internal otherwise - are defined
    // via declarations below.

    // <TypeAccessibility>
    internal partial interface ErrorWithUsage_type {}
    internal partial interface tomlType {}
    internal partial struct byIndex {}
    internal partial struct byName {}
    internal partial struct dtTypesᴛ1 {}
    internal partial struct errLexControl {}
    internal partial struct errLexEscape {}
    internal partial struct errLexInlineTableNL {}
    internal partial struct errLexStringNL {}
    internal partial struct errLexUTF8 {}
    internal partial struct errParseDate {}
    internal partial struct errParseDuration {}
    internal partial struct errParseRange {}
    internal partial struct errUnsafeFloat {}
    internal partial struct field {}
    [GoBoxViews] internal partial struct fieldCacheᴛ1 {}
    internal partial struct item {}
    internal partial struct itemType {}
    internal partial struct keyInfo {}
    [GoValueClone("prevWidths")] internal partial struct lexer {}
    internal partial struct parser {}
    internal partial struct tagOptions {}
    internal partial struct tomlBaseType {}
    internal partial struct tomlEncodeError {}
    public partial interface Marshaler {}
    [GoLocalName("TextMarshaler", Stored = typeof(go.encoding_package.TextMarshaler))] public partial interface TextMarshalerᴅ {}
    [GoLocalName("TextUnmarshaler", Stored = typeof(go.encoding_package.TextUnmarshaler))] public partial interface TextUnmarshalerᴅ {}
    public partial interface Unmarshaler {}
    public partial struct Decoder {}
    public partial struct Encoder {}
    public partial struct Key {}
    public partial struct MetaData {}
    public partial struct ParseError {}
    public partial struct Position {}
    public partial struct Primitive {}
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
    [GoInit] internal static void initᴛᴛimportꓸbufio() => builtin.initPackage(typeof(bufio_package));
    [GoInit] internal static void initᴛᴛimportꓸbytes() => builtin.initPackage(typeof(bytes_package));
    [GoInit] internal static void initᴛᴛimportꓸencodingꓸjson() => builtin.initPackage(typeof(go.encoding.json_package));
    [GoInit] internal static void initᴛᴛimportꓸerrors() => builtin.initPackage(typeof(errors_package));
    [GoInit] internal static void initᴛᴛimportꓸfmt() => builtin.initPackage(typeof(fmt_package));
    [GoInit] internal static void initᴛᴛimportꓸgithub_comꓸBurntSushiꓸtomlꓸinternal() => builtin.initPackage(typeof(go.github.com.BurntSushi.toml.internal_package));
    [GoInit] internal static void initᴛᴛimportꓸio() => builtin.initPackage(typeof(io_package));
    [GoInit] internal static void initᴛᴛimportꓸioꓸfs() => builtin.initPackage(typeof(go.io.fs_package));
    [GoInit] internal static void initᴛᴛimportꓸmath() => builtin.initPackage(typeof(math_package));
    [GoInit] internal static void initᴛᴛimportꓸos() => builtin.initPackage(typeof(os_package));
    [GoInit] internal static void initᴛᴛimportꓸreflect() => builtin.initPackage(typeof(reflect_package));
    [GoInit] internal static void initᴛᴛimportꓸruntime() => builtin.initPackage(typeof(runtime_package));
    [GoInit] internal static void initᴛᴛimportꓸsort() => builtin.initPackage(typeof(sort_package));
    [GoInit] internal static void initᴛᴛimportꓸstrconv() => builtin.initPackage(typeof(strconv_package));
    [GoInit] internal static void initᴛᴛimportꓸstrings() => builtin.initPackage(typeof(strings_package));
    [GoInit] internal static void initᴛᴛimportꓸsync() => builtin.initPackage(typeof(sync_package));
    [GoInit] internal static void initᴛᴛimportꓸtime() => builtin.initPackage(typeof(time_package));
    [GoInit] internal static void initᴛᴛimportꓸunicode() => builtin.initPackage(typeof(unicode_package));
    [GoInit] internal static void initᴛᴛimportꓸunicodeꓸutf8() => builtin.initPackage(typeof(go.unicode.utf8_package));
    // </ImportInitializers>
}

// A Go method is an extension method on its receiver type. The methods of one type are
// in a class of their own beside the package class, so that a method and a package-level
// type, constant or variable can share a name as they do in Go. Each class is declared
// below with the type it holds the methods of; its blocks are in the converted sources,
// in Go's declaration order.

// <MethodHolders>
[GoMethodHost(typeof(toml_package.Decoder)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class tomlᴛDecoder;
[GoMethodHost(typeof(toml_package.Encoder)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class tomlᴛEncoder;
[GoMethodHost(typeof(toml_package.Key)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class tomlᴛKey;
[GoMethodHost(typeof(toml_package.MetaData)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class tomlᴛMetaData;
[GoMethodHost(typeof(toml_package.ParseError)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class tomlᴛParseError;
[GoMethodHost(typeof(toml_package.Position)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class tomlᴛPosition;
[GoMethodHost(typeof(toml_package.byIndex)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class tomlᴛbyIndex;
[GoMethodHost(typeof(toml_package.byName)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class tomlᴛbyName;
[GoMethodHost(typeof(toml_package.errLexControl)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class tomlᴛerrLexControl;
[GoMethodHost(typeof(toml_package.errLexEscape)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class tomlᴛerrLexEscape;
[GoMethodHost(typeof(toml_package.errLexInlineTableNL)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class tomlᴛerrLexInlineTableNL;
[GoMethodHost(typeof(toml_package.errLexStringNL)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class tomlᴛerrLexStringNL;
[GoMethodHost(typeof(toml_package.errLexUTF8)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class tomlᴛerrLexUTF8;
[GoMethodHost(typeof(toml_package.errParseDate)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class tomlᴛerrParseDate;
[GoMethodHost(typeof(toml_package.errParseDuration)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class tomlᴛerrParseDuration;
[GoMethodHost(typeof(toml_package.errParseRange)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class tomlᴛerrParseRange;
[GoMethodHost(typeof(toml_package.errUnsafeFloat)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class tomlᴛerrUnsafeFloat;
[GoMethodHost(typeof(toml_package.item)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class tomlᴛitem;
[GoMethodHost(typeof(toml_package.itemType)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class tomlᴛitemType;
[GoMethodHost(typeof(toml_package.lexer)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class tomlᴛlexer;
[GoMethodHost(typeof(toml_package.parser)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class tomlᴛparser;
[GoMethodHost(typeof(toml_package.stateFn)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class tomlᴛstateFn;
[GoMethodHost(typeof(toml_package.tomlBaseType)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class tomlᴛtomlBaseType;
// </MethodHolders>

// A Go method's body sits in its package class beside its type, named with a trailing U+2054 (`String⁔`),
// which no Go identifier can spell. The Go-named extension method its holder declares is a one-line
// forwarder to that body: every call, interface and method set reads the forwarder, and the runtime names
// the body's frame as the Go method.
// <MethodForwarders>
partial class tomlᴛDecoder {
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static (MetaData, error) Decode(this ref Decoder dec, any v) => toml_package.Decode⁔(ref dec, v);
}
partial class tomlᴛEncoder {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static error Encode(this ж<Encoder> Ꮡenc, any v) => toml_package.Encode⁔(Ꮡenc, v);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error /*err*/ safeEncode(this ж<Encoder> Ꮡenc, Key key, reflect.Value rv) => toml_package.safeEncode⁔(Ꮡenc, key, rv);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void encode(this ж<Encoder> Ꮡenc, Key key, reflect.Value rv) => toml_package.encode⁔(Ꮡenc, key, rv);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void eElement(this ж<Encoder> Ꮡenc, reflect.Value rv) => toml_package.eElement⁔(Ꮡenc, rv);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void writeQuoted(this ref Encoder enc, @string s) => toml_package.writeQuoted⁔(ref enc, s);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void eArrayOrSliceElement(this ж<Encoder> Ꮡenc, reflect.Value rv) => toml_package.eArrayOrSliceElement⁔(Ꮡenc, rv);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void eArrayOfTables(this ж<Encoder> Ꮡenc, Key key, reflect.Value rv) => toml_package.eArrayOfTables⁔(Ꮡenc, key, rv);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void eTable(this ж<Encoder> Ꮡenc, Key key, reflect.Value rv) => toml_package.eTable⁔(Ꮡenc, key, rv);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void eMapOrStruct(this ж<Encoder> Ꮡenc, Key key, reflect.Value rv, bool inline) => toml_package.eMapOrStruct⁔(Ꮡenc, key, rv, inline);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void eMap(this ж<Encoder> Ꮡenc, Key key, reflect.Value rv, bool inline) => toml_package.eMap⁔(Ꮡenc, key, rv, inline);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void eStruct(this ж<Encoder> Ꮡenc, Key key, reflect.Value rv, bool inline) => toml_package.eStruct⁔(Ꮡenc, key, rv, inline);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void newline(this ref Encoder enc) => toml_package.newline⁔(ref enc);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void writeKeyValue(this ж<Encoder> Ꮡenc, Key key, reflect.Value val, bool inline) => toml_package.writeKeyValue⁔(Ꮡenc, key, val, inline);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void write(this ref Encoder enc, @string s) => toml_package.write⁔(ref enc, s);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void writef(this ref Encoder enc, @string format, params ꓸꓸꓸany vʗp) => toml_package.writef⁔(ref enc, format, vʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string indentStr(this ref Encoder enc, Key key) => toml_package.indentStr⁔(ref enc, key);
}
partial class tomlᴛKey {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string String(this Key k) => toml_package.String⁔(k);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string maybeQuoted(this Key k, nint i) => toml_package.maybeQuoted⁔(k, i);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static Key add(this Key k, @string piece) => toml_package.add⁔(k, piece);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static Key parent(this Key k) => toml_package.parent⁔(k);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string last(this Key k) => toml_package.last⁔(k);
}
partial class tomlᴛMetaData {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static error PrimitiveDecode(this ж<MetaData> Ꮡmd, Primitive primValue, any v) => toml_package.PrimitiveDecode⁔(Ꮡmd, primValue, v);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error unify(this ж<MetaData> Ꮡmd, any data, reflect.Value rv) => toml_package.unify⁔(Ꮡmd, data, rv);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error unifyStruct(this ж<MetaData> Ꮡmd, any mapping, reflect.Value rv) => toml_package.unifyStruct⁔(Ꮡmd, mapping, rv);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error unifyMap(this ж<MetaData> Ꮡmd, any mapping, reflect.Value rv) => toml_package.unifyMap⁔(Ꮡmd, mapping, rv);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error unifyArray(this ж<MetaData> Ꮡmd, any data, reflect.Value rv) => toml_package.unifyArray⁔(Ꮡmd, data, rv);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error unifySlice(this ж<MetaData> Ꮡmd, any data, reflect.Value rv) => toml_package.unifySlice⁔(Ꮡmd, data, rv);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error unifySliceArray(this ж<MetaData> Ꮡmd, reflect.Value data, reflect.Value rv) => toml_package.unifySliceArray⁔(Ꮡmd, data, rv);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error unifyString(this ref MetaData md, any data, reflect.Value rv) => toml_package.unifyString⁔(ref md, data, rv);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error unifyFloat64(this ref MetaData md, any data, reflect.Value rv) => toml_package.unifyFloat64⁔(ref md, data, rv);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error unifyInt(this ref MetaData md, any data, reflect.Value rv) => toml_package.unifyInt⁔(ref md, data, rv);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error unifyBool(this ref MetaData md, any data, reflect.Value rv) => toml_package.unifyBool⁔(ref md, data, rv);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error unifyAnything(this ref MetaData md, any data, reflect.Value rv) => toml_package.unifyAnything⁔(ref md, data, rv);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error unifyText(this ref MetaData md, any data, encoding.TextUnmarshaler v) => toml_package.unifyText⁔(ref md, data, v);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error badtype(this ref MetaData md, @string dst, any data) => toml_package.badtype⁔(ref md, dst, data);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] internal static error parseErr(this ref MetaData md, error err) => toml_package.parseErr⁔(ref md, err);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error e(this ref MetaData md, @string format, params ꓸꓸꓸany argsʗp) => toml_package.e⁔(ref md, format, argsʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static bool IsDefined(this ref MetaData md, params ꓸꓸꓸstring keyʗp) => toml_package.IsDefined⁔(ref md, keyʗp);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static @string Type(this ref MetaData md, params ꓸꓸꓸstring keyʗp) => toml_package.Type⁔(ref md, keyʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static slice<Key> Keys(this ref MetaData md) => toml_package.Keys⁔(ref md);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static slice<Key> Undecoded(this ref MetaData md) => toml_package.Undecoded⁔(ref md);
}
partial class tomlᴛParseError {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string Error(this ParseError pe) => toml_package.Error⁔(pe);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string ErrorWithPosition(this ParseError pe) => toml_package.ErrorWithPosition⁔(pe);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string ErrorWithUsage(this ParseError pe) => toml_package.ErrorWithUsage⁔(pe);
}
partial class tomlᴛPosition {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static Position withCol(this Position p, @string tomlFile) => toml_package.withCol⁔(p, tomlFile);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string String(this Position p) => toml_package.String⁔(p);
}
partial class tomlᴛbyIndex {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static nint Len(this byIndex x) => toml_package.Len⁔(x);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void Swap(this byIndex x, nint i, nint j) => toml_package.Swap⁔(x, i, j);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static bool Less(this byIndex x, nint i, nint j) => toml_package.Less⁔(x, i, j);
}
partial class tomlᴛbyName {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static nint Len(this byName x) => toml_package.Len⁔(x);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void Swap(this byName x, nint i, nint j) => toml_package.Swap⁔(x, i, j);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static bool Less(this byName x, nint i, nint j) => toml_package.Less⁔(x, i, j);
}
partial class tomlᴛerrLexControl {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string Error(this errLexControl e) => toml_package.Error⁔(e);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string Usage(this errLexControl e) => toml_package.Usage⁔(e);
}
partial class tomlᴛerrLexEscape {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string Error(this errLexEscape e) => toml_package.Error⁔(e);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string Usage(this errLexEscape e) => toml_package.Usage⁔(e);
}
partial class tomlᴛerrLexInlineTableNL {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string Error(this errLexInlineTableNL e) => toml_package.Error⁔(e);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string Usage(this errLexInlineTableNL e) => toml_package.Usage⁔(e);
}
partial class tomlᴛerrLexStringNL {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string Error(this errLexStringNL e) => toml_package.Error⁔(e);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string Usage(this errLexStringNL e) => toml_package.Usage⁔(e);
}
partial class tomlᴛerrLexUTF8 {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string Error(this errLexUTF8 e) => toml_package.Error⁔(e);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string Usage(this errLexUTF8 e) => toml_package.Usage⁔(e);
}
partial class tomlᴛerrParseDate {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string Error(this errParseDate e) => toml_package.Error⁔(e);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string Usage(this errParseDate e) => toml_package.Usage⁔(e);
}
partial class tomlᴛerrParseDuration {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string Error(this errParseDuration e) => toml_package.Error⁔(e);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string Usage(this errParseDuration e) => toml_package.Usage⁔(e);
}
partial class tomlᴛerrParseRange {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string Error(this errParseRange e) => toml_package.Error⁔(e);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string Usage(this errParseRange e) => toml_package.Usage⁔(e);
}
partial class tomlᴛerrUnsafeFloat {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string Error(this errUnsafeFloat e) => toml_package.Error⁔(e);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string Usage(this errUnsafeFloat e) => toml_package.Usage⁔(e);
}
partial class tomlᴛitem {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string String(this item item) => toml_package.String⁔(item);
}
partial class tomlᴛitemType {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string String(this itemType itype) => toml_package.String⁔(itype);
}
partial class tomlᴛlexer {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static item nextItem(this ж<lexer> Ꮡlx) => toml_package.nextItem⁔(Ꮡlx);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void push(this ref lexer lx, stateFn state) => toml_package.push⁔(ref lx, state);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static stateFn pop(this ref lexer lx) => toml_package.pop⁔(ref lx);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string current(this ref lexer lx) => toml_package.current⁔(ref lx);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static Position getPos(this lexer lx) => toml_package.getPos⁔(lx);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void emit(this ж<lexer> Ꮡlx, itemType typ) => toml_package.emit⁔(Ꮡlx, typ);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void emitTrim(this ж<lexer> Ꮡlx, itemType typ) => toml_package.emitTrim⁔(Ꮡlx, typ);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static rune /*r*/ next(this ж<lexer> Ꮡlx) => toml_package.next⁔(Ꮡlx);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void ignore(this ref lexer lx) => toml_package.ignore⁔(ref lx);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void backup(this ref lexer lx) => toml_package.backup⁔(ref lx);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static bool accept(this ж<lexer> Ꮡlx, rune valid) => toml_package.accept⁔(Ꮡlx, valid);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static rune peek(this ж<lexer> Ꮡlx) => toml_package.peek⁔(Ꮡlx);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void skip(this ж<lexer> Ꮡlx, Func<rune, bool> pred) => toml_package.skip⁔(Ꮡlx, pred);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static stateFn error(this ж<lexer> Ꮡlx, error err) => toml_package.error⁔(Ꮡlx, err);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static stateFn errorPrevLine(this ж<lexer> Ꮡlx, error err) => toml_package.errorPrevLine⁔(Ꮡlx, err);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static stateFn errorPos(this ж<lexer> Ꮡlx, nint start, nint length, error err) => toml_package.errorPos⁔(Ꮡlx, start, length, err);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static stateFn errorf(this ж<lexer> Ꮡlx, @string format, params ꓸꓸꓸany valuesʗp) => toml_package.errorf⁔(Ꮡlx, format, valuesʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static stateFn errorControlChar(this ж<lexer> Ꮡlx, rune cc) => toml_package.errorControlChar⁔(Ꮡlx, cc);
}
partial class tomlᴛparser {
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] internal static void panicErr(this ref parser p, item it, error err) => toml_package.panicErr⁔(ref p, it, err);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void panicItemf(this ref parser p, item it, @string format, params ꓸꓸꓸany vʗp) => toml_package.panicItemf⁔(ref p, it, format, vʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void panicf(this ref parser p, @string format, params ꓸꓸꓸany vʗp) => toml_package.panicf⁔(ref p, format, vʗp);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] internal static item next(this ref parser p) => toml_package.next⁔(ref p);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static item nextPos(this ref parser p) => toml_package.nextPos⁔(ref p);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void bug(this ref parser p, @string format, params ꓸꓸꓸany vʗp) => toml_package.bug⁔(ref p, format, vʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static item expect(this ref parser p, itemType typ) => toml_package.expect⁔(ref p, typ);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void assertEqual(this ref parser p, itemType expected, itemType got) => toml_package.assertEqual⁔(ref p, expected, got);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void topLevel(this ref parser p, item item) => toml_package.topLevel⁔(ref p, item);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string keyString(this ref parser p, item it) => toml_package.keyString⁔(ref p, it);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (any, tomlType) value(this ref parser p, item it, bool parentIsArray) => toml_package.value⁔(ref p, it, parentIsArray);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (any, tomlType) valueInteger(this ref parser p, item it) => toml_package.valueInteger⁔(ref p, it);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (any, tomlType) valueFloat(this ref parser p, item it) => toml_package.valueFloat⁔(ref p, it);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (any, tomlType) valueDatetime(this ref parser p, item it) => toml_package.valueDatetime⁔(ref p, it);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (any, tomlType) valueArray(this ref parser p, item it) => toml_package.valueArray⁔(ref p, it);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (any, tomlType) valueInlineTable(this ref parser p, item it, bool parentIsArray) => toml_package.valueInlineTable⁔(ref p, it, parentIsArray);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void addContext(this ref parser p, Key key, bool Δarray) => toml_package.addContext⁔(ref p, key, Δarray);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void setValue(this ref parser p, @string key, any value) => toml_package.setValue⁔(ref p, key, value);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void setType(this ref parser p, @string key, tomlType typ, Position pos) => toml_package.setType⁔(ref p, key, typ, pos);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void addImplicit(this ref parser p, Key key) => toml_package.addImplicit⁔(ref p, key);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void removeImplicit(this ref parser p, Key key) => toml_package.removeImplicit⁔(ref p, key);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static bool isImplicit(this ref parser p, Key key) => toml_package.isImplicit⁔(ref p, key);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static bool isArray(this ref parser p, Key key) => toml_package.isArray⁔(ref p, key);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void addImplicitContext(this ref parser p, Key key) => toml_package.addImplicitContext⁔(ref p, key);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string current(this ref parser p) => toml_package.current⁔(ref p);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string stripEscapedNewlines(this ref parser p, @string s) => toml_package.stripEscapedNewlines⁔(ref p, s);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string replaceEscapes(this ref parser p, item it, @string str) => toml_package.replaceEscapes⁔(ref p, it, str);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static rune asciiEscapeToUnicode(this ref parser p, item it, @string s) => toml_package.asciiEscapeToUnicode⁔(ref p, it, s);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static tomlType typeOfPrimitive(this ref parser p, item lexItem) => toml_package.typeOfPrimitive⁔(ref p, lexItem);
}
partial class tomlᴛstateFn {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string String(this stateFn s) => toml_package.String⁔(s);
}
partial class tomlᴛtomlBaseType {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string typeString(this tomlBaseType btype) => toml_package.typeString⁔(btype);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string String(this tomlBaseType btype) => toml_package.String⁔(btype);
}
// </MethodForwarders>
