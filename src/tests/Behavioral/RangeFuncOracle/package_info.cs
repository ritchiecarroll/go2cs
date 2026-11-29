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
[assembly: GoImplement<errorString, error>]
// </InterfaceImplementations>

// <ImplicitConversions>
// </ImplicitConversions>

// The struct types whose fields this package reaches through a pointer, as Go spells it, `p.f`:
// go2cs-gen emits a field property on the pointer for each of their fields.
[assembly: GoFieldAccess(typeof(T))]

// Go source positions are recorded here, one `GoPositionMap` attribute per converted
// source file in this compilation, so that `runtime.Caller` and the tracebacks built on it
// can name the GO file and line a frame was converted from rather than the emitted C# one.
// Each record carries the Go file's identity and an encoded C#-line to Go-line table
// TOGETHER: a frame either has a record and reports a position that exists in the Go tree,
// or has none - golib, the BCL and hand-written conversions - and reports its own C# position.

// <GoSourcePositionMaps>
[assembly: GoPositionMap("main.go", "main.cs", "AAsgoqaigqaigqaCgpSykoKCuKKkgpQAAxSCgoKCgoKCgoKCgoKCgoKCgoKCgoKCgoKCgoKCgoKCgoKCgoKCgoKCgoI=", "34-43:1;35-40:1.1", "", "36=Invoke/1/1/9", "", "41:49,42:17")]
[assembly: GoPositionMap("rangefunc.go", "rangefunc.cs", "ABEuooKCgqa8ooKClL6igoKygpSipLqigoKCsoKCpqKSgqa6ooKCgqa8opKChLKCkpSikqYABxaCkoKCgpSCpoK4gpKCgoKmuIKSgoKUuIKChLiCggAKIoKCgoKCgoKUgoKUlJSClLiCgoKCgoKClIKClJSUgpS4goKUgpSAgqSAgoKClKSmooKU3oIADCQAAhiikoKUgpSClILoooKCgoKUpqaCgoLGpKKCgoKCgqaCgoKUppSClLiigoKCgoKmgoKClKiUgpS4woKCgoKCuIKUpoKCgpSmuKKkwoKCgoKCupSCgoKUpriipMKCgoKCgrqUgoKClKa4oqTCgoKCgoK6lIKCgpSmuKKkwoKCgoKCgriClKaCgoKUpriCgoKCyKTCgpSCgoKUpriCgoKCgoKmlILGqKKCgoKClIKClJSUgryigoKCgoKClIKmlLSCvKKCgoKCgoKClIKmlLSCvKKCgoKCgoKClIKClIKCgpSCgsa0tIK8ooKUkoKClJSCpriCgpSCgpSUtKiigpSSgoKUlIKmuIKClIKClJS0qKKClIKCgoKUgoKCgoKUgoKmlMaCvMKCgpKCgpSUgqa4goKCgpSCgoKCgpSCgqaUxoK0qMKCgpKCgpSUgqa4goKCgpSCgoKCgpSCgqaUxoK0qMKCgpKCgpSUgqa4goKCgpSCgoKCgpSCgqaUxoK0qMKCgpKCgpSUgqa4goKCgpSCgoKCgpSCgqaUxoK0qMKCgpKCgpSUgqa4goKCgpSCgoKCgpSCgqaUxoK0qMKCgpKCgpSUgqa4goKCgpSCgoKCgpSCgqaUxoK0qMKCgpKCgpSUgqa4goKCgpSCgoKCgpSCgqaUxoK0pKKCgpKCgpSUgqamgoKCxqSigoKSgoKUlIKmpoKCgsakooKCkoKClJSCpqaCgoSCloKCggAICqSigoKSgoKUlIKmpoKChIKWgoKCAAgKpKKCgpKCgpSUgqamgoKGgpSCgoIACAqSooKCkoKClJSCpqaCgoSClIKCggAICqSigoKSgoKUlIKmpoKCgsiSooKCkoKClJSCpqaCgoLIrIKCgoSUgoKUgoKC2KyCgoKElIKClIKCgtiqgoKChJSCgpSCgoLYqKKClJKCgoKmuKSkooKUuKKClLqigpSSgoKCprikqKKCgpKClIK4pKaigpSCvrKUkoKClJSCpriCgpSClIKClJSU1qKCgoKCusKClIKCgpSClIKClJSU2MKClIKCgpSClIKClJSU2MKClIKCgpSClIKClKbc0oKClIKCgpSClIKClJSU2qKCgoKClIKClIKmgoKUgpSClLiCgpSClIKUuIKClIKUgrrCgpSCgoKUgpSCgpSUgpTYwoKUgoKClIKUgoKUlIKU2MKClIKCgpSClIKClJSClNaigoKClIKClIKmgoKUgpSClLiCgpSClIKUzMKClIKCgpSClIKClJSUgoLYwoKUgoKClIKUgoKUlJSCgtjCgpSCgoKUgpSCgpSUlIKC1qKCgoKUgoKUgqaCgpSClIKUuIKClIKUuoKCvoKCgoKUyqqigJKCgpQACAqigJKClAAIDLKAkoKCgpQACQaygJKCgpQACQ6ygKSAkoKClAAJBrKApICSgpKUAAkGooCSgqKAkoKU1gAKEKIACRSCgoKUAAQSgoKCgqKClKKSgpSChMqigoKClKamgoLGpKKCgoKUpqaCgsakooKCgoKCgriUgoK4ooKCgoKCgriUgoK4goKCgoKCgpSUlKaigoKC", "24-31:1;37-42:1;49-59:1;51-56:1.1;52-54:1.1.1;64-80:1;67-74:1.1;68-72:1.1.1;85-92:1;98-113:1;102-108:1.1;104-106:1.1.1;124-136:1;140-148:1;152-158:1;162-166:1;189-209:1;191-204:1.1;213-233:1;215-228:1.1;316-326:1;404-414:1;432-442:1;460-470:1;488-498:1;520-530:1;546-556:1;687-700:1;722-735:1;790-803:1;838-851:1;886-899:1;934-947:1;982-995:1;1030-1043:1;1078-1091:1;1124-1137:1;1149-1162:1;1174-1187:1;1209-1222:1;1244-1257:1;1278-1291:1;1312-1325:1;1337-1350:1;1437-1446:1;1473-1482:1;1493-1500:1;1522-1535:1;1541-1543:2;1566-1568:1;1574-1576:2;1590-1592:1;1598-1600:2;1614-1616:1;1622-1624:2;1640-1642:1;1648-1650:2;1721-1723:1;1729-1731:2;1746-1748:1;1754-1756:2;1771-1773:1;1779-1781:2;1839-1841:1;1847-1849:2;1865-1867:1;1873-1875:2;1891-1893:1;1899-1901:2;1956-1958:1;1965-1972:1;1966-1971:1.1;1981-1981:1;1992-1992:1;2003-2003:1;2013-2013:1;2026-2026:1;2028-2028:2;2037-2037:1;2039-2039:2;2048-2048:1;2050-2056:2;2051-2051:2.1;2092-2109:1;2095-2100:1.1;2096-2098:1.1.1;2113-2123:1;2132-2142:1;2151-2162:1;2170-2181:1", "", "47=Invoke/1/1/5;70=Invoke/1/1/7;2367=Invoke/1/1/6;2420=Invoke/1/1/5", "2235:21", "51:80,52:25,74:85,75:25,118:91,119:29,325:49,326:13,423:57,424:13,457:57,458:13,491:58,492:13,525:63,526:13,564:58,565:13,596:59,597:13,751:54,752:13,790:54,791:13,866:54,867:13,922:54,923:13,978:54,979:13,1034:55,1035:13,1090:55,1091:13,1146:55,1147:13,1202:55,1203:13,1256:60,1257:13,1287:65,1288:13,1318:60,1319:13,1359:65,1360:13,1400:60,1401:13,1440:65,1441:13,1481:60,1482:13,1511:65,1512:13,1609:52,1610:13,1653:52,1654:13,1676:56,1677:13,1709:58,1710:13,1728:62,1729:17,1761:51,1762:13,1769:55,1770:17,1791:51,1792:13,1799:55,1800:17,1821:51,1822:13,1829:55,1830:17,1852:51,1853:13,1860:55,1861:17,1939:50,1940:13,1947:54,1948:17,1970:50,1971:13,1978:54,1979:17,2001:50,2002:13,2009:54,2010:17,2077:50,2078:13,2085:54,2086:17,2109:50,2110:13,2117:54,2118:17,2141:50,2142:13,2149:54,2150:17,2232:41,2233:13,2251:41,2252:13,2270:41,2271:13,2292:41,2293:13,2317:41,2318:13,2342:41,2343:13,2363:41,2364:13,2370:55,2371:25,2423:62,2424:21,2444:61,2445:13,2468:66,2469:13")]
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
    internal partial struct errorString {}
    internal partial struct terrifyTestCase {}
    public partial struct T {}
    public partial struct TrickyIterator {}
    // </TypeAccessibility>

    // Go initializes an imported package before the importing package, for every import
    // form - not only the blank one. .NET would never load an assembly nothing has touched
    // yet, so each import that initializes anything is forced below: once per assembly, and
    // ahead of this package's own `init` functions, which this file being the first compile
    // item of the project guarantees.

    // <ImportInitializers>
    [GoInit] internal static void initᴛᴛimportꓸfmt() => builtin.initPackage(typeof(fmt_package));
    [GoInit] internal static void initᴛᴛimportꓸregexp() => builtin.initPackage(typeof(regexp_package));
    [GoInit] internal static void initᴛᴛimportꓸslices() => builtin.initPackage(typeof(slices_package));
    // </ImportInitializers>
}

// A Go method is an extension method on its receiver type. The methods of one type are
// in a class of their own beside the package class, so that a method and a package-level
// type, constant or variable can share a name as they do in Go. Each class is declared
// below with the type it holds the methods of; its blocks are in the converted sources,
// in Go's declaration order.

// <MethodHolders>
[GoMethodHost(typeof(main_package.TrickyIterator)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class mainᴛTrickyIterator;
// </MethodHolders>

// A Go method's body sits in its package class beside its type, named with a trailing U+2054 (`String⁔`),
// which no Go identifier can spell. The Go-named extension method its holder declares is a one-line
// forwarder to that body: every call, interface and method set reads the forwarder, and the runtime names
// the body's frame as the Go method.
// <MethodForwarders>
partial class mainᴛTrickyIterator {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static Seq2<nint, nint> iterEcho(this ж<TrickyIterator> Ꮡti, slice<nint> s) => main_package.iterEcho⁔(Ꮡti, s);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static Seq2<nint, nint> iterAll(this ж<TrickyIterator> Ꮡti, slice<nint> s) => main_package.iterAll⁔(Ꮡti, s);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static Seq2<nint, nint> iterOne(this ж<TrickyIterator> Ꮡti, slice<nint> s) => main_package.iterOne⁔(Ꮡti, s);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static Seq2<nint, nint> iterZero(this ж<TrickyIterator> Ꮡti, slice<nint> s) => main_package.iterZero⁔(Ꮡti, s);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void fail(this ref TrickyIterator ti) => main_package.fail⁔(ref ti);
}
// </MethodForwarders>
