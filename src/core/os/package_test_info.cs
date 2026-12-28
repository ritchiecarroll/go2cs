// go2cs metadata anchor for a production-reference test project: the test assembly
// REFERENCES the colocated production project instead of
// recompiling its sources, so the production assembly is the single identity for the
// production types and no production class partial may be declared here. The first —
// and only — class is the test metadata class the go2cs-gen generators anchor
// generated adapters and partials to.
global using static global::go.os_package;
global using static global::go.os_internal_test_package;

// <ImportedTypeAliases>
global using osꓸFileInfo = go.io.fs_package.FileInfo;
global using osꓸFileMode = go.io.fs_package.FileMode;
global using osꓸPathError = go.io.fs_package.PathError;
using fs = go.io.fs_package;
using Δos = go.os_package;
using Δtesting = go.testing_package;
// </ImportedTypeAliases>

using go;
using static global::go.os_test_package;

// <ExportedTypeAliases>
[assembly: GoDynamicTypeLift("7374727563747b696e20737472696e673b206f757420737472696e677d", "expandTestsᴛ1")]
[assembly: GoDynamicTypeLift("7374727563747b6e616d6520737472696e673b20662066756e63282a6f732e46696c6529206572726f727d", "nilFileMethodTestsᴛ1")]
[assembly: GoDynamicTypeLift("7374727563747b74696d656f75742074696d652e4475726174696f6e3b207865727273205b325d6572726f727d", "readTimeoutTestsᴛ1")]
// </ExportedTypeAliases>

// <InterfaceImplementations>
[assembly: GoImplement<bytes_package.Buffer, io_package.Writer>(Pointer = true)]
[assembly: GoImplement<go.io.fs_package.File, io_package.Reader>]
[assembly: GoImplement<go.math.rand_package.Rand, io_package.Reader>(Pointer = true)]
[assembly: GoImplement<go.testing.fstest_package.MapFS, go.io.fs_package.FS>]
[assembly: GoImplement<myErrorIs, error>(Promoted = true)]
[assembly: GoImplement<myErrorIs, error>]
[assembly: GoImplement<net_package.Conn, io_package.Reader>]
[assembly: GoImplement<net_package.Conn, io_package.Writer>]
[assembly: GoImplement<neverEnding, io_package.Reader>]
[assembly: GoImplement<os_package.File, io_package.ReadCloser>(Pointer = true)]
[assembly: GoImplement<os_package.File, io_package.Reader>(Pointer = true)]
[assembly: GoImplement<os_package.File, io_package.WriteCloser>(Pointer = true)]
[assembly: GoImplement<randReader, io_package.Reader>(Pointer = true)]
[assembly: GoImplement<strings_package.Builder, io_package.Writer>(Pointer = true)]
[assembly: GoImplement<strings_package.Reader, io_package.Reader>(Pointer = true)]
[assembly: GoImplement<syscall_package.Signal, os_package.Signal>]
[assembly: GoImplement<testing_package.T, global::go.os_internal_test_package.cleanuper>(Pointer = true)]
[assembly: GoImplement<testing_package.T, testing_package.TB>(Pointer = true)]
[assembly: GoImplement<zeroReader, io_package.Reader>]
// </InterfaceImplementations>

// <ImplicitConversions>
// </ImplicitConversions>

// This package's string literals are hoisted to `static readonly` fields (the standard
// library's form, or -hoist-literals), so no converted file passes a bare literal for
// go2cs-gen's literal interceptor to box. The stamp below tells the generator to skip
// the assembly.
[assembly: GoHoistedLiterals]

// The struct types whose fields this package reaches through a pointer, as Go spells it, `p.f`:
// go2cs-gen emits a field property on the pointer for each of their fields.
[assembly: GoFieldAccess(typeof(_REPARSE_DATA_BUFFER))]
[assembly: GoFieldAccess(typeof(go.@internal.syscall.windows_package.LUID_AND_ATTRIBUTES))]
[assembly: GoFieldAccess(typeof(go.@internal.syscall.windows_package.MountPointReparseBuffer))]
[assembly: GoFieldAccess(typeof(go.@internal.syscall.windows_package.REPARSE_DATA_BUFFER))]
[assembly: GoFieldAccess(typeof(go.@internal.syscall.windows_package.SymbolicLinkReparseBuffer))]
[assembly: GoFieldAccess(typeof(go.io.fs_package.PathError))]
[assembly: GoFieldAccess(typeof(go.os.exec_package.Cmd))]
[assembly: GoFieldAccess(typeof(os_package.LinkError))]
[assembly: GoFieldAccess(typeof(os_package.Process))]
[assembly: GoFieldAccess(typeof(os_package.SyscallError))]
[assembly: GoFieldAccess(typeof(osꓸPathError))]
[assembly: GoFieldAccess(typeof(rootMultiTest))]
[assembly: GoFieldAccess(typeof(sysDir))]
[assembly: GoFieldAccess(typeof(syscall_package.Rusage))]
[assembly: GoFieldAccess(typeof(testFileDesc))]
[assembly: GoFieldAccess(typeof(time_package.Ticker))]
[assembly: GoFieldAccess(typeof(time_package.Timer))]

// Go source positions are recorded here, one `GoPositionMap` attribute per converted
// source file in this compilation, so that `runtime.Caller` and the tracebacks built on it
// can name the GO file and line a frame was converted from rather than the emitted C# one.
// Each record carries the Go file's identity and an encoded C#-line to Go-line table
// TOGETHER: a frame either has a record and reports a position that exists in the Go tree,
// or has none - golib, the BCL and hand-written conversions - and reports its own C# position.

// <GoSourcePositionMaps>
[assembly: GoPositionMap("os/copy_test.go", "copy_test.cs", "ABo0soKUgoKUkoKUgqaCgpSkgoKCooKClIKigoKClIKUgpSClNSCgpSCgpSSgpSCpoKCgpSmgoKCgoKUgqKCgpSSlIKCpoKClJSCgqaCuIKClIKmgoKCpoKCgqaCgoKogpS61IKCgoKCgoKUgoKUgpSClJTagoLugqaCgpSmsoKCpoKClJKClIKUgqaCooKCgpSUgoKClA==", "51-56:1;57-63:2;90-96:1;106-165:2;228-238:1;240-247:2", "", "176=LimitReader/1/2/1,LimitReader/2/2/2", "39:17,52:17,97:17,129:33")]
[assembly: GoPositionMap("os/env_test.go", "env_test.cs", "AB8ekpSkpKSkpKSklNYAFC6CgoKCABIOgoKCgoKUlIKCgoKUuIKCgoKCAAwKgoKCgoKCppSAgqSClICCpIIACwiCgqaCpoKCyoCCpICCpIKAgqQACQSCgoKClIKCgpSCgpSaspSCgsqUgqaCgoKCyoI=", "72-79:1;76-76:1.1;80-87:2;84-84:2.1;102-110:1;130-139:1", "", "", "", "188:70,189:9")]
[assembly: GoPositionMap("os/error_test.go", "error_test.cs", "ABkggpSCgoKUgpKCgoKUgpT0goKCpoKCgpSAgraCgoKUlICCpAAIBoKCgoCCtoKAgsiCgpSClAAIEgAPIIKCgIKkgIKkgIKkgIIAChTcgoKAgqSAggAMCoKUgoKClIKClIKSgoKUgoKCgpTEgoKC/MSCgg==", "", "", "", "36:17,212:17")]
[assembly: GoPositionMap("os/error_windows_test.go", "error_windows_test.cs", "AA4egpQADyI=")]
[assembly: GoPositionMap("os/exec_test.go", "exec_test.cs", "ABcigoKUgqaCgpSCgri06JSCgpSCgpSSpMqClIKmlpKCpoKU", "", "", "", "64:17,66:17")]
[assembly: GoPositionMap("os/exec_windows_test.go", "exec_windows_test.cs", "AB8olIKUlJKClIKClJKClJSClIKCgoKUgoKUgoKUgqyygoKSgoKUgoKmgoKUlIIACgSCgoKCpoKCgoKUkoKmgoKEkoKCpoKUgpQ=", "68-82:1;100-103:1;106-114:2", "", "", "49:17", "125:64,126:9")]
[assembly: GoPositionMap("os/executable_test.go", "executable_test.cs", "ABwggpSUgoKCgpSUgoKUlKaClIKCgqaUgoLKlIKCgpSCgpSCuIKCgpSCgpQACgaCgqS0pJSUgpSCgqaCgoKmgoKC")]
[assembly: GoPositionMap("os/file_test.go", "file_test.cs", "ACEegpSCgoCCpAAHEIKCuIIABxCCgoIACAqClIKCgIKkgIK2griCgoKClIIACgqClIKCgIKkgIKkgIKklJK4gqKCgoKClIKUlIKUgoLKktyCooKCgoKUgpSUgpSCgg==", "99-125:1;105-116:1.1;127-155:2;135-146:2.1", "", "44=Join/1/11/1,Join/2/11/1,Join/3/11/2,Join/4/11/2,Join/5/11/3,Join/6/11/3,Join/7/11/4,Join/8/11/5,Join/9/11/5,Join/10/11/6,Join/11/11/6;59=Join/1/5/2,Join/2/5/3,Join/3/5/4,Join/4/5/5,Join/5/5/6")]
[assembly: GoPositionMap("os/os_test.go", "os_test.cs", "ACk+goKCgqaUpgAPIIKkAAgQgoKU7oKCgoKCpoLqAAkSAAsWAAgSAAwUgoKClJKCpoKClKaipLSkpqKCgoKUkoKUgqamguSClIKCgpSSpIKCAAoIgpSUgoKUgpSAgraUgoKCpoKClIKUgILIgoKUgoKUlIKClJSCgpTEgpSCgoKUkoKClJKkgoKUxIKUgoKClJKkgoKCzJKUgoKClKSCgoKUgoKClJaSlIKCgpSUgpSCggAICIKSlIKClJKCgpSCgoKClIKUgpSUgqaClNaCkpSCgpSSgoKUgoKCgpSClIKUlIKmgpTWgpKUgoKUkoKClIKCgoKUgpSClIKCgpSClIKUgoKClIKmgqaClAAIBoKUgoKmgpSCgqaClIKCpqKCgoKClIKCgpSUpqKCgoKClIKCgpSUpqKCgoKClIKCgpSUpoKmgqaCpqKCgoKCyqKCgoKCyoLmguaCpoKmgqaCqLKCgoKCgpSClIKUgpQADAqipoKktIKClLS0pIKClJKCgpSCgpSSgoKUgoKmxIKClJSCgoKClIKmgoKCgoK4goKCgpSSuIKCgoKUkriCgoKClJK4lIKCgqaCgoKCpoKCgoKCuIKCgpSCAA8Iguy2goKClKaCgoKCgoKClJKUkoKClJSCgoKUgqaAhLaCgIS2goCCAAkKkpSCgpSCgoKClKSCgpSClIKUlIIADASClLyCgoKCppKCgpSClIKCpoKUgqaCgpSCgpSCpoKUgpSClIKUgsbEyIL0gpQABRCCgoKCgoKmkoKClIKUgoKUgoKUgpSCgpSClIKClIKUgoKUgpSClIKClIKUgoKU5oKClJSCgoKClIKClIIACQiCgqSCgpSClIKClIKCuIKCpIKUgoKmgoKUgoKmgoKUgpSCgpSC6IKCpIKUgpSClILGxAAKCIKCpJSCuIKCpIKUgpSClIKUgsbEAA8IgpIAAhCCgpS4spKUgqaUgpSmgqaCgsqCgoKmgqaC3IKSlIKClJKCgoKUlIKClIKCgqaCAA0GgoKUgoKktIKCtIKCgpSCgqSCgoKmgoKClIK4lIKUlKaCgpSAgqSUgoKUgIKkpqKCgoKUgriClJSCgoKCgoKCgoKCgriClJSCgoKCgoKCgoKCgviClIKCgriUgqaCpu6ClIKmgpSUlKaClIKCgvaCgpSCgoKUgoKmgoKkgraCgoKUgoK4griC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", "139-143:1;167-174:1;341-374:1;378-411:1;415-466:1;684-690:1;692-701:2;703-712:3;714-723:4;770-775:1;781-788:2;789-795:3;796-803:4;1148-1150:1;1151-1157:2;1161-1200:3;1205-1231:1;1356-1361:1;1742-1783:1;1869-1869:1;1870-1870:2;2161-2171:1;2239-2269:1;2285-2342:1;2294-2341:1.1;2349-2370:1;2383-2438:1;2384-2437:1.1;2720-2774:1;2797-2802:1;2812-2817:1;2850-2859:1;2932-2939:1;2984-2994:1;3016-3035:1;3259-3261:1;3262-3272:2;3263-3271:2.1;3314-3333:1;3448-3455:1;3509-3511:1;3525-3530:1;3531-3536:2;3537-3541:3;3561-3585:1;3587-3602:2;3604-3618:3;3637-3641:1;3766-3831:1;3913-3965:1;3971-4001:1;4005-4021:1;4097-4127:1;4100-4117:1.1", "", "70=Invoke/1/1/73;87=Join/1/1/1;110=Getenv/1/1/1;132=GOROOT/1/1/1;1452=Join/1/1/1;2268=Error/1/2/1,HasSuffix/1/2/1,Error/2/2/2,HasSuffix/2/2/2;4514=Name/1/1/1,Mode/1/1/1;4556=Mode/1/2/1,Mode/2/2/1;4562=Mode/1/1/1", "316:17,366:17,415:21,457:21,499:21,768:17,778:17,930:21,991:17,1437:21,1871:17,1920:21,2041:17,2224:21,2310:17,2599:17,2853:29,2992:17,3153:17,3895:25,3986:17,4182:17,4493:17", "160:40,161:9,3315:51,3316:9")]
[assembly: GoPositionMap("os/os_windows_test.go", "os_windows_test.cs", "AC5EgpqClIKClJSCgqaCgpSCgpSCpoKCgpSCAA0UgoKUgoKClIKClIKClIKCgoKCpoKCgpSCgqaCgoKUgIKCpIKClIKCpoKCgpSClKaUgIIAESKCgoKmgoKmgqaCpoKCgqaCpoKokgALGKKCgqaClIKUlIKCuKKCgoKCgoKCgoKUgoKClAAJBqLcgoKCAAcQgoKCuIKCgsqCgpS6lKaCgoKUgoKClJSUgoKUgoKUgoKmooKCgoKCgoKCgpSClIKCgpTWooKCgoK4goKUuriClIKClJSCgpQACBaCgoLcgoKCqILkgoKClJSCgpSCgoKClIKU1IKUlIKUgoKClIKCpoKClIKCAAIYAAoEAAoWgoKClJSSgoK4lIKClIKCgpSCpoKUgoKUlIKClIKmgoKUgpQAEwSCgqaUgpSClKaCgqaCgpSUuIKCgriClIKClJKC9IKClJSCgpSC6IKCguiClIKClKSCgqaCgqaCgqaClJSCgpSCgoKCgriCgpSkgoKUlIKUlIKUgpSCgpSUgpSCuIKCkqaCgpSCgoKUlAAIEoKCgpKCgoKUgoKUgoKCgqaCgoKCgoKCgoKUgoKUgriCgpSC3AAIBIKUgoKCgpSClIKUqsKCgoKUlIKClLyygoKUgpKCABoIgoKUlJQAABiCgqaCgoKCgqYAMmaCgoKmgoKClJKCAAwKhJKCgpSUgoLKgoKClKaokpSCgpQACAaClIKClKSCgqaCgpSkgoKmgpSUgpSCgpSkgoKUgpSUgpSCgpSC7rKClJSCgoCCtoKAggAEEMKClIKCgqaUgoKClJSCgpSSgoKClNzCpoKCpoKCyoKClIKUgoKCgpTKgpSUgoKCgqaCgpSkgoKUgqaCgqaClMaSlIKC/taCgoKCpuaCgoKmgpSUgoKmgoKCgoKCgpSS/KKCgoKClIIADQaCAAoggoKCgpSUgpSUgpSUgpSmkoKUgqaCgpSCgoKCpoKmgoKCgpSUgoKUgpSCgpSUpoKCgqaCpoKClIIACQyCuIKCgpSCgpSCgoKClIKCggAMCMqCgqaClIKCyoKCpoKCpoKCgqaClKamgpSAgqSAgqSApraCgpSCAAoIgoKCgrjKgoKCgpSUgpSCgpSCpoKClIKCgpSCuIKCuIKCgoKCpoKUgviCgoL4goKCgpSCgriCgoCkgoKCgpSCpoKClIK4goKUgoKUgpSClIK4goKUgoKUgpSClJSUlIKCgpSkgoKClIKmgqaCgpSClNSmgoKCgoKUgqaCpoK2goKUtoKCyoKCgoKCgqaClJSCgoKUgoKUkoKmppTagqaCpoKmgoKCpoKClIKClIKClIKSgqamgoKCooKCgoKUgriCgoKCgoKClIKmgvaCioKisoKCgpSCuIKCgoKCgoKClIKUgqaCpoKCgpSCgoKUgqaCgpSCAAkIgoIABRSykoKCgoKCgsqCgoKCgoKmgoKUgqaClpKClIKmgoKUgpSCgoKUgoKClIKUguimgoKCgoKUlKSCgpSClJSCgoKClKKClIKmgvSCggAFFLKSgoKCgsqCgoKClIKCpoKCgpSCuIKCgoKUlIKCgpSCuIKCgoKUgoKmgoKC6IKCgoKCgqKCpKSCgoKUgIKUgqTIlIKCgpSCuIKC1sqCgoKmlIKClIKUlIK4gpKSgoKmgpSCpoKUgpSCuKaCuIKCgti0pJSClJSClJKCgqbqpJSCgpSCkoKCgpSCgpSCgqaClNSCggAbOIIACQqCAAcQAAcWspKCgoKUkoKUlIKUuIKCgoKClIKmgriChqKCgpSmgoKCgqSCgpSCAA0EpoIACBKSgoKCgpSUgpSCgpSCgoKUppKUlIKmgpSCgIKkgoCCpIKUuJTKppSCgpSCpIK4goKCgoKAgraAgqQ=", "259-264:1;270-275:2;285-291:3;358-364:1;388-390:2;395-400:3;404-409:4;493-498:1;693-695:1;720-764:2;722-735:2.1;1260-1324:1;1477-1483:1;1484-1486:2;1487-1489:3;1513-1513:1;1661-1665:1;1707-1711:1;1718-1729:1;1754-1765:1;1823-1831:1;1918-1925:1;1942-1948:1;2015-2035:1;2026-2028:1.1;2070-2078:1;2081-2086:2;2135-2154:1;2155-2158:2;2232-2247:1;2305-2352:1;2373-2378:1", "", "", "415:17,648:17,694:17,734:17,1039:17,1084:17,1096:17,1116:17,1195:17,1262:17,1770:17,1818:17,1826:17,2120:17,2501:25,2547:17,2604:25", "536:59,537:9,770:49,771:9,1702:55,1703:9,2139:44,2140:9,2310:70,2311:9")]
[assembly: GoPositionMap("os/path_test.go", "path_test.cs", "ABQg9IKCgoKCgqaCgoK4goK4goKClLaCgpSCgpSCuIKCgpSCgpSCpoKCgoKm5oKCgoKClIKClIK4goKUgoKAgraCgIK2goCCAAwIgqSkgqaCgoKClIKUlA==", "19-81:1", "", "", "57:21")]
[assembly: GoPositionMap("os/path_windows_test.go", "path_windows_test.cs", "ACAkuIKClIK4ggBFjAGCgpSCgoKUgoKCgoKCyoKUgoKClICCpICCAAgIgoKUgoKCgpSUgoCCtoKAgsiClMqCgoKUuJSCgoCCtoCCAAgIgoKmgoKClKaCgqaCgpSCgoKClILmpoKCgoKClIKCAAkIgoKApIKAgqSAgraAgsiCgoKClJSAgsimgILIgpSCpoKUgqaigoKC", "241-241:1;258-263:1")]
[assembly: GoPositionMap("os/pipe_test.go", "pipe_test.cs", "ACI8AAoWgoKUgqaClKaCgoKUgpSClIIADwqCpLaCgpSktLSCxuymyoKClIIABxCCgoKCgoKCgpSCgpSCgoKCgoKm3IKCgoKCgoKCgoKCgpSC6MqCpoKCgqamgoKUksjYlIKClJSCuIKClJSCgoKCgpSUlIKmgvyypKSCgoKCgoKCpqaClIKClJKSgoKCgoKClPSClIKCgqamgpSCgqaCqJKYooKCgoKmgpSClNyClICCyIKmgpSCgqYAAhAACQqCgpSCkoKUpoKilIKCgoKCuIKClJSCgoKCgpSmgoKClJbsgoKUkqSCkoKClIKCgqSCxIKUgoKUkqSUgoKCooKCgoKClJSCsoK4gsqCgpSC", "194-209:1;306-321:1;364-369:1;372-388:2;422-425:1;450-458:1;461-475:2", "", "", "219:17,221:17,305:17,307:17,426:21,472:17,474:17,503:17,505:17", "415:47,416:9")]
[assembly: GoPositionMap("os/rawconn_test.go", "rawconn_test.cs", "AA8igpSCgpSSpIKClIKCpoKCgpSClIKmgoKSgpSClIKUgpSClA==", "37-40:1;50-53:2", "", "", "24:17,26:17")]
[assembly: GoPositionMap("os/read_test.go", "read_test.cs", "ABQigoKClIIACQiClIKCgqaCgoKm5oKUgoKUkpSYgqaCgqaClNSCgpSClKaUgoKCgpSCgpSCgpSCuIKUgoKmgoKClIKCpoKCgqaCgoKUtLaClII=", "", "", "", "67:17")]
[assembly: GoPositionMap("os/removeall_test.go", "removeall_test.cs", "AB0ogpSCgqaCgoKmgoKUgoKUgriClIKClIKClIK4gpSCgpSCgoKUgoKUgriUgqaCgoKUlIIACRSClIKCuIKUggAICpKClJSCpoCCpIKCgoKUlICCpICC+IKktLaCpoKCgpSC3IKCpoKCuIKUgriClIKCgoCCpICCpIKC/JKUgoKAgtqUgIK2gIKkxpKUlIIAChamkoKClIKCpqaCgqaCgoLKpoKCyoKCgqamgoKCgqaCuJSCpLaCppSCgoCCpICCpICC+pKClJSCpoKUgoKCgpTKgpS4lJSUgtyUpoKClKSCgpQADwSCgqaCgoKU3IKUgpSCgtyCgoKUgoKClIK4goKCgoKUgqaCuKKCgpSCyoKAgqSAgtqCgriClIKmgoKmgsSCgqSkgriigoKCgoKCgpSCgg==", "261-272:1;498-500:1", "", "", "456:17", "575:70,576:9")]
[assembly: GoPositionMap("os/root_test.go", "root_test.cs", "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", "30-33:1;34-42:2;132-147:1;378-393:1;399-420:1;427-443:1;452-480:1;489-536:1;542-567:1;578-603:1;609-628:1;634-655:1;661-682:1;688-731:1;760-778:1;784-815:1;821-844:1;862-952:1;970-1026:1;1033-1049:1;1260-1264:1;1273-1275:2;1287-1344:1;1317-1327:1.1;1349-1370:1;1376-1389:1;1398-1422:1;1428-1436:1;1442-1450:1;1459-1467:1;1476-1484:1;1490-1502:1;1508-1520:1;1526-1532:1;1554-1622:1;1566-1620:1.1;1629-1641:1;1722-1725:1;1728-1731:2;1734-1737:3;1740-1743:4;1746-1748:5;1764-1783:1;1846-1854:1;2019-2034:1;2020-2033:1.1;2021-2026:1.1.1;2036-2044:2;2045-2058:3;2060-2068:4;2070-2079:5;2081-2090:6;2092-2100:7;2151-2154:1;2165-2173:1;2180-2182:2;2222-2229:1;2265-2287:2;2343-2345:1;2353-2363:2;2514-2566:1;2646-2669:1;2810-2848:1;2857-2915:1;2922-2999:1;2947-2949:1.1;3003-3029:1;3042-3067:1;3071-3120:1;3124-3168:1;3172-3174:1;3178-3186:1;3226-3287:1;3291-3333:1;3337-3361:1;3365-3391:1;3395-3419:1;3423-3445:1;3449-3472:1;3476-3499:1;3503-3533:1", "", "190=Invoke/1/1/119;1254=Repeat/1/1/123;3741=finalKind/1/2/1,finalKind/2/2/1,isLink/1/2/1,isLink/2/2/1", "47:21,154:21,416:25,444:25,706:25,856:17,1491:21,1554:25,1897:17,1913:17,1940:17,2006:21,2056:17,2099:25,2142:17,2151:17,2195:17,2218:17,2239:17,2252:17,2268:17,2306:17,2323:25,3209:17,3289:25,3451:25,4132:25")]
[assembly: GoPositionMap("os/root_windows_test.go", "root_windows_test.cs", "ABcqgoKClIKClIKCgoIAFAqCgoDIgoKCgoKCgoKCgoCSgrqSgoKUkoKClNqygoKUgoKUkoKClIKClIKU6KKCgoKUpAAXLKKCgpSCpoKClIKClILcgoKUgoKUgriUgoKClJSClJSCgoKCpoKCpoKUAAgKooKCgpSkgpSCppQAFCqigoLcgoKUlIKUgoKClJSClJSUgoKCgqSCgpSkgoKUguSClIKCgpQACBAABxayooKClJKClJSClJSUgoLmgoKCgpSSgoKClIKmgpSUgoKCgoKUlqKCgpSC", "22-36:1;41-41:1;53-58:2;55-55:2.1;132-167:1;241-269:1;320-334:1", "", "", "91:17,115:17,143:17,255:17,326:17,333:17,356:17,384:25,413:17,436:17")]
[assembly: GoPositionMap("os/stat_test.go", "stat_test.cs", "ABkwpIKCgpSmgoKClJSCgqaCyoKCgpSkgoKClJSCpoKCpoK4gqamgoKClKSCgoKUgoKCgqaCgpSUgpSWkoKClIK6koKClIK6koKClIK4gsqmgsqmgriClJSmgoKCgqaCgoKUgqaCgoKUgriCgoKClKSCgoKmgoKCpoKU1IKClIKCgIKklIKAgqSCgpSCgIKkgoKmgoKUgoKAgqSUgoCCpIKClIKAgqSCgqiSgpSCgoKUgoKUlJSCgoKUgoKClILogoKUgsqCyoIACAiUpLaCgoKUgpSCgoKCAAkIgoKCgoKmgoKC", "", "", "", "61:17,97:17,219:17")]
[assembly: GoPositionMap("os/tempfile_test.go", "tempfile_test.cs", "ABcigpSCgoL4gpTKgoKCgpSCgoKCuAAKBIKUlIIACBiykoKCpIKClIKUgpQADgiClIKCpgAFEpSCgoKUlIKClJSyooIACRSSgvyilIKCggAMCIKUlIIACBiykoKCgpSClII=", "70-85:1;108-119:1;122-125:2;134-137:3;171-183:1", "", "", "95:29")]
[assembly: GoPositionMap("os/timeout_test.go", "timeout_test.cs", "ABkopoKUlIKClIKSgoKUgpSClAAPGAAHGJKUspKUgpKkgIK2ooCCpIKCgoKCgqaCgpSClLi6kpSykpSCkqSCkoKigpSClIKUgoKmtLSCgoK2uAAHGJKUspKUsqKCkqSAgqSCgoKCgqaCgpSClKbekpSykpSCkqSCkoKigIKkgIKkgIKkgoKCgsq0tIKCgrYAEzCiAAkSuKrCgsqCqJKUspKUgpKkgoKCgoKCgpSCgpSCpoKClIKUgoKCuIKCppS6kpSykpSCkqSCgoKCgoKUgoKCgoKCgqaUgqaCgpSClILKgriUgriClKaUupKCspKCzKSClIKykoKmlqSClIKykoKmuIKClAAIBoIAAhKCgoKmABQqgoKCgqaCkoKSpIKkgoKSgqKCgpSCgoKmtIKUxra0tKQACAySlIKCprKSlIKSpIKCooKCkoKAgqSAgqSUgpKCgoKCgqaCkoKCgoKCpoKCvKKUspKUgpKkgpSUgoKCkpSCgoKCgoKClKaUvKKUspKUgpKkgpSUgoKCkpSCgoKCgoKClKaU", "72-107:1;116-151:1;126-139:1.1;171-203:1;175-201:1.1;212-251:1;222-239:1.1;310-355:1;364-428:1;436-439:1;451-454:1;466-469:1;489-496:1;527-567:2;539-548:2.1;582-626:1;591-604:1.1;605-614:1.2;615-624:1.3;636-668:1;651-666:1.1;678-710:1;693-708:1.1", "", "", "40:17,89:25,91:25,145:25,147:25,151:25,218:33,220:33,265:25,267:25,271:25,384:25,386:25,444:25,446:25,620:29,622:29,631:29,701:25,703:25,770:25,772:25,777:29,819:25,821:25,826:29")]
[assembly: GoPositionMap("os/timeout_windows_test.go", "timeout_windows_test.cs", "AAsYgtiCgoI=", "16-21:1")]
// </GoSourcePositionMaps>

namespace go;

using static global::go.os_test_package;
using fs = go.io.fs_package;
using Δos = go.os_package;
using Δtesting = go.testing_package;
using ꓸꓸꓸany = variadic<any>;

[GoPackage("os_test")]
public static partial class os_test_package
{
    // C# nested types declared with no access modifier are always private, and the
    // Go type declarations in this package's converted sources are deliberately
    // bare so they read more like the original Go code. The real accessibility for
    // the types - public for a Go-exported name, internal otherwise - are defined
    // via declarations below.

    // <TypeAccessibility>
    internal partial struct TestAddExtendedPrefix_type {}
    internal partial struct TestCreateTempBadPattern_tests {}
    internal partial struct TestCreateTempPattern_tests {}
    internal partial struct TestFileKeepsCompletionNotificationModes_type {}
    internal partial struct TestFilePermissions_type {}
    internal partial struct TestFileRDWRFlags_type {}
    internal partial struct TestFile_tests {}
    internal partial struct TestMkdirTempBadPattern_tests {}
    internal partial struct TestMkdirTemp_tests {}
    internal partial struct TestNamedPipe_tests {}
    internal partial struct TestOpenFileFlags_tests {}
    [GoLocalName("readStep")] internal partial struct TestReadFileContents_readStep {}
    internal partial struct TestReadFileContents_tests {}
    internal partial struct TestReadlink_tests {}
    internal partial struct TestRenameCaseDifference_tests {}
    internal partial struct TestRootChtimes_type {}
    internal partial struct TestRootOpenFileFlags_tests {}
    internal partial struct TestRootSymlinkRelativity_type {}
    internal partial struct TestRootSymlinkToDirectory_type {}
    internal partial struct TestRootUseAfterClose_type {}
    [GoLocalName("test")] internal partial struct TestSeek_test {}
    internal partial struct TestSplitPath_type {}
    [GoValueClone("detail")] internal partial struct _REPARSE_DATA_BUFFER {}
    internal partial struct dirLinkTest {}
    internal partial struct expandTestsᴛ1 {}
    internal partial struct isExistTest {}
    internal partial struct isPermissionTest {}
    internal partial struct myErrorIs {}
    internal partial struct namePosition {}
    internal partial struct neverEnding {}
    internal partial struct nilFileMethodTestsᴛ1 {}
    internal partial struct pipeDeadlineTest {}
    internal partial struct randReader {}
    [GoValueClone("xerrs")] internal partial struct readTimeoutTestsᴛ1 {}
    internal partial struct reparseData {}
    internal partial struct rootConsistencyTest {}
    internal partial struct rootMultiTest {}
    internal partial struct rootTest {}
    internal partial struct sysDir {}
    internal partial struct testFileDesc {}
    internal partial struct testFileKind {}
    internal partial struct testFileRef {}
    internal partial struct testOpenError_type {}
    [GoLocalName("op")] internal partial struct testPreadPwrite_op {}
    internal partial struct testStatAndLstatParams {}
    [GoLocalName("result")] internal partial struct testVariousDeadlines_result {}
    internal partial struct zeroReader {}
    // </TypeAccessibility>

    // Go initializes an imported package before the importing package, for every import
    // form - not only the blank one. .NET would never load an assembly nothing has touched
    // yet, so each import that initializes anything is forced below: once per assembly, and
    // ahead of this package's own `init` functions, which this file being the first compile
    // item of the project guarantees.

    // <ImportInitializers>
    [GoInit] internal static void initᴛᴛimportꓸbufio() => builtin.initPackage(typeof(bufio_package));
    [GoInit] internal static void initᴛᴛimportꓸbytes() => builtin.initPackage(typeof(bytes_package));
    [GoInit] internal static void initᴛᴛimportꓸerrors() => builtin.initPackage(typeof(errors_package));
    [GoInit] internal static void initᴛᴛimportꓸflag() => builtin.initPackage(typeof(flag_package));
    [GoInit] internal static void initᴛᴛimportꓸfmt() => builtin.initPackage(typeof(fmt_package));
    [GoInit] internal static void initᴛᴛimportꓸinternalꓸgodebug() => builtin.initPackage(typeof(@internal.godebug_package));
    [GoInit] internal static void initᴛᴛimportꓸinternalꓸpoll() => builtin.initPackage(typeof(@internal.poll_package));
    [GoInit] internal static void initᴛᴛimportꓸinternalꓸstrconv() => builtin.initPackage(typeof(@internal.strconv_package));
    [GoInit] internal static void initᴛᴛimportꓸinternalꓸsyscallꓸwindows() => builtin.initPackage(typeof(@internal.syscall.windows_package));
    [GoInit] internal static void initᴛᴛimportꓸinternalꓸsyscallꓸwindowsꓸregistry() => builtin.initPackage(typeof(@internal.syscall.windows.registry_package));
    [GoInit] internal static void initᴛᴛimportꓸinternalꓸtestenv() => builtin.initPackage(typeof(@internal.testenv_package));
    [GoInit] internal static void initᴛᴛimportꓸio() => builtin.initPackage(typeof(io_package));
    [GoInit] internal static void initᴛᴛimportꓸioꓸfs() => builtin.initPackage(typeof(go.io.fs_package));
    [GoInit] internal static void initᴛᴛimportꓸiter() => builtin.initPackage(typeof(iter_package));
    [GoInit] internal static void initᴛᴛimportꓸlog() => builtin.initPackage(typeof(log_package));
    [GoInit] internal static void initᴛᴛimportꓸmathꓸrand() => builtin.initPackage(typeof(math.rand_package));
    [GoInit] internal static void initᴛᴛimportꓸmathꓸrandꓸv2() => builtin.initPackage(typeof(math.rand.v2.rand_package));
    [GoInit] internal static void initᴛᴛimportꓸnet() => builtin.initPackage(typeof(net_package));
    [GoInit] internal static void initᴛᴛimportꓸos() => builtin.initPackage(typeof(os_package));
    [GoInit] internal static void initᴛᴛimportꓸosꓸexec() => builtin.initPackage(typeof(go.os.exec_package));
    [GoInit] internal static void initᴛᴛimportꓸosꓸsignal() => builtin.initPackage(typeof(go.os.signal_package));
    [GoInit] internal static void initᴛᴛimportꓸpath() => builtin.initPackage(typeof(path_package));
    [GoInit] internal static void initᴛᴛimportꓸpathꓸfilepath() => builtin.initPackage(typeof(go.path.filepath_package));
    [GoInit] internal static void initᴛᴛimportꓸregexp() => builtin.initPackage(typeof(regexp_package));
    [GoInit] internal static void initᴛᴛimportꓸruntime() => builtin.initPackage(typeof(runtime_package));
    [GoInit] internal static void initᴛᴛimportꓸruntimeꓸdebug() => builtin.initPackage(typeof(go.runtime.debug_package));
    [GoInit] internal static void initᴛᴛimportꓸslices() => builtin.initPackage(typeof(slices_package));
    [GoInit] internal static void initᴛᴛimportꓸstrconv() => builtin.initPackage(typeof(strconv_package));
    [GoInit] internal static void initᴛᴛimportꓸstrings() => builtin.initPackage(typeof(strings_package));
    [GoInit] internal static void initᴛᴛimportꓸsync() => builtin.initPackage(typeof(sync_package));
    [GoInit] internal static void initᴛᴛimportꓸsyncꓸatomic() => builtin.initPackage(typeof(go.sync.atomic_package));
    [GoInit] internal static void initᴛᴛimportꓸsyscall() => builtin.initPackage(typeof(syscall_package));
    [GoInit] internal static void initᴛᴛimportꓸtesting() => builtin.initPackage(typeof(testing_package));
    [GoInit] internal static void initᴛᴛimportꓸtestingꓸfstest() => builtin.initPackage(typeof(go.testing.fstest_package));
    [GoInit] internal static void initᴛᴛimportꓸtime() => builtin.initPackage(typeof(time_package));
    [GoInit] internal static void initᴛᴛimportꓸvendorꓸgolang_orgꓸxꓸnetꓸnettest() => builtin.initPackage(typeof(vendor.golang.org.x.net.nettest_package));
    // </ImportInitializers>
    // Go runs every `init` in the package under test - the production files' included -
    // before the first test. The production package is a REFERENCED assembly here, whose
    // module constructor .NET would not run until something in it is touched, so that
    // initialization is forced before anything else in this test module runs.
    [GoInit] internal static void initᴛᴛproduction() {
        builtin.initPackage(typeof(global::go.os_package));
    }
}

// A Go method is an extension method on its receiver type. The methods of one type are
// in a class of their own beside the package class, so that a method and a package-level
// type, constant or variable can share a name as they do in Go. Each class is declared
// below with the type it holds the methods of; its blocks are in the converted sources,
// in Go's declaration order.

// <MethodHolders>
[GoMethodHost(typeof(os_test_package.myErrorIs)), global::System.ComponentModel.EditorBrowsable(global::System.ComponentModel.EditorBrowsableState.Never)] public static partial class os_testᴛmyErrorIs;
[GoMethodHost(typeof(os_test_package.neverEnding)), global::System.ComponentModel.EditorBrowsable(global::System.ComponentModel.EditorBrowsableState.Never)] public static partial class os_testᴛneverEnding;
[GoMethodHost(typeof(os_test_package.randReader)), global::System.ComponentModel.EditorBrowsable(global::System.ComponentModel.EditorBrowsableState.Never)] public static partial class os_testᴛrandReader;
[GoMethodHost(typeof(os_test_package.reparseData)), global::System.ComponentModel.EditorBrowsable(global::System.ComponentModel.EditorBrowsableState.Never)] public static partial class os_testᴛreparseData;
[GoMethodHost(typeof(os_test_package.rootConsistencyTest)), global::System.ComponentModel.EditorBrowsable(global::System.ComponentModel.EditorBrowsableState.Never)] public static partial class os_testᴛrootConsistencyTest;
[GoMethodHost(typeof(os_test_package.rootMultiTest)), global::System.ComponentModel.EditorBrowsable(global::System.ComponentModel.EditorBrowsableState.Never)] public static partial class os_testᴛrootMultiTest;
[GoMethodHost(typeof(os_test_package.rootTest)), global::System.ComponentModel.EditorBrowsable(global::System.ComponentModel.EditorBrowsableState.Never)] public static partial class os_testᴛrootTest;
[GoMethodHost(typeof(os_test_package.testFileDesc)), global::System.ComponentModel.EditorBrowsable(global::System.ComponentModel.EditorBrowsableState.Never)] public static partial class os_testᴛtestFileDesc;
[GoMethodHost(typeof(os_test_package.testFileKind)), global::System.ComponentModel.EditorBrowsable(global::System.ComponentModel.EditorBrowsableState.Never)] public static partial class os_testᴛtestFileKind;
[GoMethodHost(typeof(os_test_package.testFileRef)), global::System.ComponentModel.EditorBrowsable(global::System.ComponentModel.EditorBrowsableState.Never)] public static partial class os_testᴛtestFileRef;
[GoMethodHost(typeof(os_test_package.zeroReader)), global::System.ComponentModel.EditorBrowsable(global::System.ComponentModel.EditorBrowsableState.Never)] public static partial class os_testᴛzeroReader;
// </MethodHolders>

// A Go method's body sits in its package class beside its type, named with a trailing U+2054 (`String⁔`),
// which no Go identifier can spell. The Go-named extension method its holder declares is a one-line
// forwarder to that body: every call, interface and method set reads the forwarder, and the runtime names
// the body's frame as the Go method.
// <MethodForwarders>
partial class os_testᴛmyErrorIs {
    [global::System.Runtime.CompilerServices.MethodImpl(global::System.Runtime.CompilerServices.MethodImplOptions.AggressiveInlining), global::System.Diagnostics.StackTraceHidden, global::System.Diagnostics.DebuggerStepThrough] internal static bool Is(this myErrorIs e, error target) => os_test_package.Is⁔(e, target);
}
partial class os_testᴛneverEnding {
    [global::System.Runtime.CompilerServices.MethodImpl(global::System.Runtime.CompilerServices.MethodImplOptions.AggressiveInlining), global::System.Diagnostics.StackTraceHidden, global::System.Diagnostics.DebuggerStepThrough] internal static (nint, error) Read(this neverEnding b, slice<byte> p) => os_test_package.Read⁔(b, p);
}
partial class os_testᴛrandReader {
    [global::System.Runtime.CompilerServices.MethodImpl(global::System.Runtime.CompilerServices.MethodImplOptions.AggressiveInlining), global::System.Diagnostics.StackTraceHidden, global::System.Diagnostics.DebuggerStepThrough] internal static (nint, error) Read(this ref randReader r, slice<byte> p) => os_test_package.Read⁔(ref r, p);
}
partial class os_testᴛreparseData {
    [global::System.Runtime.CompilerServices.MethodImpl(global::System.Runtime.CompilerServices.MethodImplOptions.AggressiveInlining), global::System.Diagnostics.StackTraceHidden, global::System.Diagnostics.DebuggerStepThrough] internal static uint16 /*offset*/ addUTF16s(this ref reparseData rd, slice<uint16> s) => os_test_package.addUTF16s⁔(ref rd, s);
    [global::System.Runtime.CompilerServices.MethodImpl(global::System.Runtime.CompilerServices.MethodImplOptions.AggressiveInlining), global::System.Diagnostics.StackTraceHidden, global::System.Diagnostics.DebuggerStepThrough] internal static (uint16 offset, uint16 length) addString(this ref reparseData rd, @string s) => os_test_package.addString⁔(ref rd, s);
    [global::System.Runtime.CompilerServices.MethodImpl(global::System.Runtime.CompilerServices.MethodImplOptions.AggressiveInlining), global::System.Diagnostics.StackTraceHidden, global::System.Diagnostics.DebuggerStepThrough] internal static void addSubstituteName(this ref reparseData rd, @string name) => os_test_package.addSubstituteName⁔(ref rd, name);
    [global::System.Runtime.CompilerServices.MethodImpl(global::System.Runtime.CompilerServices.MethodImplOptions.AggressiveInlining), global::System.Diagnostics.StackTraceHidden, global::System.Diagnostics.DebuggerStepThrough] internal static void addPrintName(this ref reparseData rd, @string name) => os_test_package.addPrintName⁔(ref rd, name);
    [global::System.Runtime.CompilerServices.MethodImpl(global::System.Runtime.CompilerServices.MethodImplOptions.AggressiveInlining), global::System.Diagnostics.StackTraceHidden, global::System.Diagnostics.DebuggerStepThrough] internal static (uint16 offset, uint16 length) addStringNoNUL(this ref reparseData rd, @string s) => os_test_package.addStringNoNUL⁔(ref rd, s);
    [global::System.Runtime.CompilerServices.MethodImpl(global::System.Runtime.CompilerServices.MethodImplOptions.AggressiveInlining), global::System.Diagnostics.StackTraceHidden, global::System.Diagnostics.DebuggerStepThrough] internal static void addSubstituteNameNoNUL(this ref reparseData rd, @string name) => os_test_package.addSubstituteNameNoNUL⁔(ref rd, name);
    [global::System.Runtime.CompilerServices.MethodImpl(global::System.Runtime.CompilerServices.MethodImplOptions.AggressiveInlining), global::System.Diagnostics.StackTraceHidden, global::System.Diagnostics.DebuggerStepThrough] internal static void addPrintNameNoNUL(this ref reparseData rd, @string name) => os_test_package.addPrintNameNoNUL⁔(ref rd, name);
    [global::System.Runtime.CompilerServices.MethodImpl(global::System.Runtime.CompilerServices.MethodImplOptions.AggressiveInlining), global::System.Diagnostics.StackTraceHidden, global::System.Diagnostics.DebuggerStepThrough] internal static uint16 pathBuffeLen(this ref reparseData rd) => os_test_package.pathBuffeLen⁔(ref rd);
}
partial class os_testᴛrootConsistencyTest {
    [global::System.Runtime.CompilerServices.MethodImpl(global::System.Runtime.CompilerServices.MethodImplOptions.AggressiveInlining), global::System.Diagnostics.StackTraceHidden, global::System.Diagnostics.DebuggerStepThrough] internal static void run(this rootConsistencyTest test, ж<Δtesting.T> Ꮡt, Func<ж<Δtesting.T>, @string, ж<Δos.Root>, (@string, error)> f) => os_test_package.run⁔(test, Ꮡt, f);
}
partial class os_testᴛrootMultiTest {
    [global::System.Runtime.CompilerServices.MethodImpl(global::System.Runtime.CompilerServices.MethodImplOptions.AggressiveInlining), global::System.Diagnostics.StackTraceHidden, global::System.Diagnostics.DebuggerStepThrough] internal static void setOp(this ref rootMultiTest test, @string format, params ꓸꓸꓸany aʗp) => os_test_package.setOp⁔(ref test, format, aʗp);
    [global::System.Runtime.CompilerServices.MethodImpl(global::System.Runtime.CompilerServices.MethodImplOptions.NoInlining), global::System.Diagnostics.StackTraceHidden, global::System.Diagnostics.DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] internal static void errorf(this ref rootMultiTest test, ж<Δtesting.T> Ꮡt, @string format, params ꓸꓸꓸany argsʗp) => os_test_package.errorf⁔(ref test, Ꮡt, format, argsʗp);
    [global::System.Runtime.CompilerServices.MethodImpl(global::System.Runtime.CompilerServices.MethodImplOptions.AggressiveInlining), global::System.Diagnostics.StackTraceHidden, global::System.Diagnostics.DebuggerStepThrough] internal static void wantError(this ref rootMultiTest test, ж<Δtesting.T> Ꮡt, error got, error want) => os_test_package.wantError⁔(ref test, Ꮡt, got, want);
    [global::System.Runtime.CompilerServices.MethodImpl(global::System.Runtime.CompilerServices.MethodImplOptions.AggressiveInlining), global::System.Diagnostics.StackTraceHidden, global::System.Diagnostics.DebuggerStepThrough] internal static @string describeFile(this ref rootMultiTest test, ж<Δtesting.T> Ꮡt, ж<Δos.File> Ꮡf) => os_test_package.describeFile⁔(ref test, Ꮡt, Ꮡf);
}
partial class os_testᴛrootTest {
    [global::System.Runtime.CompilerServices.MethodImpl(global::System.Runtime.CompilerServices.MethodImplOptions.AggressiveInlining), global::System.Diagnostics.StackTraceHidden, global::System.Diagnostics.DebuggerStepThrough] internal static void run(this ж<rootTest> Ꮡtest, ж<Δtesting.T> Ꮡt, Action<ж<Δtesting.T>, @string, ж<Δos.Root>> f) => os_test_package.run⁔(Ꮡtest, Ꮡt, f);
}
partial class os_testᴛtestFileDesc {
    [global::System.Runtime.CompilerServices.MethodImpl(global::System.Runtime.CompilerServices.MethodImplOptions.AggressiveInlining), global::System.Diagnostics.StackTraceHidden, global::System.Diagnostics.DebuggerStepThrough] internal static @string String(this testFileDesc desc) => os_test_package.String⁔(desc);
    [global::System.Runtime.CompilerServices.MethodImpl(global::System.Runtime.CompilerServices.MethodImplOptions.AggressiveInlining), global::System.Diagnostics.StackTraceHidden, global::System.Diagnostics.DebuggerStepThrough] internal static bool escapes(this testFileDesc desc) => os_test_package.escapes⁔(desc);
    [global::System.Runtime.CompilerServices.MethodImpl(global::System.Runtime.CompilerServices.MethodImplOptions.AggressiveInlining), global::System.Diagnostics.StackTraceHidden, global::System.Diagnostics.DebuggerStepThrough] internal static bool lescapes(this testFileDesc desc) => os_test_package.lescapes⁔(desc);
    [global::System.Runtime.CompilerServices.MethodImpl(global::System.Runtime.CompilerServices.MethodImplOptions.AggressiveInlining), global::System.Diagnostics.StackTraceHidden, global::System.Diagnostics.DebuggerStepThrough] internal static testFileKind finalKind(this testFileDesc desc) => os_test_package.finalKind⁔(desc);
    [global::System.Runtime.CompilerServices.MethodImpl(global::System.Runtime.CompilerServices.MethodImplOptions.AggressiveInlining), global::System.Diagnostics.StackTraceHidden, global::System.Diagnostics.DebuggerStepThrough] internal static testFileKind lfinalKind(this testFileDesc desc) => os_test_package.lfinalKind⁔(desc);
    [global::System.Runtime.CompilerServices.MethodImpl(global::System.Runtime.CompilerServices.MethodImplOptions.AggressiveInlining), global::System.Diagnostics.StackTraceHidden, global::System.Diagnostics.DebuggerStepThrough] internal static bool isError(this testFileDesc desc) => os_test_package.isError⁔(desc);
    [global::System.Runtime.CompilerServices.MethodImpl(global::System.Runtime.CompilerServices.MethodImplOptions.AggressiveInlining), global::System.Diagnostics.StackTraceHidden, global::System.Diagnostics.DebuggerStepThrough] internal static bool isSymlinkToDir(this testFileDesc desc) => os_test_package.isSymlinkToDir⁔(desc);
    [global::System.Runtime.CompilerServices.MethodImpl(global::System.Runtime.CompilerServices.MethodImplOptions.AggressiveInlining), global::System.Diagnostics.StackTraceHidden, global::System.Diagnostics.DebuggerStepThrough] internal static bool anySlashSuffix(this testFileDesc desc) => os_test_package.anySlashSuffix⁔(desc);
    [global::System.Runtime.CompilerServices.MethodImpl(global::System.Runtime.CompilerServices.MethodImplOptions.AggressiveInlining), global::System.Diagnostics.StackTraceHidden, global::System.Diagnostics.DebuggerStepThrough] internal static bool slashSuffix(this testFileDesc desc) => os_test_package.slashSuffix⁔(desc);
    [global::System.Runtime.CompilerServices.MethodImpl(global::System.Runtime.CompilerServices.MethodImplOptions.AggressiveInlining), global::System.Diagnostics.StackTraceHidden, global::System.Diagnostics.DebuggerStepThrough] internal static fs.FileInfo /*fi*/ create(this testFileDesc desc, ж<Δtesting.T> Ꮡt, @string dir, @string @base, @string token) => os_test_package.create⁔(desc, Ꮡt, dir, @base, token);
}
partial class os_testᴛtestFileKind {
    [global::System.Runtime.CompilerServices.MethodImpl(global::System.Runtime.CompilerServices.MethodImplOptions.AggressiveInlining), global::System.Diagnostics.StackTraceHidden, global::System.Diagnostics.DebuggerStepThrough] internal static @string String(this testFileKind kind) => os_test_package.String⁔(kind);
    [global::System.Runtime.CompilerServices.MethodImpl(global::System.Runtime.CompilerServices.MethodImplOptions.AggressiveInlining), global::System.Diagnostics.StackTraceHidden, global::System.Diagnostics.DebuggerStepThrough] internal static bool isLink(this testFileKind kind) => os_test_package.isLink⁔(kind);
}
partial class os_testᴛtestFileRef {
    [global::System.Runtime.CompilerServices.MethodImpl(global::System.Runtime.CompilerServices.MethodImplOptions.AggressiveInlining), global::System.Diagnostics.StackTraceHidden, global::System.Diagnostics.DebuggerStepThrough] internal static @string path(this testFileRef @ref, @string dir, @string @base) => os_test_package.path⁔(@ref, dir, @base);
    [global::System.Runtime.CompilerServices.MethodImpl(global::System.Runtime.CompilerServices.MethodImplOptions.AggressiveInlining), global::System.Diagnostics.StackTraceHidden, global::System.Diagnostics.DebuggerStepThrough] internal static bool hasSlashSuffix(this testFileRef @ref) => os_test_package.hasSlashSuffix⁔(@ref);
}
partial class os_testᴛzeroReader {
    [global::System.Runtime.CompilerServices.MethodImpl(global::System.Runtime.CompilerServices.MethodImplOptions.AggressiveInlining), global::System.Diagnostics.StackTraceHidden, global::System.Diagnostics.DebuggerStepThrough] internal static (nint, error) Read(this zeroReader r, slice<byte> p) => os_test_package.Read⁔(r, p);
}
// </MethodForwarders>
