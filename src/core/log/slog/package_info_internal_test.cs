// go2cs metadata anchor for the INTERNAL (white-box bridge) test class: GoImplement /
// GoImplicitConv attributes whose GENERATED code must merge with a bridge-declared type
// anchor here — the source generators host output in the first class of the
// attribute-bearing file, and only this file's first class is the bridge. Records for
// production and external-test types stay in package_test_info.cs.

// <ImportedTypeAliases>
using context = go.context_package;
using Δslog = go.log.slog_package;
// </ImportedTypeAliases>

using go;
using static go.log.slog_package;
using static go.log.slog_internal_test_package;
using System.ComponentModel;
using System.Diagnostics;
using System.Runtime.CompilerServices;

// <ExportedTypeAliases>
// </ExportedTypeAliases>

// <InterfaceImplementations>
[assembly: GoImplement<captureHandler, global::go.log.slog_package.Handler>(Pointer = true)]
[assembly: GoImplement<discardTestHandler, global::go.log.slog_package.Handler>]
[assembly: GoImplement<mockFailingHandler, global::go.log.slog_package.Handler>(Pointer = true)]
[assembly: GoImplement<wrappingHandler, global::go.log.slog_package.Handler>]
// </InterfaceImplementations>

// <ImplicitConversions>
// </ImplicitConversions>

// The struct types whose fields this package reaches through a pointer, as Go spells it, `p.f`:
// go2cs-gen emits a field property on the pointer for each of their fields.
[assembly: GoFieldAccess(typeof(captureHandler))]
[assembly: GoFieldAccess(typeof(replace))]

// Go source positions are recorded here, one `GoPositionMap` attribute per converted
// source file in this compilation, so that `runtime.Caller` and the tracebacks built on it
// can name the GO file and line a frame was converted from rather than the emitted C# one.
// Each record carries the Go file's identity and an encoded C#-line to Go-line table
// TOGETHER: a frame either has a record and reports a position that exists in the Go tree,
// or has none - golib, the BCL and hand-written conversions - and reports its own C# position.

// <GoSourcePositionMaps>
[assembly: GoPositionMap("log/slog/attr_test.go", "attr_test.cs", "ABUcgoKUhAAIFJKCgoKCgoKUgpSCgoKCpqIACBaCgoKCgoKCgpSCgoKCgoI=", "30-38:1")]
[assembly: GoPositionMap("log/slog/handler_test.go", "handler_test.cs", "AC00goKCggA2eqKCkoKUgpSCgoKUggAPDIKCgoKSgoKktLSkgoKCgoKCgoKCsoKAgqSAgqSUgoKCgoIALBCklIKUANoC9AOCgoKUAAgSgpSClABGsgGClAATKpKCgpSCgoKCkgAIEKKCgpSCgpSCgoIABxTCkoKCpriCggAMDoIACQqCgoKCpgAHFoKCggAKCoaiygAGEJKCgpKCpoKCggAWDIaigrqCgoKCgoIADgiEAAEQgoKClJKkAAccAAwaguyCyoKCgsqigoKCggAPCIKCgoKiuIKCgoKCgoKCpoKCgoLcgpSCppSCgg==", "47-47:1;65-65:2;71-76:3;82-86:4;91-108:5;93-96:5.1;116-154:1;136-144:1.1;161-161:1;204-204:2;213-213:3;222-222:4;238-238:5;322-322:6;330-336:7;344-348:8;356-358:9;365-367:10;374-376:11;415-422:12;429-437:13;443-443:14;450-452:15;453-453:16;460-462:17;463-463:18;470-470:19;471-471:20;478-480:21;481-481:22;488-490:23;491-493:24;500-502:25;503-505:26;512-514:27;515-517:28;524-529:29;558-583:30;567-581:30.1;590-597:1;616-620:1;658-671:1;705-712:1;774-776:1;793-813:1", "", "781=String/1/2/1,String/2/2/2;824=removeKeys/1/1/1;877=String/1/2/1,String/2/2/2,Int/1/1/3;915=Int/1/8/1,With/1/3/1,WithGroup/1/2/2,Int/2/8/3,With/2/3/3,WithGroup/2/2/4,Int/3/8/6,Int/4/8/7,Group/1/2/7,Int/5/8/8,With/3/3/5,Int/6/8/10,Int/7/8/11,Group/2/2/11,Int/8/8/12,Info/1/1/9")]
[assembly: GoPositionMap("log/slog/json_handler_test.go", "json_handler_test.cs", "ACEuggAOIIKCgoKCgpSCggAKFtSCgpQACg7klAASJoKCgpSCyoKCgoKClPaUAAUSgoLKgoKCgpQAGgaCgoKCAAMQoqK6wsIAMhiCvoKClIKUyoKClIKU6IKCyoKCggAiFoIACiSCgpSSgrgAFCCCooKCgoIACxL0goKCkpKCgoKClIKmkoKCgpSmgg==", "40-52:1;157-163:1;158-162:1.1;164-175:2;165-174:2.1;185-194:1;197-206:2;209-226:3;253-257:1;276-288:2;296-306:1;307-315:2", "", "222=String/1/1/2,Int/1/1/3,Bool/1/1/4,Any/1/2/5,Any/2/2/6;306=String/1/4/1,String/2/4/2,String/3/4/3,String/4/4/4;314=String/1/2/1,String/2/2/2,Int/1/2/3,Int/2/2/4;401=String/1/2/1,String/2/2/2,Int/1/2/3,Int/2/2/4", "", "366:58,367:9")]
[assembly: GoPositionMap("log/slog/level_test.go", "level_test.cs", "ABMcggAMIIKCyoKCgJKkgoCSpIKAksqCgoKCgpSClIKClIK4goKCgoKUgpSCgpSCuIKCgoKCgpSCAAgIggAKHIKClIIACQqCAAYUgoKCAAwKgoKCgoKClJK4goKCgoKUgoKUkriCgoKCgoKUgoKUkriCgoKCgoKClJL4goKCgoKCuKIADBqCgoI=")]
[assembly: GoPositionMap("log/slog/logger_test.go", "logger_test.cs", "ADxQgoKUlIKCgpSSpoKmgpSClIKUgpSClIKUggAZBoLagoKCgqKCgriCgoKCgoKCgoKCgoKCgoKCpoKClLiCgsqCgqaCgoKAgsiCgoKCgoKAggAIEIKUgpKgpIKSgoK4goKCgqIADQaCgoKUkoKCgoKCgpSCgsqCgriCpoKCgoKCgoKCgoKCgoKCgoKCgoKCgoKCggAZBIKCpoKCgqaYoqKioqKioqKioqKiosiCgpSUspSSgqaClKaCgoK4yJSCgqaCgpSUqIIAKRKCgoKClIKApIKApJKQpKKgpJKCgpLMkoKCgqLMkoKCgqKC3pKCgoKS3JKQpKKgoqC0oqLWkoKi1qKiAAoKoqIADgzkggAHFoKCgoLKlIKSgJKCkoKCgpSCgpT2pIKCgpKCgqaCgpQABRSCgoL6koKClNyCgoKCooKCgqaCgoKCgoIACAaClIKClJSCgoKUgoKmgoKCgoLWgoKClIKUggAICKaCgoKUAAkagpSCgqaUgoKCgoKClIK6koKUAAoWsoKCgoKmlKKCgoKCgoKmooKCgoKCgqaigoKCgtyCgoKClIKqooKCggAOCJKCgqKCgqaigoLWooKiguiigoKmooKC1qKCooIACA6SgoLWgoKUgoKCggAIEoKmggAKBriCgoKigoKmgoKUggAFEoKCpoIABRKCgg==", "46-53:1;91-95:1;121-128:2;168-173:1;188-202:1;255-255:1;256-256:2;257-257:3;258-258:4;259-259:5;260-260:6;261-261:7;262-262:8;263-263:9;264-264:10;265-265:11;266-266:12;267-267:13;268-268:14;279-326:15;285-290:15.1;336-338:1;337-337:1.1;339-341:2;340-340:2.1;342-344:3;343-343:3.1;345-347:4;346-346:4.1;348-357:5;351-356:5.1;358-368:6;362-367:6.1;369-381:7;373-380:7.1;382-392:8;386-391:8.1;393-395:9;394-394:9.1;396-399:10;397-397:10.1;398-398:10.2;400-404:11;401-403:11.1;405-410:12;407-409:12.1;411-417:13;412-416:13.1;418-425:14;419-424:14.1;453-453:1;455-460:2;473-477:1;502-507:1;516-521:2;535-540:1;696-701:1;702-707:2;708-715:3;710-714:3.1;716-721:4;722-727:5;728-735:6;730-734:6.1;777-781:1", "", "424=Name/1/1/1,QuoteMeta/1/1/1;625=Int/1/2/1,String/1/2/1,Duration/1/2/1,Int/2/2/2,String/2/2/2,Duration/2/2/2;642=Int/1/3/1,String/1/3/1,Duration/1/3/1,Int/2/3/2,String/2/3/2,Duration/2/3/2,Int/3/3/3,String/3/3/3,Duration/3/3/3", "686:17", "687:61,688:9")]
[assembly: GoPositionMap("log/slog/multi_handler_test.go", "multi_handler_test.cs", "ACIsooIAJQaCgpKClIKUlIKmgoKUlIKUgriCgpSUgriCkoKUgpSUgqaCkoKUgpSUgqaClJKClJSCgqaCpoKClJSCgsySgoKCgpSCgpQ=", "28-40:1;42-54:2;56-65:3;67-79:4;81-93:5;95-111:6;113-123:7")]
[assembly: GoPositionMap("log/slog/record_test.go", "record_test.cs", "AA4egpSCkpSAgtqCgoKClIKCAAwKlAAFGIKClIKCgoKUlIKClIKUggAHEIKCgoKUppKCgoLcgpSCgpSUgoKCooLogoKCgsaCgoKmooKAgJKmgqqikoKCgoKUyqKClIKCgpSAgKQ=", "30-33:1;84-90:1;92-98:2;135-135:1;147-154:1;167-167:1", "", "16=Int64/1/1/1,Float64/1/1/1,Uint64/1/1/1;124=String/1/1/1,Int/1/1/1")]
[assembly: GoPositionMap("log/slog/text_handler_test.go", "text_handler_test.cs", "ABMmABkEggAnUpIAECaSgoKCgoKUlIKSggAMGu7UgoKU5oKCgpSCgoKUgoKCuIKCgoKUooC0goKAAAkGggAKHIKC", "63-100:1;74-74:1.1;83-98:1.2;149-149:1;153-153:2")]
[assembly: GoPositionMap("log/slog/value_test.go", "value_test.cs", "ABUigpL4gpIAFi6CgoKCgtyCgoKmgvaCAAkagvqCgqgACRaSgoKCgoKCgpSClIKCgoKCpoaigoCS9oIAKjCCgtyCAA4cgoKCAAoKgoKCgpKUgoK4goK4goKCuIKCgoKCuIKCgoK4kriUyoKClILKgriCgoIABxDInvKCgoKCgpSCgoKCgqY=", "60-64:1;106-115:1;132-132:1", "", "36=Int64Value/1/2/2,Int64Value/2/2/3,Float64Value/1/2/4,Float64Value/2/2/5,BoolValue/1/2/6,BoolValue/2/2/7,TimeValue/1/5/8,TimeValue/2/5/9,Date/1/3/10,TimeValue/3/5/10,Date/2/3/11,TimeValue/4/5/11,Date/3/3/12,TimeValue/5/5/12,AnyValue/1/2/13,AnyValue/2/2/14,Bool/1/3/15,Int/1/3/15,GroupValue/1/3/15,Bool/2/3/16,Int/2/3/16,GroupValue/2/3/16,Bool/3/3/17,Int/3/3/17,GroupValue/3/3/17,DurationValue/1/2/18,DurationValue/2/2/19,StringValue/1/2/20,StringValue/2/2/21;204=Kind/1/2/1,Kind/2/2/1;308=Int/1/2/1,Group/1/4/2,Group/2/4/2,Int/2/2/3,Group/3/4/3,Group/4/4/3", "", "71:42,72:9")]
// </GoSourcePositionMaps>

namespace go.log;

using static go.log.slog_package;
using static go.log.slog_internal_test_package;
using context = go.context_package;
using Δslog = go.log.slog_package;

[GoPackage("slog")]
public static partial class slog_internal_test_package
{
    // C# nested types declared with no access modifier are always private, and the
    // Go type declarations in this package's converted sources are deliberately
    // bare so they read more like the original Go code. The real accessibility for
    // the types - public for a Go-exported name, internal otherwise - are defined
    // via declarations below.

    // <TypeAccessibility>
    [GoLocalName("req")] partial struct BenchmarkPreformatting_req {}
    [GoLocalName("ga")] partial struct TestReplaceAttrGroups_ga {}
    [GoValueClone("r")] partial struct captureHandler {}
    // </TypeAccessibility>

    // Go initializes an imported package before the importing package, for every import
    // form - not only the blank one. .NET would never load an assembly nothing has touched
    // yet, so each import that initializes anything is forced below: once per assembly, and
    // ahead of this package's own `init` functions, which this file being the first compile
    // item of the project guarantees.

    // <ImportInitializers>
    [GoInit] internal static void initᴛᴛimportꓸbufio() => builtin.initPackage(typeof(bufio_package));
    [GoInit] internal static void initᴛᴛimportꓸbytes() => builtin.initPackage(typeof(bytes_package));
    [GoInit] internal static void initᴛᴛimportꓸcontext() => builtin.initPackage(typeof(context_package));
    [GoInit] internal static void initᴛᴛimportꓸencodingꓸjson() => builtin.initPackage(typeof(encoding.json_package));
    [GoInit] internal static void initᴛᴛimportꓸerrors() => builtin.initPackage(typeof(errors_package));
    [GoInit] internal static void initᴛᴛimportꓸflag() => builtin.initPackage(typeof(flag_package));
    [GoInit] internal static void initᴛᴛimportꓸfmt() => builtin.initPackage(typeof(fmt_package));
    [GoInit] internal static void initᴛᴛimportꓸinternalꓸrace() => builtin.initPackage(typeof(go.@internal.race_package));
    [GoInit] internal static void initᴛᴛimportꓸinternalꓸtestenv() => builtin.initPackage(typeof(go.@internal.testenv_package));
    [GoInit] internal static void initᴛᴛimportꓸio() => builtin.initPackage(typeof(io_package));
    [GoInit] internal static void initᴛᴛimportꓸlog() => builtin.initPackage(typeof(log_package));
    [GoInit] internal static void initᴛᴛimportꓸlogꓸslog() => builtin.initPackage(typeof(go.log.slog_package));
    [GoInit] internal static void initᴛᴛimportꓸlogꓸslogꓸinternalꓸbuffer() => builtin.initPackage(typeof(go.log.slog.@internal.buffer_package));
    [GoInit] internal static void initᴛᴛimportꓸmath() => builtin.initPackage(typeof(math_package));
    [GoInit] internal static void initᴛᴛimportꓸos() => builtin.initPackage(typeof(os_package));
    [GoInit] internal static void initᴛᴛimportꓸosꓸexec() => builtin.initPackage(typeof(go.os.exec_package));
    [GoInit] internal static void initᴛᴛimportꓸpathꓸfilepath() => builtin.initPackage(typeof(path.filepath_package));
    [GoInit] internal static void initᴛᴛimportꓸreflect() => builtin.initPackage(typeof(reflect_package));
    [GoInit] internal static void initᴛᴛimportꓸregexp() => builtin.initPackage(typeof(regexp_package));
    [GoInit] internal static void initᴛᴛimportꓸruntime() => builtin.initPackage(typeof(runtime_package));
    [GoInit] internal static void initᴛᴛimportꓸslices() => builtin.initPackage(typeof(slices_package));
    [GoInit] internal static void initᴛᴛimportꓸstrconv() => builtin.initPackage(typeof(strconv_package));
    [GoInit] internal static void initᴛᴛimportꓸstrings() => builtin.initPackage(typeof(strings_package));
    [GoInit] internal static void initᴛᴛimportꓸsync() => builtin.initPackage(typeof(sync_package));
    [GoInit] internal static void initᴛᴛimportꓸtesting() => builtin.initPackage(typeof(testing_package));
    [GoInit] internal static void initᴛᴛimportꓸtestingꓸslogtest() => builtin.initPackage(typeof(go.testing.slogtest_package));
    [GoInit] internal static void initᴛᴛimportꓸtime() => builtin.initPackage(typeof(time_package));
    // </ImportInitializers>
}

// A Go method is an extension method on its receiver type. The methods of one type are
// in a class of their own beside the package class, so that a method and a package-level
// type, constant or variable can share a name as they do in Go. Each class is declared
// below with the type it holds the methods of; its blocks are in the converted sources,
// in Go's declaration order.

// <MethodHolders>
[GoMethodHost(typeof(slog_internal_test_package.captureHandler)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class slog_internal_testᴛcaptureHandler;
[GoMethodHost(typeof(slog_internal_test_package.discardTestHandler)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class slog_internal_testᴛdiscardTestHandler;
[GoMethodHost(typeof(slog_internal_test_package.jsonMarshaler)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class slog_internal_testᴛjsonMarshaler;
[GoMethodHost(typeof(slog_internal_test_package.jsonMarshalerError)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class slog_internal_testᴛjsonMarshalerError;
[GoMethodHost(typeof(slog_internal_test_package.logValueName)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class slog_internal_testᴛlogValueName;
[GoMethodHost(typeof(slog_internal_test_package.mockFailingHandler)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class slog_internal_testᴛmockFailingHandler;
[GoMethodHost(typeof(slog_internal_test_package.name)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class slog_internal_testᴛname;
[GoMethodHost(typeof(slog_internal_test_package.panicTextAndJsonMarshaler)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class slog_internal_testᴛpanicTextAndJsonMarshaler;
[GoMethodHost(typeof(slog_internal_test_package.panickingLogValue)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class slog_internal_testᴛpanickingLogValue;
[GoMethodHost(typeof(slog_internal_test_package.replace)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class slog_internal_testᴛreplace;
[GoMethodHost(typeof(slog_internal_test_package.text)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class slog_internal_testᴛtext;
[GoMethodHost(typeof(slog_internal_test_package.wrappingHandler)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class slog_internal_testᴛwrappingHandler;
// </MethodHolders>

// A Go method's body sits in its package class beside its type, named with a trailing U+2054 (`String⁔`),
// which no Go identifier can spell. The Go-named extension method its holder declares is a one-line
// forwarder to that body: every call, interface and method set reads the forwarder, and the runtime names
// the body's frame as the Go method.
// <MethodForwarders>
partial class slog_internal_testᴛcaptureHandler {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error Handle(this ж<captureHandler> Ꮡh, context.Context ctx, global::go.log.slog_package.Record r) => slog_internal_test_package.Handle⁔(Ꮡh, ctx, r);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static bool Enabled(this ref captureHandler _Δp0, context.Context _Δp1, global::go.log.slog_package.Level _Δp2) => slog_internal_test_package.Enabled⁔(ref _Δp0, _Δp1, _Δp2);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static global::go.log.slog_package.Handler WithAttrs(this ж<captureHandler> Ꮡc, slice<global::go.log.slog_package.Attr> @as) => slog_internal_test_package.WithAttrs⁔(Ꮡc, @as);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static global::go.log.slog_package.Handler WithGroup(this ж<captureHandler> Ꮡc, @string name) => slog_internal_test_package.WithGroup⁔(Ꮡc, name);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void clear(this ж<captureHandler> Ꮡc) => slog_internal_test_package.clear⁔(Ꮡc);
}
partial class slog_internal_testᴛdiscardTestHandler {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static bool Enabled(this discardTestHandler d, context.Context _Δp1, global::go.log.slog_package.Level _Δp2) => slog_internal_test_package.Enabled⁔(d, _Δp1, _Δp2);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error Handle(this discardTestHandler _Δp0, context.Context _Δp1, global::go.log.slog_package.Record _Δp2) => slog_internal_test_package.Handle⁔(_Δp0, _Δp1, _Δp2);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static global::go.log.slog_package.Handler WithAttrs(this discardTestHandler d, slice<global::go.log.slog_package.Attr> @as) => slog_internal_test_package.WithAttrs⁔(d, @as);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static global::go.log.slog_package.Handler WithGroup(this discardTestHandler h, @string name) => slog_internal_test_package.WithGroup⁔(h, name);
}
partial class slog_internal_testᴛjsonMarshaler {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string String(this jsonMarshaler j) => slog_internal_test_package.String⁔(j);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (slice<byte>, error) MarshalJSON(this jsonMarshaler j) => slog_internal_test_package.MarshalJSON⁔(j);
}
partial class slog_internal_testᴛjsonMarshalerError {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string Error(this jsonMarshalerError _) => slog_internal_test_package.Error⁔(_);
}
partial class slog_internal_testᴛlogValueName {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static global::go.log.slog_package.Value LogValue(this logValueName n) => slog_internal_test_package.LogValue⁔(n);
}
partial class slog_internal_testᴛmockFailingHandler {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static bool Enabled(this mockFailingHandler recvᴛ, context.Context arg1ᴛ, global::go.log.slog_package.Level arg2ᴛ) => slog_internal_test_package.Enabled⁔(recvᴛ, arg1ᴛ, arg2ᴛ);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static global::go.log.slog_package.Handler WithAttrs(this mockFailingHandler recvᴛ, slice<global::go.log.slog_package.Attr> attrs) => slog_internal_test_package.WithAttrs⁔(recvᴛ, attrs);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static global::go.log.slog_package.Handler WithGroup(this mockFailingHandler recvᴛ, @string name) => slog_internal_test_package.WithGroup⁔(recvᴛ, name);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error Handle(this ref mockFailingHandler h, context.Context ctx, global::go.log.slog_package.Record r) => slog_internal_test_package.Handle⁔(ref h, ctx, r);
}
partial class slog_internal_testᴛname {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string String(this name n) => slog_internal_test_package.String⁔(n);
}
partial class slog_internal_testᴛpanicTextAndJsonMarshaler {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (slice<byte>, error) MarshalText(this panicTextAndJsonMarshaler p) => slog_internal_test_package.MarshalText⁔(p);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (slice<byte>, error) MarshalJSON(this panicTextAndJsonMarshaler p) => slog_internal_test_package.MarshalJSON⁔(p);
}
partial class slog_internal_testᴛpanickingLogValue {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static global::go.log.slog_package.Value LogValue(this panickingLogValue _) => slog_internal_test_package.LogValue⁔(_);
}
partial class slog_internal_testᴛreplace {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static global::go.log.slog_package.Value LogValue(this ref replace r) => slog_internal_test_package.LogValue⁔(ref r);
}
partial class slog_internal_testᴛtext {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string String(this text t) => slog_internal_test_package.String⁔(t);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (slice<byte>, error) MarshalText(this text t) => slog_internal_test_package.MarshalText⁔(t);
}
partial class slog_internal_testᴛwrappingHandler {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static bool Enabled(this wrappingHandler h, context.Context ctx, global::go.log.slog_package.Level level) => slog_internal_test_package.Enabled⁔(h, ctx, level);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static global::go.log.slog_package.Handler WithGroup(this wrappingHandler h, @string name) => slog_internal_test_package.WithGroup⁔(h, name);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static global::go.log.slog_package.Handler WithAttrs(this wrappingHandler h, slice<global::go.log.slog_package.Attr> @as) => slog_internal_test_package.WithAttrs⁔(h, @as);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error Handle(this wrappingHandler h, context.Context ctx, global::go.log.slog_package.Record r) => slog_internal_test_package.Handle⁔(h, ctx, r);
}
// </MethodForwarders>
