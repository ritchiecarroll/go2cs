// go2cs metadata anchor for a production-reference test project: the test assembly
// REFERENCES the colocated production project instead of
// recompiling its sources, so the production assembly is the single identity for the
// production types and no production class partial may be declared here. The first —
// and only — class is the test metadata class the go2cs-gen generators anchor
// generated adapters and partials to.
global using static global::go.time_package;
global using static global::go.time_internal_test_package;

// <ImportedTypeAliases>
using Δtime = go.time_package;
// </ImportedTypeAliases>

using go;
using static global::go.time_test_package;
using System.ComponentModel;
using System.Diagnostics;
using System.Runtime.CompilerServices;

// <ExportedTypeAliases>
[assembly: GoDynamicTypeLift("7374727563747b4e616d6520737472696e673b20546573742066756e632874696d652e74657374696e6754297d", "InternalTestsᴛ1")]
[assembly: GoDynamicTypeLift("7374727563747b6279746573205b5d627974653b2077616e7420737472696e677d", "invalidEncodingTestsᴛ1")]
[assembly: GoDynamicTypeLift("7374727563747b636f756e7420696e743b206465736320737472696e673b20666e2066756e6328297d", "mallocTestᴛ1")]
[assembly: GoDynamicTypeLift("7374727563747b642074696d652e4475726174696f6e3b206d2074696d652e4475726174696f6e3b2077616e742074696d652e4475726174696f6e7d", "durationTruncateTestsᴛ1")]
[assembly: GoDynamicTypeLift("7374727563747b642074696d652e4475726174696f6e3b2077616e7420666c6f617436347d", "secDurationTestsᴛ1")]
[assembly: GoDynamicTypeLift("7374727563747b642074696d652e4475726174696f6e3b2077616e7420696e7436347d", "nsDurationTestsᴛ1")]
[assembly: GoDynamicTypeLift("7374727563747b642074696d652e4475726174696f6e3b2077616e742074696d652e4475726174696f6e7d", "durationAbsTestsᴛ1")]
[assembly: GoDynamicTypeLift("7374727563747b6461746520737472696e673b206f6b20626f6f6c7d", "dayOutOfRangeTestsᴛ1")]
[assembly: GoDynamicTypeLift("7374727563747b696e20737472696e673b2065787065637420737472696e677d", "parseDurationErrorTestsᴛ1")]
[assembly: GoDynamicTypeLift("7374727563747b696e20737472696e673b2077616e742074696d652e4475726174696f6e7d", "parseDurationTestsᴛ1")]
[assembly: GoDynamicTypeLift("7374727563747b696e2074696d652e54696d653b2077616e7420737472696e677d", "goStringTestsᴛ1")]
[assembly: GoDynamicTypeLift("7374727563747b6d6f6e6f20696e7436343b2077616e7420737472696e677d", "monotonicStringTestsᴛ1")]
[assembly: GoDynamicTypeLift("7374727563747b6e616d6520737472696e673b20662066756e632874312074696d652e54696d652c2074322074696d652e54696d652920626f6f6c7d", "defaultLocTestsᴛ1")]
[assembly: GoDynamicTypeLift("7374727563747b73747220737472696e673b20642074696d652e4475726174696f6e7d", "durationTestsᴛ1")]
[assembly: GoDynamicTypeLift("7374727563747b73756d20666c6f617436343b206d61782074696d652e4475726174696f6e3b20636f756e7420696e7436343b205f205b355d696e7436347d", "BenchmarkParallelTimerLatency_type")]
[assembly: GoDynamicTypeLift("7374727563747b742074696d652e54696d653b20642074696d652e4475726174696f6e7d", "truncateRoundTestsᴛ1")]
[assembly: GoDynamicTypeLift("7374727563747b742074696d652e54696d653b20752074696d652e54696d653b20642074696d652e4475726174696f6e7d", "subTestsᴛ1")]
[assembly: GoDynamicTypeLift("7374727563747b74696d652074696d652e54696d653b206a736f6e20737472696e677d", "jsonTestsᴛ1")]
[assembly: GoDynamicTypeLift("7374727563747b74696d652074696d652e54696d653b2077616e7420737472696e677d", "notEncodableTimesᴛ1")]
[assembly: GoDynamicTypeLift("7374727563747b76616c756520737472696e673b206f6b20626f6f6c7d", "monthOutOfRangeTestsᴛ1")]
[assembly: GoDynamicTypeLift("7374727563747b76616c756520737472696e673b2077616e7420696e747d", "longFractionalDigitsTestsᴛ1")]
[assembly: GoDynamicTypeLift("7374727563747b7965617220696e743b206d6f6e746820696e743b2064617920696e743b20686f757220696e743b206d696e20696e743b2073656320696e743b206e73656320696e743b207a202a74696d652e4c6f636174696f6e3b20756e697820696e7436347d", "dateTestsᴛ1")]
[assembly: GoDynamicTypeLift("7374727563747b7965617220696e743b206d6f6e746820696e743b20646920696e747d", "daysInTestsᴛ1")]
[assembly: GoDynamicTypeLift("7374727563747b796561727320696e743b206d6f6e74687320696e743b206461797320696e747d", "addDateTestsᴛ1")]
[assembly: GoDynamicTypeLift("7374727563747b7a6f6e654e616d6520737472696e673b2066696c654e616d6520737472696e673b20646174652066756e63282a74696d652e4c6f636174696f6e292074696d652e54696d653b2077616e744e616d6520737472696e673b2077616e744f666673657420696e747d", "slimTestsᴛ1")]
// </ExportedTypeAliases>

// <InterfaceImplementations>
[assembly: GoImplement<bytes_package.Buffer, io_package.Reader>(Pointer = true)]
[assembly: GoImplement<bytes_package.Buffer, io_package.Writer>(Pointer = true)]
[assembly: GoImplement<testing_package.T, global::go.time_internal_test_package.testingT>(Pointer = true)]
[assembly: GoImplement<testing_package.T, testing_package.TB>(Pointer = true)]
[assembly: GoImplement<tickerTimer, timer>(Pointer = true)]
[assembly: GoImplement<time_package.Timer, timer>(Pointer = true)]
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
[assembly: GoFieldAccess(typeof(TimeTest))]
[assembly: GoFieldAccess(typeof(global::go.time_package.Location))]
[assembly: GoFieldAccess(typeof(go.testing.quick_package.Config))]
[assembly: GoFieldAccess(typeof(parsedTime))]
[assembly: GoFieldAccess(typeof(tickerTimer))]
[assembly: GoFieldAccess(typeof(time_package.ParseError))]
[assembly: GoFieldAccess(typeof(time_package.Ticker))]
[assembly: GoFieldAccess(typeof(time_package.Timer))]

// The go statements whose goroutine the converter proved cannot recurse, by the file, line and column of
// their goǃ call: go2cs-gen starts each on golib's bounded stack reservation rather than the Go-scale default.
[assembly: GoBoundedGoroutine("example_test.cs", 244, 5, 0)]
[assembly: GoBoundedGoroutine("sleep_test.cs", 144, 9, 3)]
[assembly: GoBoundedGoroutine("sleep_test.cs", 177, 5, 4)]
[assembly: GoBoundedGoroutine("sleep_test.cs", 185, 5, 5)]
[assembly: GoBoundedGoroutine("sleep_test.cs", 339, 17, 7)]
[assembly: GoBoundedGoroutine("sleep_test.cs", 512, 9, 8)]
[assembly: GoBoundedGoroutine("sleep_test.cs", 647, 5, 11)]
[assembly: GoBoundedGoroutine("sleep_test.cs", 1024, 9, 14)]
[assembly: GoBoundedGoroutine("sleep_test.cs", 1171, 25, 15)]
[assembly: GoBoundedGoroutine("sleep_test.cs", 1220, 9, 16)]
[assembly: GoBoundedGoroutine("tick_test.cs", 186, 9, 0)]
[assembly: GoBoundedGoroutine("tick_test.cs", 216, 5, 1)]
[assembly: GoBoundedGoroutine("tick_test.cs", 634, 5, 2)]
[assembly: GoBoundedGoroutine("tick_test.cs", 671, 5, 3)]
[assembly: GoBoundedGoroutine("tick_test.cs", 686, 5, 4)]
[assembly: GoBoundedGoroutine("tick_test.cs", 736, 9, 5)]
[assembly: GoBoundedGoroutine("time_test.cs", 2007, 9, 1)]
[assembly: GoBoundedGoroutine("time_test.cs", 2026, 9, 2)]
[assembly: GoBoundedGoroutine("time_test.cs", 2033, 9, 3)]

// Go source positions are recorded here, one `GoPositionMap` attribute per converted
// source file in this compilation, so that `runtime.Caller` and the tracebacks built on it
// can name the GO file and line a frame was converted from rather than the emitted C# one.
// Each record carries the Go file's identity and an encoded C#-line to Go-line table
// TOGETHER: a frame either has a record and reports a position that exists in the Go tree,
// or has none - golib, the BCL and hand-written conversions - and reports its own C# position.

// <GoSourcePositionMaps>
[assembly: GoPositionMap("time/example_test.go", "example_test.cs", "AAwalIKCgoKmgoKCpgAKFoIADBqCgtyCgoKmAAoWggAMGoKCgpSUgoKCggAIEoKCgoKmgoKCuIKCgpSCgpSCggAHEIKCuIKCyoKCyoKCuIKCyoKC3MSCtLTIgqaUgoKC6IKCgriCgviCgpKCkoKUgrSCpAAgCpSSgqaCgrimppSUABQqgoKCgpS4poLK3IKCuNymACIolJKCuJKCgoKUuNympsoADxaCgoKCgoKCggAXEs6igpqyggAHEIKCgoKCABkUgpaSgpaSgu6CgoKC7oKCgoLugoKCgu6UgoKUgoIACRSCggAKFoIAEhqCggAJFIKmggAPGIKCgqaC+JSC7oK4gtyCgoKCgpSCgoKCAA0UgoKCgoKUgoKmgoKUgoKCggAJFIKClIKUgu6CgpSClILugoKUgoIABxCCgpTcgoK4gpSClILugoKUgpSC7oKClILcgpSCgoKmgoKCpoKCAAcQgoKUgtyClJSCgqYACQqCgoI=", "227-230:1;286-293:1;354-361:1")]
[assembly: GoPositionMap("time/format_test.go", "format_test.cs", "ABMkAAgSAAkUuIKCgoKClJSmgoKUpriCgoIACRQACAyCgoKCggAKCoIAHkaCgoKCAAoWACFElIKCgoIACAoADCCUgoLMkoKCgoK4ggANHIKCgoKmlJSCAA4eAFu4AYKygoKUAAkMACFCgoKC2ILGtAAPHgAKBIKCppSCgqbugoKClIK4goLcgoKUgoKUgoL4goKkgoKUlAAHEpKygoKUyrSCpIKkgqSCpIKkgraCgpSCpIKClIIACAiCgoKClJSCgoKUgqKUlJKmgIKkgIIAChQAIUSCgoKCgoIAChYANWyCgoKCgoIACAqCgoKCgpSCgriCgoKCgpSCguiCgoKUgpSCgpSCuIKCgpSClIKClIIACQyigoKUgoKC+IKCgpSCgoIACRQACxiUgoKClIKCAAgKgoKCgoLMkoKCgoKUgIKkgpSAggAMCpLOgoKCgoKCggAICgAJEoKCgpSCxrTckoKCgoKCgoIACAySAAgWgoIACA6SAAcUgoKCAAgKABc4koKCgoKClILcogAIDoKCgoK4goKUtLSklIKCgqaCgoLKooKUgpSClIKmlIKCgqaUgoKUtNqCgpS0tNqktA==", "37-51:1;53-58:2;553-569:1;570-570:2;1011-1034:1;1051-1092:1;1053-1057:1.1;1073-1073:1.2", "", "79=Date/1/3/1,FixedZone/1/2/2,Date/2/3/2,FixedZone/2/2/3,Date/3/3/3;200=Date/1/4/4,Date/2/4/6,FixedZone/1/2/8,Date/3/4/8,FixedZone/2/2/11,Date/4/4/11")]
[assembly: GoPositionMap("time/linkname_test.go", "linkname_test.cs", "AAwcxtbUgoKGooKmgoKmgoI=")]
[assembly: GoPositionMap("time/mono_test.go", "mono_test.cs", "ADsagpKCppKCuIKCgoKCgoKUlIKCgoKUgoKCgoKCgpSCgoKCgoKCpoKClIKClIKmgoKUgqaCgpSCpoKCgoKClIKClIKUgpSClICSpICSyIKClIKUgpSCgpSCgpSCgqaCgoKmgoKClIKClIKClIKClIKCgqaCgoKUgoKClIKCgpSCgoKmgoKUgoKUgoKmgoKCgqaCgoKmgoKClIKCgqaCgoKCgpSClIKUgpSAkqSAkgAICAAKHIKClIKCgoKCgg==", "14-18:1;19-23:2;140-150:1;141-145:1.1;163-188:2;164-168:2.1")]
[assembly: GoPositionMap("time/sleep_test.go", "sleep_test.cs", "ABoywoKQooIAChzigpSCpKSCuIKCgoKUgoKCgoK+soKCgpKCgoKUuIKmgoKCgrimgoKUgqaCgoKCuKaCgoKCkoKClJSCgqYADBqUvIKSgpSClJKUpoCSgpSmooKCgpKCgoKUgpSUgoKUgoLKgoKCgoKCkoKClKaCyoKCggAKCoKCgoK4goKC3IKCgoKCgoKUyoKCgoKCgqaC3IKCgoKClKaCgoKClMqCgoKCgoKCgoKmyoKCgoKCgpSCuIKCgoKClIKClIKCgoKUgriCgpSCuAAIDoKCgriCkoKCkJKCgoKUgoKUgrSCtILWgoK4goKmpoKmgoKUgviGooKCgoKmgrjugqbYlIKClIKCgoKClIKCppKCgoKmpoKClIKCgoKUgqamyoKCkoKUlIKCgoKUggALBIKCgoKUgqTGgtamgpSm7oKCgoKClIKClAADEMKUgqamtPqCgvgACAyigraUgrqSgoKUpuaigoKClJSCgoKClIKCgoLWkoKUgpSCgpKC+oKCpoKCgoKC/qKCpoKCgoKCgoKUpoKSgrSCgsbIgpTKspSCgpSCgpSCgpSUtsiCxoLGgtqCgtqCxoKCgoLagtqCpoKssoKCAAgKgpSCgpS4goKCgoKigoKCgoK0psamyJSCqqKCpoKCgoKCkoKCAAkKlKqigqaCgoKCgpKCgviUlAASDNKCgriCAAMSAAcQlJSCgoKCgoKSgqKCgpSCkoKUgqa4priUgoKCgoKClIKCqqKCgqaUgoKCgpQAAxKUlIKCkoKCgpKUgoKCgpSCkoKUgpSClJSCgoKCgpSClIKCAAYSooKCgoKCgsqCpqaCgriCkoKCgoKSlIKCgg==", "27-27:1;59-62:1;79-87:1;95-103:1;114-122:1;127-132:2;161-167:1;168-172:2;174-174:3;185-192:1;208-224:1;213-220:1.1;228-232:1;236-242:1;237-241:1.1;243-249:2;244-248:2.1;253-263:1;267-279:1;283-291:1;284-290:1.1;292-300:2;293-299:2.1;304-317:1;310-313:1.1;356-358:1;359-361:2;372-376:1;379-379:2;382-382:3;421-423:1;424-426:2;425-425:2.1;494-500:1;495-497:1.1;512-517:1;581-586:1;609-617:1;653-655:1;656-658:2;659-665:3;661-664:3.1;801-803:1;810-816:1;823-844:2;862-870:1;887-896:1;941-956:1;992-1053:1;995-1051:1.1;1016-1034:1.1.1;1064-1073:1;1085-1099:1;1090-1090:1.1", "", "", "802:21", "690:49,693:9")]
[assembly: GoPositionMap("time/tick_test.go", "tick_test.cs", "ABUeogAHEIKm3IKmgoKCuAAHFJKCgoKUgoKUgoKCgoKCkqaUpoKkggAIDIKCpqaCqJKCgqiSlIKClIKCgrqkgrqSgoKmgpaSgoKmgoLUgoKUgqaCgpaSgoKCgoKUggAHEIKQtoKUlILCgoKCgoKCgoKUxLSClLTKgoKCpILEgsa0yIKCgoKClLiCgoKClLiCgoKCgpQAEgiCgqaCgoKCgoKCgoKClIKmgoKCgqaCgpSCgoKCyoCSgJKAkoCSgJKAAAkGgoKCgoKClIKCABEkgoKCgqaCgoKCpoKCmgAKFJKCpMbukqa4ggALGKaSgqbmkoKmxIKCptaUkoKCgpSUgoKUgoKCpriCpoKUlIKCtqaCgoKCgriCgriCgoKCyoKCgpSCgqb4goKCgqTYuIKmgoKSgpSCpoKCpoK4gpSmgoKmgoKCgoKCorTWlKK01pSCgoKCgoKCgoKmAAgKAAgKpoKCgpK01qaCgoK4goKCgIKklIKCgIKkgoKCgpSUgIKkuLiCgqaC3IKCgoKCgpSUpoKUgoKCgoKClJQ=", "39-43:1;134-138:1;144-148:1;169-172:1;184-184:2;193-216:3;221-221:4;238-244:1;248-254:1;258-265:1;273-307:1;275-306:1.1;309-309:2;310-310:3;311-311:4;312-312:5;313-313:6;314-314:7;319-329:1;321-324:1.1;325-328:1.2;376-385:1;390-413:2;414-421:3;422-438:4;439-458:5;507-514:6;516-527:7;536-539:8;571-578:9;579-586:10;615-622:11", "", "", "210:17,219:21", "147:63,148:9,157:65,158:9")]
[assembly: GoPositionMap("time/time_test.go", "time_test.cs", "ACI0grKQyIKCgoKCgoKCAAcSspSCggAUKgAIEsoACxjKtIKCgoamAAIUgrKCgoKCgpSCgoLKgrKCgoKCgpSCgoLKgrKCgoKCgpSCgoLKgrKCgoKCgpSCgoLKgoKSpoCCpICCyIKCgoKUkriAgqSAgsiCgoKUgoK4goKClIKCAAwckoKCqJKCgoKCgoKUlOYABxaiAAcUlPKUgoKClIK4goKCgqaCuIKmgvjckriC+JS4griCgoKCgsqCuIKCuJKCkoKC7pSUppKCgpSClKaSgoKUgoKUlJSmkoKUAAkUACNIlIKCgoLcgoIACxgARIoBAAcQgoKCgoKClKaClJSCgoKUggAJDAANIoKCgIKkgoIACgwAG0CCgoKCggANFgAGEoKCgoKCgtyCgoKC6AAHFLiCgoLcpoKCgoK4goKCpgAIEoKCgoKygoKCgoKClPgABRKCgoKCgpSCggAICgAFEoKCgoKUgoIACAoABhSCgpSCgoKCgIKCggASCoKagpS4gpQACRSClIKCgqaCgoIADwyCAAcWgoKClLS2goKUtLaCgoKUtAAJCgA6fIKCgoIACAoAGTqCgoKCgoLKlIKCgqaCgoKmpoKCgoLMkpSCkrSCgqYAChCaoqKi9oKClIKUgoKCAAgKlIKC3KaUgpSCAAwUABIuooKCggAICgAGFIKCgsoABBCCgoLKAAQQgoKCAAgKvoKCgsoABxaCgoLKAAcWgoKCAAkKAA4mgoKCygAUMoKCggAICgAMIIKCggAICgAHFoKC7oKCpoKCABQqgoIACBKCgoKCpoKCpoKCpoKCpoKCgoKCpoKCAAgSpoKCgoLKooK4ooK4ooK4ooK4goKCuIKCgviigoK4ooKCuKKCgrjGgoK4ooKCuKKCgriigoK4ooLsooK4lKKC7KKCuJSigriigoK4ooKCuKKCgriigoK4ooKCuKKCgriigoK4ooKCuKKCgriigoK4ooKCuKKCgpSmooKCgriCgoKClIKClIL4goKClIKClIKCgqaCgoKmgoKUgsqCgoCSgpQACAqSkgAJCpKAkqSAkgANCIKCgpSCggADEtKCgoKCgoKSgoKUlKiSgoKCgoKCkoKClIKSgoKUAA0GgoKkgoKUgoKUlAAKHIKCgqaUhJKCgoKCgoLKgoKCgoKCAAkMkoKkgoKmABUygoKm9IKCkoKCuLKCgoKCgtyCgoLKgoKCuIKCgoIAH0iCgoK4", "28-28:1;196-196:1;197-197:2;210-214:1;215-215:2;229-232:1;240-243:1;305-358:1;387-402:2;406-413:3;417-429:4;433-436:5;863-869:1;870-876:2;1087-1089:1;1757-1760:1;1805-1810:1;1823-1828:1;1829-1832:2;1979-1979:1", "", "134=Month/1/1/1,Day/1/1/2,Hour/1/1/3,Minute/1/1/4,Second/1/1/5,Nanosecond/1/1/6,Weekday/1/1/7;317=Date/1/4/4,Date/2/4/5,Date/3/4/6,Date/4/4/7,Unix/1/1/8;375=Format/1/2/2,Format/2/2/2,absString/1/3/3,absString/2/3/3,absString/3/3/3;396=Format/1/2/2,Format/2/2/2,absString/1/3/3,absString/2/3/3,absString/3/3/3;632=FixedZone/1/4/1,FixedZone/2/4/2,FixedZone/3/4/4,FixedZone/4/4/5;821=Date/1/4/1,FixedZone/1/3/2,Date/2/4/2,Unix/1/1/3,FixedZone/2/3/5,Date/3/4/5,FixedZone/3/3/6,Date/4/4/6;878=FixedZone/1/3/4,Date/1/3/4,FixedZone/2/3/5,Date/2/3/5,FixedZone/3/3/6,Date/3/3/6;901=Date/1/4/4,Date/2/4/5,FixedZone/1/2/6,Date/3/4/6,FixedZone/2/2/7,Date/4/4/7;940=Invoke/1/2/10,Invoke/2/2/17;991=Date/1/5/4,Date/2/5/5,Add/1/2/5,Date/3/5/6,Add/2/2/6,FixedZone/1/2/7,Date/4/5/7,FixedZone/2/2/8,Date/5/5/8;1275=Date/1/22/6,Date/2/22/6,Date/3/22/7,Date/4/22/7,Date/5/22/8,Date/6/22/8,Date/7/22/9,Date/8/22/9,Date/9/22/10,Date/10/22/11,Date/11/22/12,Date/12/22/13,Date/13/22/14,Date/14/22/14,Date/15/22/15,Date/16/22/15,Date/17/22/16,Date/18/22/16,Date/19/22/17,Date/20/22/17,Date/21/22/18,Date/22/22/18;2067=Date/1/8/4,Date/2/8/5,Date/3/8/6,Date/4/8/7,Date/5/8/8,Date/6/8/9,Date/7/8/10,Date/8/8/11;2127=Date/1/16/9,Date/2/16/9,Date/3/16/10,Date/4/16/10,Date/5/16/11,Date/6/16/11,Date/7/16/12,Date/8/16/12,Date/9/16/19,Date/10/16/19,Date/11/16/20,Date/12/16/20,Date/13/16/21,Date/14/16/21,Date/15/16/22,Date/16/16/22;2206=Date/1/13/6,Date/2/13/7,Date/3/13/8,Date/4/13/10,Date/5/13/11,Date/6/13/12,Date/7/13/16,Date/8/13/17,Date/9/13/18,Date/10/13/19,Date/11/13/20,Date/12/13/21,Date/13/13/22,Invoke/1/27/26,Invoke/2/27/26,Invoke/3/27/26,Invoke/4/27/27,Invoke/5/27/27,Invoke/6/27/27,Invoke/7/27/28,Invoke/8/27/28,Invoke/9/27/28,Invoke/10/27/29,Invoke/11/27/29,Invoke/12/27/29,Invoke/13/27/30,Invoke/14/27/30,Invoke/15/27/30,Invoke/16/27/31,Invoke/17/27/31,Invoke/18/27/31,Invoke/19/27/32,Invoke/20/27/32,Invoke/21/27/32,Invoke/22/27/33,Invoke/23/27/33,Invoke/24/27/33,Invoke/25/27/34,Invoke/26/27/34,Invoke/27/27/34")]
[assembly: GoPositionMap("time/tzdata_test.go", "tzdata_test.cs", "AA0cyoKCpIKCgoKmgoKClIKCgtyCgoKCgoKCgpSCgqaCppiilIKUgoKmpIKCgqakpKSkpII=")]
[assembly: GoPositionMap("time/zoneinfo_test.go", "zoneinfo_test.cs", "ABEigoIADwiClIKUpoKUgpTUgoKCgoKC+IKCgpTcgoKCyoKCkoKClAAMCrKCpIIADiiCgoKUgoKUgoKmlIKClIIACgiCgqSCgoKmgoKUgoKUgoKmgpQACQaSgqSCgoKmgoKAgqSAgqTklIKCggAKCAAiUoKCgoKClIKCgqaCgoKUggAQCoIADC6CggALCoIABxqCggALCoIACiCCggALCoIACiCCgg==")]
[assembly: GoPositionMap("time/zoneinfo_windows_test.go", "zoneinfo_windows_test.cs", "AA4agpSUgoKUgriCgoKClIKCgoIADwSCgoKClJSUgoKUgoKUgriCgpSClA==", "", "", "", "61:17")]
// </GoSourcePositionMaps>

namespace go;

using static global::go.time_test_package;
using Δtime = go.time_package;

[GoPackage("time_test")]
public static partial class time_test_package
{
    // C# nested types declared with no access modifier are always private, and the
    // Go type declarations in this package's converted sources are deliberately
    // bare so they read more like the original Go code. The real accessibility for
    // the types - public for a Go-exported name, internal otherwise - are defined
    // via declarations below.

    // <TypeAccessibility>
    internal partial interface timer {}
    internal partial struct BenchmarkParallelTimerLatency_type {}
    internal partial struct TestAppendInt_tests {}
    internal partial struct TestFirstZone_type {}
    internal partial struct TestFormatFractionalSecondSeparators_tests {}
    internal partial struct TestQuote_tests {}
    internal partial struct TestStd0xParseError_tests {}
    internal partial struct TestTicker_type {}
    internal partial struct TestTimeIsDST_tests {}
    internal partial struct TestTimeWithZoneTransition_tests {}
    internal partial struct TestTzsetName_type {}
    internal partial struct TestTzsetOffset_type {}
    internal partial struct TestTzsetRule_type {}
    internal partial struct TestTzset_type {}
    internal partial struct TestUnmarshalInvalidTimes_tests {}
    internal partial struct TestZoneBounds_realTests {}
    internal partial struct addDateTestsᴛ1 {}
    internal partial struct afterResult {}
    internal partial struct dateTestsᴛ1 {}
    internal partial struct dayOutOfRangeTestsᴛ1 {}
    internal partial struct daysInTestsᴛ1 {}
    internal partial struct defaultLocTestsᴛ1 {}
    internal partial struct durationAbsTestsᴛ1 {}
    internal partial struct durationTestsᴛ1 {}
    internal partial struct durationTruncateTestsᴛ1 {}
    internal partial struct goStringTestsᴛ1 {}
    internal partial struct invalidEncodingTestsᴛ1 {}
    internal partial struct jsonTestsᴛ1 {}
    internal partial struct longFractionalDigitsTestsᴛ1 {}
    internal partial struct mallocTestᴛ1 {}
    internal partial struct monotonicStringTestsᴛ1 {}
    internal partial struct monthOutOfRangeTestsᴛ1 {}
    internal partial struct notEncodableTimesᴛ1 {}
    internal partial struct nsDurationTestsᴛ1 {}
    internal partial struct parseDurationErrorTestsᴛ1 {}
    internal partial struct parseDurationTestsᴛ1 {}
    internal partial struct parsedTime {}
    internal partial struct secDurationTestsᴛ1 {}
    internal partial struct slimTestsᴛ1 {}
    internal partial struct subTestsᴛ1 {}
    internal partial struct tickerTimer {}
    internal partial struct truncateRoundTestsᴛ1 {}
    public partial struct FormatTest {}
    public partial struct ISOWeekTest {}
    public partial struct ParseErrorTest {}
    public partial struct ParseTest {}
    public partial struct ParseTimeZoneTest {}
    public partial struct SecondsTimeZoneOffsetTest {}
    public partial struct TimeFormatTest {}
    public partial struct TimeTest {}
    public partial struct YearDayTest {}
    // </TypeAccessibility>

    // Go initializes an imported package before the importing package, for every import
    // form - not only the blank one. .NET would never load an assembly nothing has touched
    // yet, so each import that initializes anything is forced below: once per assembly, and
    // ahead of this package's own `init` functions, which this file being the first compile
    // item of the project guarantees.

    // <ImportInitializers>
    [GoInit] internal static void initᴛᴛimportꓸbytes() => builtin.initPackage(typeof(bytes_package));
    [GoInit] internal static void initᴛᴛimportꓸencodingꓸgob() => builtin.initPackage(typeof(encoding.gob_package));
    [GoInit] internal static void initᴛᴛimportꓸencodingꓸjson() => builtin.initPackage(typeof(encoding.json_package));
    [GoInit] internal static void initᴛᴛimportꓸerrors() => builtin.initPackage(typeof(errors_package));
    [GoInit] internal static void initᴛᴛimportꓸfmt() => builtin.initPackage(typeof(fmt_package));
    [GoInit] internal static void initᴛᴛimportꓸinternalꓸsyscallꓸwindowsꓸregistry() => builtin.initPackage(typeof(@internal.syscall.windows.registry_package));
    [GoInit] internal static void initᴛᴛimportꓸinternalꓸtestenv() => builtin.initPackage(typeof(@internal.testenv_package));
    [GoInit] internal static void initᴛᴛimportꓸmath() => builtin.initPackage(typeof(math_package));
    [GoInit] internal static void initᴛᴛimportꓸmathꓸbig() => builtin.initPackage(typeof(go.math.big_package));
    [GoInit] internal static void initᴛᴛimportꓸmathꓸrand() => builtin.initPackage(typeof(go.math.rand_package));
    [GoInit] internal static void initᴛᴛimportꓸos() => builtin.initPackage(typeof(os_package));
    [GoInit] internal static void initᴛᴛimportꓸreflect() => builtin.initPackage(typeof(reflect_package));
    [GoInit] internal static void initᴛᴛimportꓸruntime() => builtin.initPackage(typeof(runtime_package));
    [GoInit] internal static void initᴛᴛimportꓸslices() => builtin.initPackage(typeof(slices_package));
    [GoInit] internal static void initᴛᴛimportꓸstrconv() => builtin.initPackage(typeof(strconv_package));
    [GoInit] internal static void initᴛᴛimportꓸstrings() => builtin.initPackage(typeof(strings_package));
    [GoInit] internal static void initᴛᴛimportꓸsync() => builtin.initPackage(typeof(sync_package));
    [GoInit] internal static void initᴛᴛimportꓸsyncꓸatomic() => builtin.initPackage(typeof(go.sync.atomic_package));
    [GoInit] internal static void initᴛᴛimportꓸtesting() => builtin.initPackage(typeof(testing_package));
    [GoInit] internal static void initᴛᴛimportꓸtestingꓸquick() => builtin.initPackage(typeof(go.testing.quick_package));
    [GoInit] internal static void initᴛᴛimportꓸtime() => builtin.initPackage(typeof(time_package));
    [GoInit] internal static void initᴛᴛimportꓸtimeꓸtzdata() => builtin.initPackage(typeof(go.time.tzdata_package));
    // </ImportInitializers>
    // Go runs every `init` in the package under test - the production files' included -
    // before the first test. The production package is a REFERENCED assembly here, whose
    // module constructor .NET would not run until something in it is touched, so that
    // initialization is forced before anything else in this test module runs.
    [GoInit] internal static void initᴛᴛproduction() {
        builtin.initPackage(typeof(global::go.time_package));
    }
}

// A Go method is an extension method on its receiver type. The methods of one type are
// in a class of their own beside the package class, so that a method and a package-level
// type, constant or variable can share a name as they do in Go. Each class is declared
// below with the type it holds the methods of; its blocks are in the converted sources,
// in Go's declaration order.

// <MethodHolders>
[GoMethodHost(typeof(time_test_package.tickerTimer)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class time_testᴛtickerTimer;
// </MethodHolders>

// A Go method's body sits in its package class beside its type, named with a trailing U+2054 (`String⁔`),
// which no Go identifier can spell. The Go-named extension method its holder declares is a one-line
// forwarder to that body: every call, interface and method set reads the forwarder, and the runtime names
// the body's frame as the Go method.
// <MethodForwarders>
partial class time_testᴛtickerTimer {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static bool Stop(this ref tickerTimer t) => time_test_package.Stop⁔(ref t);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static bool Reset(this ref tickerTimer t, Δtime.Duration d) => time_test_package.Reset⁔(ref t, d);
}
// </MethodForwarders>
