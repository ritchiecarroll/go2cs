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
[assembly: GoPositionMap("rangefunc.go", "rangefunc.cs", "ABEuooKCgqa8ooKClL6igoKygpSipLqigoKCsoKCpqKSgqa6ooKCgqa8opKChLKCkpSikqYABxaCkoKCgpSCpoK4gpKCgoKmuIKSgoKUuIKChLiCggAKIoKCgoKCgoKUgoKUlJSClLiCgoKCgoKClIKClJSUgpS4goKUgpSAgqSAgoKClKSmooKU3oIADCQAAhiikoCAgICCgpCCgICAgIKCkIKClILoooKCgoKUpqaAgICAgoKClJCipKKCgoCAgICCgoKUkIKCgoKUppSClLiigoKAgICAgoKClJCCgoKClKiUgpS4woKCgICAgIKCgpSQlIKUpoKCgpSmuKKkwoKCgICAgIKCgpSQlpSCgoKUpriipMKCgoCAgICCgoKUkJaUgoKClKa4oqTCgoKAgICAgoKClJCWlIKCgpSmuKKkwoKCgICAgIKCgoKUkJSClKaCgoKUpriCgICAgIKCgpSQpKTCgpSCgoKUpriCgoCAgICCgoKClJCClILGqKKCgoCAgICCgpSAgICAgoKUgpCCgpCCgryigoKCgoKClIKmlLSCvKKCgoKCgoKClIKmlLSCvKKCgoKCgoKClIKClIKCgpSCgsa0tIK8ooKUkoKClJSCpriAgICAgoKUgICAgIKClIKQgoKQoqiigpSSgoKUlIKmuICAgICCgpSAgICAgoKUgpCCgpCiqKKClIKCgoKUgoKCgoKUgoKmlMaCvMKCgpKCgpSUgqa4goKCgpSCgoKCgpSCgqaUxoK0qMKCgpKCgpSUgqa4goKCgpSCgoKCgpSCgqaUxoK0qMKCgpKCgpSUgqa4goKCgpSCgoKCgpSCgqaUxoK0qMKCgpKCgpSUgqa4goKCgpSCgoKCgpSCgqaUxoK0qMKCgpKCgpSUgqa4goKCgpSCgoKCgpSCgqaUxoK0qMKCgpKCgpSUgqa4goKCgpSCgoKCgpSCgqaUxoK0qMKCgpKCgpSUgqa4goKCgpSCgoKCgpSCgqaUxoK0pKKCgpKCgpSUgqamgICAgIKCgpSQoqSigoKSgoKUlIKmpoCAgICCgoKUkKKkooKCkoKClJSCpqaAgICAgoKEgpaCgoLYkKKkooKCkoKClJSCpqaAgICAgoKEgpaCgoLYkKKkooKCkoKClJSCpqaAgICAgoKGgpSCgoLYkKKSooKCkoKClJSCpqaAgICAgoKEgpSCgoLYkKKkooKCkoKClJSCpqaAgICAgoKClJCkkqKCgpKCgpSUgqamgICAgIKCgpSQpKyCgoKElIKClICAgICCgoKUkLSsgoKChJSCgpSAgICAgoKClJC0qoKCgoSUgoKUgICAgIKCgpSQtKiigpSSgoKCprikpKKClLiigpS6ooKUkoKCgqa4pKiigoKSgpSCuKSmooKUgr6ylJKCgpSUgqa4koKUgpSAgICAgoKUgpCClNaigoKCgrrCgpSSgoKUgpSAgICAgIKCgJSCkICAkpTYwoKUkoKClIKUgICAgICCgoCUgpCAgJKU2MKClJKCgpSClICAgICAgoKAlIKQgICk3NKCgpSSgoKUgpSCgpSUlNqigoKCgpSCgpSCpoKClIKUgpS4goKUgpSClLiCgpSClIK6woKUkoKClIKUgoKUlIKU2MKClJKCgpSClIKClJSClNjCgpSSgoKUgpSCgpSUgpTWooKCgpSCgpSCpoKClIKUgpS4goKUgpSClMzCgpSSgoKUgpSCgpSUlIKC2MKClJKCgpSClIKClJSUgoLYwoKUkoKClIKUgoKUlJSCgtaigoKClIKClIKmgoKUgpSClLiCgpSClLqCgr6CgoKClMqqooCSgoKUAAgKsIKSgICAgICCgICSgICSAAgMsoCSgICAgICCgoKAgJKAgJIACQaygJKAgICAgIKCgJKAgJIACQ6ygKSAkoCAgICQgoKAkoCAkgAJBrKApICSkpKUAAkGsIKSgICAgICCsIKSgICAgICCgICSgICSyYCegICSAAoQogAJFIKCgpQABBKCgoKCooKUopKClIKEyqKCgoKUpqaAgICAgoKUkKKkooKCgpSmpoCAgICCgpSQoqSigIKAgICAgIKAgICAgoKCgoCAlJCAgJKQgICSlIKCuKKAgoCAgICAgoCAgICCgoKCgICUkICAkpCAgJKUgoK4goKAgICggoKAgICQgoKAgICAgoKQgoKQgoKQgqaigoKC", "24-31:1;37-42:1;49-59:1;51-56:1.1;52-54:1.1.1;64-80:1;67-74:1.1;68-72:1.1.1;85-92:1;98-113:1;102-108:1.1;104-106:1.1.1;124-136:1;140-148:1;152-158:1;162-166:1;189-209:1;191-204:1.1;213-233:1;215-228:1.1;300-302:1;303-305:2;316-326:1;327-332:2;338-343:1;364-369:1;391-396:1;404-414:2;422-427:1;432-442:2;450-455:1;460-470:2;478-483:1;488-498:2;506-512:1;520-530:2;533-538:3;546-556:1;560-566:2;580-591:1;584-589:1.1;687-700:1;702-713:2;706-711:2.1;722-735:1;737-748:2;741-746:2.1;790-803:1;838-851:1;886-899:1;934-947:1;982-995:1;1030-1043:1;1078-1091:1;1124-1137:1;1138-1143:2;1149-1162:1;1163-1168:2;1174-1187:1;1188-1203:2;1209-1222:1;1223-1238:2;1244-1257:1;1258-1273:2;1278-1291:1;1292-1306:2;1312-1325:1;1326-1331:2;1337-1350:1;1351-1356:2;1375-1380:1;1399-1404:1;1422-1427:1;1437-1446:1;1473-1482:1;1493-1500:1;1522-1535:1;1541-1543:2;1544-1549:3;1566-1568:1;1574-1576:2;1577-1582:3;1590-1592:1;1598-1600:2;1601-1606:3;1614-1616:1;1622-1624:2;1625-1630:3;1640-1642:1;1648-1650:2;1721-1723:1;1729-1731:2;1746-1748:1;1754-1756:2;1771-1773:1;1779-1781:2;1839-1841:1;1847-1849:2;1865-1867:1;1873-1875:2;1891-1893:1;1899-1901:2;1956-1958:1;1965-1972:1;1966-1971:1.1;1981-1981:1;1992-1992:1;1993-1995:2;2003-2003:1;2004-2008:2;2013-2013:1;2014-2017:2;2026-2026:1;2028-2028:2;2029-2032:3;2037-2037:1;2039-2039:2;2048-2048:1;2049-2057:2;2050-2056:2.1;2051-2051:2.1.1;2052-2054:2.1.2;2092-2109:1;2095-2100:1.1;2096-2098:1.1.1;2113-2123:1;2124-2128:2;2132-2142:1;2143-2147:2;2151-2162:1;2152-2160:1.1;2153-2159:1.1.1;2170-2181:1;2171-2179:1.1;2172-2178:1.1.1;2190-2200:1;2192-2198:1.1;2194-2196:1.1.1", "", "47=Invoke/1/1/5;70=Invoke/1/1/7;2642=Invoke/1/1/6;2713=Invoke/1/1/5", "2459:21", "51:80,52:25,74:85,75:25,118:91,119:29,337:49,338:13,459:57,460:13,499:57,500:13,539:58,540:13,579:63,580:13,624:58,625:13,662:59,663:13,835:54,836:13,886:54,887:13,974:54,975:13,1030:54,1031:13,1086:54,1087:13,1142:55,1143:13,1198:55,1199:13,1254:55,1255:13,1310:55,1311:13,1364:60,1365:13,1401:65,1402:13,1438:60,1439:13,1485:65,1486:13,1532:60,1533:13,1578:65,1579:13,1625:60,1626:13,1661:65,1662:13,1783:52,1784:13,1827:52,1828:13,1850:56,1851:13,1883:58,1884:13,1903:62,1904:17,1942:51,1943:13,1951:55,1952:17,1984:51,1985:13,1993:55,1994:17,2026:51,2027:13,2035:55,2036:17,2069:51,2070:13,2078:55,2079:17,2157:50,2158:13,2166:54,2167:17,2189:50,2190:13,2198:54,2199:17,2221:50,2222:13,2230:54,2231:17,2298:50,2299:13,2307:54,2308:17,2331:50,2332:13,2340:54,2341:17,2364:50,2365:13,2373:54,2374:17,2456:41,2457:13,2476:41,2477:13,2506:41,2507:13,2539:41,2540:13,2574:41,2575:13,2610:41,2611:13,2633:41,2634:13,2646:55,2647:25,2716:62,2717:21,2737:61,2738:13,2767:66,2768:13")]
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
