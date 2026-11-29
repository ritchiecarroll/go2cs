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
[assembly: GoPositionMap("rangefunc.go", "rangefunc.cs", "ABEuooKCgqa8ooKClL6igoKygpSipLqigoKCsoKCpqKSgqa6ooKCgqa8opKChLKCkpSikqYABxaCkoKCgpSCpoK4gpKCgoKmuIKSgoKUuIKChLiCggAKIoKCgoKCgoKUgoKUlJSClLiCgoKCgoKClIKClJSUgpS4goKUgpSAgqSAgoKClKSmooKU3oIADCQAAhiikoCAgICCgpCCgICAgIKCkIKClILoooKCgoKUpqaAgICAgoKClJCipKKCgoCAgICCgoKUkIKCgoKUppSClLiigoKAgICAgoKClJCCgoKClKiUgpS4woKCgICAgIKCgpSQhIKUpoKCgpSmuKKkwoKCgICAgIKCgpSQhpSCgoKUpriipMKCgoCAgICCgoKUkIaUgoKClKa4oqTCgoKAgICAgoKClJCGlIKCgpSmuKKkwoKCgICAgIKCgoKUkISClKaCgoKUpriCgICAgIKCgpSQpKTCgpSCgoKUpriCgoCAgICCgoKClJCClILGqKKCgoCAgICCgpSAgICAgoKUgpCCgpCCgryigoKCgoKClIKmlLSCvKKCgoKCgoKClIKmlLSCvKKCgoKCgoKClIKClIKCgpSCgsa0tIK8ooKUkoKClJSCpriAgICAgoKUgICAgIKClIKQgoKQoqiigpSSgoKUlIKmuICAgICCgpSAgICAgoKUgpCCgpCiqKKClIKCgoKUgoKCgoKUgoKmlMaCvMKCgpKCgpSUgqa4goKCgpSCgoKCgpSCgqaUxoK0qMKCgpKCgpSUgqa4goKCgpSCgoKCgpSCgqaUxoK0qMKCgpKCgpSUgqa4goKCgpSCgoKCgpSCgqaUxoK0qMKCgpKCgpSUgqa4goKCgpSCgoKCgpSCgqaUxoK0qMKCgpKCgpSUgqa4goKCgpSCgoKCgpSCgqaUxoK0qMKCgpKCgpSUgqa4goKCgpSCgoKCgpSCgqaUxoK0qMKCgpKCgpSUgqa4goKCgpSCgoKCgpSCgqaUxoK0pKKCgpKCgpSUgqamgICAgIKCgpSQoqSigoKSgoKUlIKmpoCAgICCgoKUkKKkooKCkoKClJSCpqaAgICAgoKEgpaCgoLYkKKkooKCkoKClJSCpqaAgICAgoKEgpaCgoLYkKKkooKCkoKClJSCpqaAgICAgoKGgpSCgoLYkKKSooKCkoKClJSCpqaAgICAgoKEgpSCgoLYkKKkooKCkoKClJSCpqaAgICAgoKClJCkkqKCgpKCgpSUgqamgICAgIKCgpSQpKyCgoKElIKClICAgICCgoKUkLSsgoKChJSCgpSAgICAgoKClJC0qoKCgoSUgoKUgICAgIKCgpSQtKiigpSSgoKCprikpKKClLiigpS6ooKUkoKCgqa4pKiigoKSgpSCuKSmooKUgr6ylJKCgpSUgqa4koKUgpSAgICAgoKUgpCClNaigoKCgrrCgpSSgoKUgpSAgICAgIKCgJSCkICAkpTYwoKUkoKClIKUgICAgICCgoCUgpCAgJKU2MKClJKCgpSClICAgICAgoKAlIKQgICk3NKCgpSSgoKUgpSCgpSUlNqigoKCgpSCgpSCpoKClIKUgpS4goKUgpSClLiCgpSClIK6woKUkoKClIKUgoKUlIKU2MKClJKCgpSClIKClJSClNjCgpSSgoKUgpSCgpSUgpTWooKCgpSCgpSCpoKClIKUgpS4goKUgpSClMzCgpSSgoKUgpSCgpSUlIKC2MKClJKCgpSClIKClJSUgoLYwoKUkoKClIKUgoKUlJSCgtaigoKClIKClIKmgoKUgpSClLiCgpSClLqCgr6CgoKClMqqooCSgoKUAAgKsIKSgICAgICCgICSgICSAAgMsoCSgICAgICCgoKAgJKAgJIACQaygJKAgICAgIKCgJKAgJIACQ6ygKSAkoCAgICQgoKAkoCAkgAJBrKApICSkpKUAAkGsIKSgICAgICCsIKSgICAgICCgICSgICSyYCegICSAAoQogAJFIKCgpQABBKCgoKCooKUopKClIKEyqKCgoKUpqaAgICAgoKUkKKkooKCgpSmpoCAgICCgpSQoqSigIKAgICAgIKAgICAgoKCgoCAlJCAgJKQgICSlIKCuKKAgoCAgICAgoCAgICCgoKCgICUkICAkpCAgJKUgoK4goKAgICggoKAgICQgoKAgICAgoKQgoKQgoKQgqaigoKC", "24-31:1;37-42:1;49-59:1;51-56:1.1;52-54:1.1.1;64-80:1;67-74:1.1;68-72:1.1.1;85-92:1;98-113:1;102-108:1.1;104-106:1.1.1;124-136:1;140-148:1;152-158:1;162-166:1;189-209:1;191-204:1.1;213-233:1;215-228:1.1;300-302:1;303-305:2;316-326:1;327-332:2;338-343:1;364-369:1;391-396:1;404-414:2;422-427:1;432-442:2;450-455:1;460-470:2;478-483:1;488-498:2;506-512:1;520-530:2;533-538:3;546-556:1;560-566:2;580-591:1;584-589:1.1;687-700:1;702-713:2;706-711:2.1;722-735:1;737-748:2;741-746:2.1;790-803:1;838-851:1;886-899:1;934-947:1;982-995:1;1030-1043:1;1078-1091:1;1124-1137:1;1138-1143:2;1149-1162:1;1163-1168:2;1174-1187:1;1188-1203:2;1209-1222:1;1223-1238:2;1244-1257:1;1258-1273:2;1278-1291:1;1292-1306:2;1312-1325:1;1326-1331:2;1337-1350:1;1351-1356:2;1375-1380:1;1399-1404:1;1422-1427:1;1437-1446:1;1473-1482:1;1493-1500:1;1522-1535:1;1541-1543:2;1544-1549:3;1566-1568:1;1574-1576:2;1577-1582:3;1590-1592:1;1598-1600:2;1601-1606:3;1614-1616:1;1622-1624:2;1625-1630:3;1640-1642:1;1648-1650:2;1721-1723:1;1729-1731:2;1746-1748:1;1754-1756:2;1771-1773:1;1779-1781:2;1839-1841:1;1847-1849:2;1865-1867:1;1873-1875:2;1891-1893:1;1899-1901:2;1956-1958:1;1965-1972:1;1966-1971:1.1;1981-1981:1;1992-1992:1;1993-1995:2;2003-2003:1;2004-2008:2;2013-2013:1;2014-2017:2;2026-2026:1;2028-2028:2;2029-2032:3;2037-2037:1;2039-2039:2;2048-2048:1;2049-2057:2;2050-2056:2.1;2051-2051:2.1.1;2052-2054:2.1.2;2092-2109:1;2095-2100:1.1;2096-2098:1.1.1;2113-2123:1;2124-2128:2;2132-2142:1;2143-2147:2;2151-2162:1;2152-2160:1.1;2153-2159:1.1.1;2170-2181:1;2171-2179:1.1;2172-2178:1.1.1;2190-2200:1;2192-2198:1.1;2194-2196:1.1.1", "", "47=Invoke/1/1/5;70=Invoke/1/1/7;2637=Invoke/1/1/6;2708=Invoke/1/1/5", "2454:21", "51:80,52:25,74:85,75:25,118:91,119:29,337:49,338:13,458:57,459:13,497:57,498:13,536:58,537:13,575:63,576:13,619:58,620:13,657:59,658:13,830:54,831:13,881:54,882:13,969:54,970:13,1025:54,1026:13,1081:54,1082:13,1137:55,1138:13,1193:55,1194:13,1249:55,1250:13,1305:55,1306:13,1359:60,1360:13,1396:65,1397:13,1433:60,1434:13,1480:65,1481:13,1527:60,1528:13,1573:65,1574:13,1620:60,1621:13,1656:65,1657:13,1778:52,1779:13,1822:52,1823:13,1845:56,1846:13,1878:58,1879:13,1898:62,1899:17,1937:51,1938:13,1946:55,1947:17,1979:51,1980:13,1988:55,1989:17,2021:51,2022:13,2030:55,2031:17,2064:51,2065:13,2073:55,2074:17,2152:50,2153:13,2161:54,2162:17,2184:50,2185:13,2193:54,2194:17,2216:50,2217:13,2225:54,2226:17,2293:50,2294:13,2302:54,2303:17,2326:50,2327:13,2335:54,2336:17,2359:50,2360:13,2368:54,2369:17,2451:41,2452:13,2471:41,2472:13,2501:41,2502:13,2534:41,2535:13,2569:41,2570:13,2605:41,2606:13,2628:41,2629:13,2641:55,2642:25,2711:62,2712:21,2732:61,2733:13,2762:66,2763:13")]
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
