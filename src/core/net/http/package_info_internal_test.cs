// go2cs metadata anchor for the INTERNAL (white-box bridge) test class: GoImplement /
// GoImplicitConv attributes whose GENERATED code must merge with a bridge-declared type
// anchor here — the source generators host output in the first class of the
// attribute-bearing file, and only this file's first class is the bridge. Records for
// production and external-test types stay in package_test_info.cs.

// <ImportedTypeAliases>
using context = go.context_package;
using fs = go.io.fs_package;
using io = go.io_package;
using net = go.net_package;
using testing = go.testing_package;
using time = go.time_package;
using tls = go.crypto.tls_package;
using url = go.net.url_package;
using Δhttp = go.net.http_package;
// </ImportedTypeAliases>

using go;
using static go.net.http_package;
using static go.net.http_internal_test_package;
using System.ComponentModel;
using System.Diagnostics;
using System.Runtime.CompilerServices;

// <ExportedTypeAliases>
[assembly: GoDynamicTypeLift("7374727563747b436f6f6b6965202a6e65742f687474702e436f6f6b69653b2052617720737472696e677d", "writeSetCookiesTestsᴛ1")]
[assembly: GoDynamicTypeLift("7374727563747b436f6f6b696573205b5d2a6e65742f687474702e436f6f6b69653b2052617720737472696e677d", "addCookieTestsᴛ1")]
[assembly: GoDynamicTypeLift("7374727563747b61636365707420737472696e673b2065787065637441636365707420737472696e673b20636f6d7072657373656420626f6f6c7d", "roundTripTestsᴛ1")]
[assembly: GoDynamicTypeLift("7374727563747b6368756e6b656420626f6f6c3b20636f6d7072657373656420626f6f6c7d", "readResponseCloseInMiddleTestsᴛ1")]
[assembly: GoDynamicTypeLift("7374727563747b6465736320737472696e673b2064617461205b5d627974653b20636f6e74656e745479706520737472696e677d", "sniffTestsᴛ1")]
[assembly: GoDynamicTypeLift("7374727563747b68206e65742f687474702e4865616465723b2065727220626f6f6c7d", "parseTimeTestsᴛ1")]
[assembly: GoDynamicTypeLift("7374727563747b68206e65742f687474702e4865616465723b206578636c756465206d61705b737472696e675d626f6f6c3b20657870656374656420737472696e677d", "headerWriteTestsᴛ1")]
[assembly: GoDynamicTypeLift("7374727563747b686561646572206e65742f687474702e4865616465723b20636f6f6b696573205b5d2a6e65742f687474702e436f6f6b69653b20676f646562756720737472696e677d", "readSetCookiesTestsᴛ1")]
[assembly: GoDynamicTypeLift("7374727563747b686561646572206e65742f687474702e4865616465723b2066696c74657220737472696e673b20636f6f6b696573205b5d2a6e65742f687474702e436f6f6b69653b20676f646562756720737472696e677d", "readCookiesTestsᴛ1")]
[assembly: GoDynamicTypeLift("7374727563747b68656164657220737472696e673b20757365726e616d6520737472696e673b2070617373776f726420737472696e673b206f6b20626f6f6c7d", "parseBasicAuthTestsᴛ1")]
[assembly: GoDynamicTypeLift("7374727563747b696e20737472696e673b2065727220737472696e673b20686561646572206e65742f687474702e4865616465727d", "readRequestErrorTestsᴛ1")]
[assembly: GoDynamicTypeLift("7374727563747b696e20737472696e673b206f757420737472696e677d", "newRequestHostTestsᴛ1")]
[assembly: GoDynamicTypeLift("7374727563747b696f2e5265616465723b20696f2e436c6f7365727d", "testTransportClosesBodyOnError_body")]
[assembly: GoDynamicTypeLift("7374727563747b696f2e5265616465727d", "testHeadResponses_src")]
[assembly: GoDynamicTypeLift("7374727563747b6d6574686f6420737472696e673b20686f737420737472696e673b207061746820737472696e673b20636f646520696e743b207061747465726e20737472696e677d", "serveMuxTestsᴛ1")]
[assembly: GoDynamicTypeLift("7374727563747b6d6574686f6420737472696e673b20686f737420737472696e673b2075726c20737472696e673b20636f646520696e743b2072656469724f6b20626f6f6c7d", "serveMuxTests2ᴛ1")]
[assembly: GoDynamicTypeLift("7374727563747b6e616d6520737472696e673b20726571205b5d627974657d", "badRequestTestsᴛ1")]
[assembly: GoDynamicTypeLift("7374727563747b6f726967696e616c20737472696e673b20726564697265637420737472696e677d", "fsRedirectTestDataᴛ1")]
[assembly: GoDynamicTypeLift("7374727563747b7061747465726e20737472696e673b2068206e65742f687474702e48616e646c65727d", "serveMuxRegisterᴛ1")]
[assembly: GoDynamicTypeLift("7374727563747b7061747465726e20737472696e673b206d736720737472696e677d", "handlersᴛ1")]
[assembly: GoDynamicTypeLift("7374727563747b70726f787920737472696e673b206b657920737472696e677d", "proxyAuthTestsᴛ1")]
[assembly: GoDynamicTypeLift("7374727563747b70726f787920737472696e673b20736368656d6520737472696e673b206164647220737472696e673b206b657920737472696e677d", "cacheKeysTestsᴛ1")]
[assembly: GoDynamicTypeLift("7374727563747b7220737472696e673b20636f646520696e743b2072616e676573205b5d6e65742f687474705f746573742e77616e7452616e67657d", "ServeFileRangeTestsᴛ1")]
[assembly: GoDynamicTypeLift("7374727563747b7320737472696e673b206c656e67746820696e7436343b2072205b5d6e65742f687474702e6874747052616e67657d", "ParseRangeTestsᴛ1")]
[assembly: GoDynamicTypeLift("7374727563747b75726c20737472696e673b20657870656374656420737472696e677d", "vtestsᴛ1")]
[assembly: GoDynamicTypeLift("7374727563747b757365726e616d6520737472696e673b2070617373776f726420737472696e673b206f6b20626f6f6c7d", "getBasicAuthTestsᴛ1")]
[assembly: GoDynamicTypeLift("7374727563747b7665727320737472696e673b206d616a6f7220696e743b206d696e6f7220696e743b206f6b20626f6f6c7d", "parseHTTPVersionTestsᴛ1")]
// </ExportedTypeAliases>

// <InterfaceImplementations>
[assembly: GoImplement<TestRequestWriteError_w, io_package.ByteWriter>(Promoted = true)]
[assembly: GoImplement<TestRequestWriteError_w, io_package.Writer>(Promoted = true)]
[assembly: GoImplement<TestRequestWriteError_w, io_package.Writer>]
[assembly: GoImplement<closeChecker, io_package.Reader>(Pointer = true)]
[assembly: GoImplement<closeChecker, io_package.Reader>(Promoted = true)]
[assembly: GoImplement<go.net.http_internal_test_package.delegateReader, io_package.Reader>(Pointer = true)]
[assembly: GoImplement<go.net.http_internal_test_package.dumpConn, io_package.Reader>(Promoted = true)]
[assembly: GoImplement<go.net.http_internal_test_package.dumpConn, io_package.Writer>(Promoted = true)]
[assembly: GoImplement<go.net.http_internal_test_package.dumpConn, net_package.Conn>(Pointer = true)]
[assembly: GoImplement<go.net.http_internal_test_package.roundTripFunc, global::go.net.http_package.RoundTripper>]
[assembly: GoImplement<handler, global::go.net.http_package.Handler>(Pointer = true)]
[assembly: GoImplement<headerOnlyResponseWriter, global::go.net.http_package.ResponseWriter>]
[assembly: GoImplement<issue22091Error, error>]
[assembly: GoImplement<mockTransferWriter, io_package.ReaderFrom>(Pointer = true)]
[assembly: GoImplement<mockTransferWriter, io_package.Writer>(Pointer = true)]
[assembly: GoImplement<readerAndCloser, io_package.Closer>(Promoted = true)]
[assembly: GoImplement<readerAndCloser, io_package.ReadCloser>(Pointer = true)]
[assembly: GoImplement<readerAndCloser, io_package.Reader>(Promoted = true)]
[assembly: GoImplement<writerFunc, io_package.Writer>]
// </InterfaceImplementations>

// <ImplicitConversions>
// </ImplicitConversions>

// The struct types whose fields this package reaches through a pointer, as Go spells it, `p.f`:
// go2cs-gen emits a field property on the pointer for each of their fields.
[assembly: GoFieldAccess(typeof(closeChecker))]
[assembly: GoFieldAccess(typeof(go.net.http_internal_test_package.delegateReader))]
[assembly: GoFieldAccess(typeof(mockTransferWriter))]
[assembly: GoFieldAccess(typeof(reqTest))]
[assembly: GoFieldAccess(typeof(reqWriteTest))]
[assembly: GoFieldAccess(typeof(respTest))]
[assembly: GoFieldAccess(typeof(respWriteTest))]
[assembly: GoFieldAccess(typeof(testRequestWriteTransport_testCase))]

// Go source positions are recorded here, one `GoPositionMap` attribute per converted
// source file in this compilation, so that `runtime.Caller` and the tracebacks built on it
// can name the GO file and line a frame was converted from rather than the emitted C# one.
// Each record carries the Go file's identity and an encoded C#-line to Go-line table
// TOGETHER: a frame either has a record and reports a position that exists in the Go tree,
// or has none - golib, the BCL and hand-written conversions - and reports its own C# position.

// <GoSourcePositionMaps>
[assembly: GoPositionMap("net/http/cookie_test.go", "cookie_test.cs", "ABkoAJYBrAKCgoKUgpK4kpS4gqaCpoIACAaCgoKCgpSAkqSAkgAICAAfPoKCgoKUggAJCgCcAcICgoKClOaCgoKCgoIACwwASqABgoKCgoKCAA8MgoKCgoKCgtyClIKCggAOCoKCgpQADyiCgriAkqTUgoKClM6CgriAkqTkggAOJIKCgpSCAAgKooIABxCCgoKClJK4oswAEiqCgoKClIK4oroACxiCgoKClIIACgiCAD90goKCgpSCAAoKggCNAaQCgoKCgpSC", "", "", "26=Unix/1/1/37,Date/1/2/42,Date/2/2/46;289=Date/1/2/17,Date/2/2/28,Repeat/1/6/135,Repeat/2/6/139,Repeat/3/6/144,Split/1/2/144,Repeat/4/6/145,Repeat/5/6/149,Split/2/2/149,Repeat/6/6/150,Sprintf/1/1/151;476=Repeat/1/6/60,Repeat/2/6/64,Repeat/3/6/69,Repeat/4/6/70,Repeat/5/6/74,Repeat/6/6/75,Sprintf/1/1/76;676=Date/1/1/10,Unix/1/2/12,Unix/2/2/14;710=Unix/1/1/3;738=Date/1/2/7,Date/2/2/15;806=Repeat/1/6/39,Repeat/2/6/43,Repeat/3/6/48,Repeat/4/6/49,Repeat/5/6/53,Repeat/6/6/54,Sprintf/1/1/55;889=Date/1/2/17,Date/2/2/28")]
[assembly: GoPositionMap("net/http/export_test.go", "export_test.cs", "ABougrKikpKSooKygpKStpS4lIKCgqaClIIACAyCgtqilqKCqtKCgqaUgoKSlKaC7oKmooKCpqKCgoKClIKWooKCpqKCgoKCgqaCpqKCgpSCpIKCgsqCpqKCgoKCgoKmpqKCgqaigoKmgqrCgpS4goKUgqYABxTClLiCgpSCpgAGEsKCuIKSgriigoKUgqaigoKCgoKmpqKCgoKCgpSmgqaCgoKAtp7ygoKCpqqigpSmyqqigoKU", "46-59:1;90-92:1;252-255:1;297-297:1;338-340:1")]
[assembly: GoPositionMap("net/http/filetransport_test.go", "filetransport_test.cs", "ABIegoKClAAQCIKUgoKCgpSCgpSCgoKCgpSClIKUgoKCgpSCuIKCgoKUgtSClLiCgpSCgoKCgpSClIKUgoKCgriCgoKClA==", "16-21:1")]
[assembly: GoPositionMap("net/http/h2_error_test.go", "h2_error_test.cs", "ABUugqaCgoKClIKUgpSC")]
[assembly: GoPositionMap("net/http/header_test.go", "header_test.cs", "ABciAFO2AYKCgoKClPgACBiCgoKCgoKUlIKClIIAChYAHDqCgoLKgoKCgsgACRKigoKCAAgIgoKUgpSClIKClIIACwyiAA4kspKCgpSClII=", "229-232:1;260-270:1")]
[assembly: GoPositionMap("net/http/http_test.go", "http_test.cs", "AB0qggANIoKCgpSCAAgSwoKCgoKUAAoWgoKClIIADw6igpSCgoKC/rKCgoKCAAgMooIACBKCgoKCpoK4ABUmspSCgJKCpoKUiqaCgpSCgoKUuJTIgoKClIKCgpSClIKClILsopSC", "41-43:1;157-187:1", "", "203=HasSuffix/2/2/1,IsDir/1/1/4")]
[assembly: GoPositionMap("net/http/mapping_test.go", "mapping_test.cs", "ABMegoKClIKUgoKCgqaCgpSClIKAgsiCgoKCgoKogoKClIaCAAsIgoIAIUSClIKClKKCgpSCgqaSgoKUgoKClJSSgoKUgoKClNyCgoKm", "54-57:1;58-60:2;107-143:1;109-118:1.1;119-130:1.2;131-142:1.3")]
[assembly: GoPositionMap("net/http/pattern_test.go", "pattern_test.cs", "AB8agpiYkoKCpgBbtgGCggAJCoIAFjSCgsqiqIKCgoKU9oIACRqCgoKClIKCggAJCoIAgQGKAoKCgIKkgIKkgoKCgpSCgoIACQqCABY0goKCgriCggALDIKCgoKUgoKCgpSUgoIACAiCAAcWgoIACgyCAAsegoKClIKCAAkKggAaPIKCgoKUgoI=", "14-16:1;18-20:2;22-26:3", "", "182=Equal/1/1/1")]
[assembly: GoPositionMap("net/http/proxy_test.go", "proxy_test.cs", "ABMaAAYYgoKCgoKClJSCgsqCgpTmABIsgoKCgoKClJSCgg==")]
[assembly: GoPositionMap("net/http/range_test.go", "range_test.cs", "ABIaACxggoKCgoKUgoKUgoKUggARDIIAQYoBkoKCgoKUgoKClIKmgoKCgoI=", "153-176:1")]
[assembly: GoPositionMap("net/http/readrequest_test.go", "readrequest_test.cs", "ABw4lADmAo4GgoKCgoKClJSCgoKCgoKCgpSUgoKUgs6i5gAcMIKCgoKC", "", "", "432=reqBytes/1/5/4,reqBytes/2/5/5,reqBytes/3/5/10,reqBytes/4/5/18,reqBytes/5/5/20")]
[assembly: GoPositionMap("net/http/requestwrite_test.go", "requestwrite_test.cs", "ACBCAOsB/gSCggARJIKCAMoB3gOCgpSSgpSU1MaCgqaCgpKClIKmgoKCgriCgoKCgoKUgoKC3ILcABcEggAGEoKClIKUppKSgoKmqAAAFgA0aoKSlNyygpQACRSCgoKUggAJFIKCAAkMsoKCgpSCgpSClIyCuIKmgoKClMoACgaSktzMgoKUgriCgoKCgoKCgoKUgoKUgoKCpoKmggAHEM7SgpKSlMq2ooKCgriClLaCgpQACRSCgpQACBKCgoKCgg==", "617-627:1;678-685:1;679-684:1.1;687-695:2;697-706:3;698-705:3.1;771-777:4;773-775:4.1;874-881:1;932-934:1;939-951:2", "", "33=chunk/1/12/69,chunk/2/12/69,chunk/3/12/75,chunk/4/12/75,chunk/5/12/100,chunk/6/12/100,chunk/7/12/107,chunk/8/12/107,mustParseURL/1/14/149,mustParseURL/2/14/178,mustParseURL/3/14/192,mustParseURL/4/14/218,mustParseURL/5/14/244,chunk/9/12/257,chunk/10/12/257,chunk/11/12/263,chunk/12/12/263,mustParseURL/6/14/270,New/1/6/277,mustParseURL/7/14/284,New/2/6/291,mustParseURL/8/14/298,New/3/6/304,mustParseURL/9/14/311,New/4/6/324,mustParseURL/10/14/331,New/5/6/344,mustParseURL/11/14/352,mustParseURL/12/14/520,mustParseURL/13/14/535,New/6/6/556,mustParseURL/14/14/562;619=NewReader/1/6/7,NopCloser/1/6/7,NewReader/2/6/13,NopCloser/2/6/13,NewReader/3/6/20,NopCloser/3/6/20,Invoke/1/13/21,Invoke/2/13/22,Invoke/3/13/21,NewReader/4/6/28,NopCloser/4/6/28,Invoke/4/13/29,Invoke/5/13/30,Invoke/6/13/31,Invoke/7/13/29,NewReader/5/6/38,NopCloser/5/6/38,Invoke/8/13/39,Invoke/9/13/40,Invoke/10/13/39,NewReader/6/6/45,NopCloser/6/6/45,Invoke/11/13/46,Invoke/12/13/46,Invoke/13/13/59;744=chunk/1/2/4,chunk/2/2/5", "846:17,848:17")]
[assembly: GoPositionMap("net/http/response_test.go", "response_test.cs", "ACM8gqaCpgCUBNIKorKCgoKUgoKCgoKCgoKUlIKCyoKCgoKClIKCgoKUkgAKEAAgILKCsqKClJKClJSCgoKUlIKClIKClJSCgpSClJSCgpSClJSCgoKCgpSClIKUgoKCpoKCgoKUgpSUgoKAkobagoKCgoKUgoKClIKCggAMGO6CgoKCgoKCgoKCuIKCgoKUkoKUlIKClICS2oLcgoKC+IKCiIKClJKClIKCgpSClIKUADoKso6ClO6CgpTuAAUQgpQAUWCCgoKCgoKUzqKCgpSClJSClICCgpSkgpQACgiSlIKCpoKClIKmgoKUgg==", "786-789:1;790-795:2;864-866:3;993-1002:1;1004-1013:2;1015-1021:3", "", "44=dummyReq/1/22/19,dummyReq/2/22/49,dummyReq/3/22/73,dummyReq/4/22/101,dummyReq/5/22/139,dummyReq/6/22/170,dummyReq/7/22/208,dummyReq/8/22/234,dummyReq/9/22/261,dummyReq/10/22/287,dummyReq/11/22/312,dummyReq/12/22/338,dummyReq/13/22/364,dummyReq/14/22/388,dummyReq/15/22/417,dummyReq/16/22/479,dummyReq/17/22/510,dummyReq/18/22/541,dummyReq/19/22/572,dummyReq/20/22/602,dummyReq/21/22/634,dummyReq/22/22/667;623=ReplaceAll/1/2/2,ReplaceAll/2/2/3;949=Sprintf/1/1/1;960=Sprintf/1/1/1;976=Invoke/1/34/5,Invoke/2/34/6,Invoke/3/34/7,Invoke/4/34/8,Invoke/5/34/9,Invoke/6/34/10,Invoke/7/34/11,Invoke/8/34/12,Invoke/9/34/13,Invoke/10/34/14,Invoke/11/34/15,Invoke/12/34/16,Invoke/13/34/17,Invoke/14/34/18,Invoke/15/34/19,Invoke/16/34/20,Invoke/17/34/21,Invoke/18/34/22,Invoke/19/34/23,Invoke/20/34/24,Invoke/21/34/25,Invoke/22/34/26,Invoke/23/34/27,Invoke/24/34/28,Invoke/25/34/30,Invoke/26/34/31,Invoke/27/34/32,Invoke/28/34/33,Invoke/29/34/34,Invoke/30/34/35,Invoke/31/34/38,Invoke/32/34/39,Invoke/33/34/40,Invoke/34/34/41", "867:17")]
[assembly: GoPositionMap("net/http/responsewrite_test.go", "responsewrite_test.cs", "ABUkggDoAYIEgoKCgoKClIKCgg==", "", "", "23=dummyReq/1/8/7,NewReader/1/9/9,NopCloser/1/9/9,dummyReq/2/8/23,NewReader/2/9/25,NopCloser/2/9/25,dummyReq/3/8/38,NewReader/3/9/40,NopCloser/3/9/40,dummyReq11/1/5/55,NewReader/4/9/57,NopCloser/4/9/57,dummyReq11/2/5/73,NewReader/5/9/75,NopCloser/5/9/75,dummyReq11/3/5/90,dummyReq11/4/5/106,NewReader/6/9/108,NopCloser/6/9/108,dummyReq11/5/5/122,NewReader/7/9/124,NopCloser/7/9/124,dummyReq/4/8/138,NewReader/8/9/140,NopCloser/8/9/140,dummyReq/5/8/159,NewReader/9/9/201,NopCloser/9/9/201,dummyReq/6/8/216,dummyReq/7/8/232,dummyReq/8/8/248")]
[assembly: GoPositionMap("net/http/routing_index_test.go", "routing_index_test.cs", "AA8cuIKCgoKCgpS4ooKCgqaCpqKCgoKklIKqopSEkoKCgoKClIKCgpSCgpSmzsqCAAYQkoK6kpKCzqKCgoLesoKUyJKClKqigoLKtJKCgpSCgoKCgoKUlJSS", "43-48:1;58-78:1;102-104:1;109-113:1;119-125:1;120-124:1.1;121-123:1.1.1;147-151:1", "", "92=genChoice/1/4/1,genChoice/2/4/2,genChoice/3/4/3,genStar/1/1/3,genChoice/4/4/4")]
[assembly: GoPositionMap("net/http/routing_tree_test.go", "routing_tree_test.cs", "ABYiggAGFIKCgoKClIIAERCCgrimooKCgoKUlAAdBoIAAS6CgoKCACUUhIKCgoKCgpSClILKAAsYAAwaACFEggAHEIIABxCCAAcQABoQgoIAKViSgoKCgtyigoKUgoKmgoKClJSCgoKmgoI=", "105-120:1;262-269:1;284-287:1")]
[assembly: GoPositionMap("net/http/server_test.go", "server_test.cs", "ABYiggAnVoKCggAIDgAQBIKCAAYUpgARLIKCgoKCgoLKpoKCgoKCgoIADAiCgoKUAAkWooKClIKCAAsMggAJHIKCgpSCggAOCoIAGDaSgJKUgoK2goKClIKCgpSmgpK4lJCSkPaCAAcUgoIAJQqigpSCgoKCgoKCgoKCgoKCgoKClJSCgoKClIKm", "152-161:1;220-248:1;221-221:1.1;226-226:1.2;250-250:2;251-251:3;273-275:1", "", "", "", "255:75,256:13")]
[assembly: GoPositionMap("net/http/transfer_test.go", "transfer_test.cs", "ABcmgsqCgoKCpoKCgqaCgoL4ggABFIKUgoKCgoKUggAICIKCAAwggoKCAAkUlIKCpoKCABMGgoKUgqKCgriClIKmkoKmpqgADyyCACZOggAcOrKSgoKUpILcgqaCgqaCgoKUuIK4griClAAICIIAHkSCyoKCAAkMkgAbPoKC", "119-139:1;133-136:1.1;141-143:2;142-142:2.1;166-169:3;206-209:4;238-283:5", "", "25=NewReader/1/3/1,NewReader/2/3/3,NewReader/3/3/3;79=NewReader/1/4/6,NewBuffer/1/2/7,NewReader/2/4/8,NopCloser/1/4/10,NewReader/3/4/12,NopCloser/2/4/12,NewBuffer/2/2/13,NopCloser/3/4/13,NewReader/4/4/14,NopCloser/4/4/14;365=badStringError/1/4/6,badStringError/2/4/14,badStringError/3/4/18,badStringError/4/4/27")]
[assembly: GoPositionMap("net/http/transport_internal_test.go", "transport_internal_test.cs", "ABkskoKkgqKCgoKClIKUgoKCgoKCgoKUpIKUlJSCgqaCgoKUlIKCpoKC5oKCgpSClOaCgoKUlIKCgpSmgoKC7MIACASCAEyIAYKCgu6CAAkIkpKClIKkoriCgoKClIKClLiCgoIAEyq4gpSClKaCgoKU", "27-35:1;208-225:1;233-248:2;234-247:2.1;250-262:3", "", "146=dummyRequest/1/7/9,dummyRequest/2/7/15,dummyRequest/3/7/21,dummyRequest/4/7/33,dummyRequest/5/7/39,dummyRequest/6/7/45,dummyRequest/7/7/51,dummyRequestWithBody/1/1/57,dummyRequestWithBodyNoGetBody/1/1/63", "30:17,36:21,253:17")]
// </GoSourcePositionMaps>

namespace go.net;

using static global::go.net.http_package;
using static global::go.net.http_internal_test_package;
using context = global::go.context_package;
using fs = global::go.io.fs_package;
using io = global::go.io_package;
using net = global::go.net_package;
using testing = global::go.testing_package;
using time = global::go.time_package;
using tls = global::go.crypto.tls_package;
using url = global::go.net.url_package;
using Δhttp = global::go.net.http_package;

[GoPackage("http")]
public static partial class http_internal_test_package
{
    // C# nested types declared with no access modifier are always private, and the
    // Go type declarations in this package's converted sources are deliberately
    // bare so they read more like the original Go code. The real accessibility for
    // the types - public for a Go-exported name, internal otherwise - are defined
    // via declarations below.

    // <TypeAccessibility>
    [GoLocalName("testCase")] partial struct TestReadResponseErrors_testCase {}
    [GoLocalName("testCase")] partial struct testRequestWriteTransport_testCase {}
    // </TypeAccessibility>

    // Go initializes an imported package before the importing package, for every import
    // form - not only the blank one. .NET would never load an assembly nothing has touched
    // yet, so each import that initializes anything is forced below: once per assembly, and
    // ahead of this package's own `init` functions, which this file being the first compile
    // item of the project guarantees.

    // <ImportInitializers>
    [GoInit] internal static void initᴛᴛimportꓸbufio() => builtin.initPackage(typeof(bufio_package));
    [GoInit] internal static void initᴛᴛimportꓸbytes() => builtin.initPackage(typeof(bytes_package));
    [GoInit] internal static void initᴛᴛimportꓸcompressꓸgzip() => builtin.initPackage(typeof(compress.gzip_package));
    [GoInit] internal static void initᴛᴛimportꓸcompressꓸzlib() => builtin.initPackage(typeof(compress.zlib_package));
    [GoInit] internal static void initᴛᴛimportꓸcontext() => builtin.initPackage(typeof(context_package));
    [GoInit] internal static void initᴛᴛimportꓸcryptoꓸrand() => builtin.initPackage(typeof(crypto.rand_package));
    [GoInit] internal static void initᴛᴛimportꓸcryptoꓸsha1() => builtin.initPackage(typeof(crypto.sha1_package));
    [GoInit] internal static void initᴛᴛimportꓸcryptoꓸtls() => builtin.initPackage(typeof(crypto.tls_package));
    [GoInit] internal static void initᴛᴛimportꓸcryptoꓸx509() => builtin.initPackage(typeof(crypto.x509_package));
    [GoInit] internal static void initᴛᴛimportꓸencodingꓸbase64() => builtin.initPackage(typeof(encoding.base64_package));
    [GoInit] internal static void initᴛᴛimportꓸencodingꓸbinary() => builtin.initPackage(typeof(encoding.binary_package));
    [GoInit] internal static void initᴛᴛimportꓸencodingꓸjson() => builtin.initPackage(typeof(encoding.json_package));
    [GoInit] internal static void initᴛᴛimportꓸerrors() => builtin.initPackage(typeof(errors_package));
    [GoInit] internal static void initᴛᴛimportꓸfmt() => builtin.initPackage(typeof(fmt_package));
    [GoInit] internal static void initᴛᴛimportꓸgoꓸtoken() => builtin.initPackage(typeof(global::go.go.token_package));
    [GoInit] internal static void initᴛᴛimportꓸhash() => builtin.initPackage(typeof(hash_package));
    [GoInit] internal static void initᴛᴛimportꓸinternalꓸrace() => builtin.initPackage(typeof(global::go.@internal.race_package));
    [GoInit] internal static void initᴛᴛimportꓸinternalꓸsynctest() => builtin.initPackage(typeof(global::go.@internal.synctest_package));
    [GoInit] internal static void initᴛᴛimportꓸinternalꓸtestenv() => builtin.initPackage(typeof(global::go.@internal.testenv_package));
    [GoInit] internal static void initᴛᴛimportꓸio() => builtin.initPackage(typeof(io_package));
    [GoInit] internal static void initᴛᴛimportꓸioꓸfs() => builtin.initPackage(typeof(global::go.io.fs_package));
    [GoInit] internal static void initᴛᴛimportꓸlog() => builtin.initPackage(typeof(log_package));
    [GoInit] internal static void initᴛᴛimportꓸmaps() => builtin.initPackage(typeof(maps_package));
    [GoInit] internal static void initᴛᴛimportꓸmath() => builtin.initPackage(typeof(math_package));
    [GoInit] internal static void initᴛᴛimportꓸmathꓸrand() => builtin.initPackage(typeof(global::go.math.rand_package));
    [GoInit] internal static void initᴛᴛimportꓸmime() => builtin.initPackage(typeof(mime_package));
    [GoInit] internal static void initᴛᴛimportꓸmimeꓸmultipart() => builtin.initPackage(typeof(global::go.mime.multipart_package));
    [GoInit] internal static void initᴛᴛimportꓸnet() => builtin.initPackage(typeof(net_package));
    [GoInit] internal static void initᴛᴛimportꓸnetꓸhttp() => builtin.initPackage(typeof(global::go.net.http_package));
    [GoInit] internal static void initᴛᴛimportꓸnetꓸhttpꓸcookiejar() => builtin.initPackage(typeof(global::go.net.http.cookiejar_package));
    [GoInit] internal static void initᴛᴛimportꓸnetꓸhttpꓸhttptest() => builtin.initPackage(typeof(global::go.net.http.httptest_package));
    [GoInit] internal static void initᴛᴛimportꓸnetꓸhttpꓸhttptrace() => builtin.initPackage(typeof(global::go.net.http.httptrace_package));
    [GoInit] internal static void initᴛᴛimportꓸnetꓸhttpꓸhttputil() => builtin.initPackage(typeof(global::go.net.http.httputil_package));
    [GoInit] internal static void initᴛᴛimportꓸnetꓸhttpꓸinternal() => builtin.initPackage(typeof(global::go.net.http.internal_package));
    [GoInit] internal static void initᴛᴛimportꓸnetꓸhttpꓸinternalꓸtestcert() => builtin.initPackage(typeof(global::go.net.http.@internal.testcert_package));
    [GoInit] internal static void initᴛᴛimportꓸnetꓸnetip() => builtin.initPackage(typeof(global::go.net.netip_package));
    [GoInit] internal static void initᴛᴛimportꓸnetꓸtextproto() => builtin.initPackage(typeof(global::go.net.textproto_package));
    [GoInit] internal static void initᴛᴛimportꓸnetꓸurl() => builtin.initPackage(typeof(global::go.net.url_package));
    [GoInit] internal static void initᴛᴛimportꓸos() => builtin.initPackage(typeof(os_package));
    [GoInit] internal static void initᴛᴛimportꓸosꓸexec() => builtin.initPackage(typeof(global::go.os.exec_package));
    [GoInit] internal static void initᴛᴛimportꓸosꓸsignal() => builtin.initPackage(typeof(global::go.os.signal_package));
    [GoInit] internal static void initᴛᴛimportꓸpath() => builtin.initPackage(typeof(path_package));
    [GoInit] internal static void initᴛᴛimportꓸpathꓸfilepath() => builtin.initPackage(typeof(global::go.path.filepath_package));
    [GoInit] internal static void initᴛᴛimportꓸreflect() => builtin.initPackage(typeof(reflect_package));
    [GoInit] internal static void initᴛᴛimportꓸregexp() => builtin.initPackage(typeof(regexp_package));
    [GoInit] internal static void initᴛᴛimportꓸruntime() => builtin.initPackage(typeof(runtime_package));
    [GoInit] internal static void initᴛᴛimportꓸruntimeꓸmetrics() => builtin.initPackage(typeof(global::go.runtime.metrics_package));
    [GoInit] internal static void initᴛᴛimportꓸslices() => builtin.initPackage(typeof(slices_package));
    [GoInit] internal static void initᴛᴛimportꓸstrconv() => builtin.initPackage(typeof(strconv_package));
    [GoInit] internal static void initᴛᴛimportꓸstrings() => builtin.initPackage(typeof(strings_package));
    [GoInit] internal static void initᴛᴛimportꓸsync() => builtin.initPackage(typeof(sync_package));
    [GoInit] internal static void initᴛᴛimportꓸsyncꓸatomic() => builtin.initPackage(typeof(global::go.sync.atomic_package));
    [GoInit] internal static void initᴛᴛimportꓸsyscall() => builtin.initPackage(typeof(syscall_package));
    [GoInit] internal static void initᴛᴛimportꓸtesting() => builtin.initPackage(typeof(testing_package));
    [GoInit] internal static void initᴛᴛimportꓸtestingꓸfstest() => builtin.initPackage(typeof(global::go.testing.fstest_package));
    [GoInit] internal static void initᴛᴛimportꓸtestingꓸiotest() => builtin.initPackage(typeof(global::go.testing.iotest_package));
    [GoInit] internal static void initᴛᴛimportꓸtestingꓸsynctest() => builtin.initPackage(typeof(global::go.testing.synctest_package));
    [GoInit] internal static void initᴛᴛimportꓸtime() => builtin.initPackage(typeof(time_package));
    [GoInit] internal static void initᴛᴛimportꓸvendorꓸgolang_orgꓸxꓸnetꓸhttpꓸhttpguts() => builtin.initPackage(typeof(vendor.golang.org.x.net.http.httpguts_package));
    // </ImportInitializers>
}

// A Go method is an extension method on its receiver type. The methods of one type are
// in a class of their own beside the package class, so that a method and a package-level
// type, constant or variable can share a name as they do in Go. Each class is declared
// below with the type it holds the methods of; its blocks are in the converted sources,
// in Go's declaration order.

// <MethodHolders>
[GoMethodHost(typeof(global::go.net.http_package.Request)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class http_internal_testᴛRequest;
[GoMethodHost(typeof(global::go.net.http_package.Server)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class http_internal_testᴛServer;
[GoMethodHost(typeof(global::go.net.http_package.Transport)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class http_internal_testᴛTransport;
[GoMethodHost(typeof(http_internal_test_package.closeChecker)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class http_internal_testᴛcloseChecker;
[GoMethodHost(typeof(http_internal_test_package.delegateReader)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class http_internal_testᴛdelegateReader;
[GoMethodHost(typeof(http_internal_test_package.dumpConn)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class http_internal_testᴛdumpConn;
[GoMethodHost(typeof(http_internal_test_package.externalStreamError)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class http_internal_testᴛexternalStreamError;
[GoMethodHost(typeof(http_internal_test_package.handler)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class http_internal_testᴛhandler;
[GoMethodHost(typeof(http_internal_test_package.headerOnlyResponseWriter)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class http_internal_testᴛheaderOnlyResponseWriter;
[GoMethodHost(typeof(http_internal_test_package.issue22091Error)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class http_internal_testᴛissue22091Error;
[GoMethodHost(typeof(http_internal_test_package.mockTransferWriter)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class http_internal_testᴛmockTransferWriter;
[GoMethodHost(typeof(global::go.net.http_package.pattern)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class http_internal_testᴛpattern;
[GoMethodHost(typeof(http_internal_test_package.roundTripFunc)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class http_internal_testᴛroundTripFunc;
[GoMethodHost(typeof(global::go.net.http_package.routingNode)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class http_internal_testᴛroutingNode;
[GoMethodHost(typeof(http_internal_test_package.writerFunc)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class http_internal_testᴛwriterFunc;
// </MethodHolders>

// A Go method's body sits in its package class beside its type, named with a trailing U+2054 (`String⁔`),
// which no Go identifier can spell. The Go-named extension method its holder declares is a one-line
// forwarder to that body: every call, interface and method set reads the forwarder, and the runtime names
// the body's frame as the Go method.
// <MethodForwarders>
partial class http_internal_testᴛRequest {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static ж<global::go.net.http_package.Request> WithT(this ref global::go.net.http_package.Request r, ж<testing.T> Ꮡt) => http_internal_test_package.WithT⁔(ref r, Ꮡt);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static bool ExportIsReplayable(this ref global::go.net.http_package.Request r) => http_internal_test_package.ExportIsReplayable⁔(ref r);
}
partial class http_internal_testᴛServer {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static bool ExportAllConnsIdle(this ж<global::go.net.http_package.Server> Ꮡs) => http_internal_test_package.ExportAllConnsIdle⁔(Ꮡs);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static map<global::go.net.http_package.ConnState, nint> ExportAllConnsByState(this ж<global::go.net.http_package.Server> Ꮡs) => http_internal_test_package.ExportAllConnsByState⁔(Ꮡs);
}
partial class http_internal_testᴛTransport {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static nint NumPendingRequestsForTesting(this ж<global::go.net.http_package.Transport> Ꮡt) => http_internal_test_package.NumPendingRequestsForTesting⁔(Ꮡt);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static slice<@string> /*keys*/ IdleConnKeysForTesting(this ж<global::go.net.http_package.Transport> Ꮡt) => http_internal_test_package.IdleConnKeysForTesting⁔(Ꮡt);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static nint IdleConnKeyCountForTesting(this ж<global::go.net.http_package.Transport> Ꮡt) => http_internal_test_package.IdleConnKeyCountForTesting⁔(Ꮡt);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static slice<@string> IdleConnStrsForTesting(this ж<global::go.net.http_package.Transport> Ꮡt) => http_internal_test_package.IdleConnStrsForTesting⁔(Ꮡt);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static slice<@string> IdleConnStrsForTesting_h2(this ж<global::go.net.http_package.Transport> Ꮡt) => http_internal_test_package.IdleConnStrsForTesting_h2⁔(Ꮡt);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static nint IdleConnCountForTesting(this ж<global::go.net.http_package.Transport> Ꮡt, @string scheme, @string addr) => http_internal_test_package.IdleConnCountForTesting⁔(Ꮡt, scheme, addr);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static nint IdleConnWaitMapSizeForTesting(this ж<global::go.net.http_package.Transport> Ꮡt) => http_internal_test_package.IdleConnWaitMapSizeForTesting⁔(Ꮡt);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static bool IsIdleForTesting(this ж<global::go.net.http_package.Transport> Ꮡt) => http_internal_test_package.IsIdleForTesting⁔(Ꮡt);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void QueueForIdleConnForTesting(this ж<global::go.net.http_package.Transport> Ꮡt) => http_internal_test_package.QueueForIdleConnForTesting⁔(Ꮡt);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static bool PutIdleTestConn(this ж<global::go.net.http_package.Transport> Ꮡt, @string scheme, @string addr) => http_internal_test_package.PutIdleTestConn⁔(Ꮡt, scheme, addr);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static bool PutIdleTestConnH2(this ж<global::go.net.http_package.Transport> Ꮡt, @string scheme, @string addr, global::go.net.http_package.RoundTripper alt) => http_internal_test_package.PutIdleTestConnH2⁔(Ꮡt, scheme, addr, alt);
}
partial class http_internal_testᴛcloseChecker {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error Close(this ref closeChecker rc) => http_internal_test_package.Close⁔(ref rc);
}
partial class http_internal_testᴛdelegateReader {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (nint, error) Read(this ref delegateReader r, slice<byte> p) => http_internal_test_package.Read⁔(ref r, p);
}
partial class http_internal_testᴛdumpConn {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error Close(this ref dumpConn c) => http_internal_test_package.Close⁔(ref c);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static net.Addr LocalAddr(this ref dumpConn c) => http_internal_test_package.LocalAddr⁔(ref c);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static net.Addr RemoteAddr(this ref dumpConn c) => http_internal_test_package.RemoteAddr⁔(ref c);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error SetDeadline(this ref dumpConn c, time.Time t) => http_internal_test_package.SetDeadline⁔(ref c, t);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error SetReadDeadline(this ref dumpConn c, time.Time t) => http_internal_test_package.SetReadDeadline⁔(ref c, t);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error SetWriteDeadline(this ref dumpConn c, time.Time t) => http_internal_test_package.SetWriteDeadline⁔(ref c, t);
}
partial class http_internal_testᴛexternalStreamError {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string Error(this externalStreamError e) => http_internal_test_package.Error⁔(e);
}
partial class http_internal_testᴛhandler {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void ServeHTTP(this handler _Δp0, global::go.net.http_package.ResponseWriter _Δp1, ж<global::go.net.http_package.Request> _Δp2) => http_internal_test_package.ServeHTTP⁔(_Δp0, _Δp1, _Δp2);
}
partial class http_internal_testᴛheaderOnlyResponseWriter {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static global::go.net.http_package.Header Header(this headerOnlyResponseWriter ho) => http_internal_test_package.Header⁔(ho);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (nint, error) Write(this headerOnlyResponseWriter ho, slice<byte> _) => http_internal_test_package.Write⁔(ho, _);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void WriteHeader(this headerOnlyResponseWriter ho, nint _) => http_internal_test_package.WriteHeader⁔(ho, _);
}
partial class http_internal_testᴛissue22091Error {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void IsHTTP2NoCachedConnError(this issue22091Error _) => http_internal_test_package.IsHTTP2NoCachedConnError⁔(_);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string Error(this issue22091Error _) => http_internal_test_package.Error⁔(_);
}
partial class http_internal_testᴛmockTransferWriter {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (int64, error) ReadFrom(this ref mockTransferWriter w, io.Reader r) => http_internal_test_package.ReadFrom⁔(ref w, r);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (nint, error) Write(this ref mockTransferWriter w, slice<byte> p) => http_internal_test_package.Write⁔(ref w, p);
}
partial class http_internal_testᴛpattern {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static bool equal(this ref global::go.net.http_package.pattern p1, ж<global::go.net.http_package.pattern> Ꮡp2) => http_internal_test_package.equal⁔(ref p1, Ꮡp2);
}
partial class http_internal_testᴛroundTripFunc {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (ж<global::go.net.http_package.Response>, error) RoundTrip(this roundTripFunc f, ж<global::go.net.http_package.Request> Ꮡr) => http_internal_test_package.RoundTrip⁔(f, Ꮡr);
}
partial class http_internal_testᴛroutingNode {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void print(this ж<global::go.net.http_package.routingNode> Ꮡn, io.Writer w, nint level) => http_internal_test_package.print⁔(Ꮡn, w, level);
}
partial class http_internal_testᴛwriterFunc {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (nint, error) Write(this writerFunc f, slice<byte> p) => http_internal_test_package.Write⁔(f, p);
}
// </MethodForwarders>
