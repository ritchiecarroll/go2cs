// go2cs metadata anchor for a production-reference test project: the test assembly
// REFERENCES the colocated production project instead of
// recompiling its sources, so the production assembly is the single identity for the
// production types and no production class partial may be declared here. The first —
// and only — class is the test metadata class the go2cs-gen generators anchor
// generated adapters and partials to.
global using static global::go.net.http_package;
global using static global::go.net.http_internal_test_package;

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
using static global::go.net.http_test_package;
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
[assembly: GoImplement<RecordingJar, go.net.http_package.CookieJar>(Pointer = true)]
[assembly: GoImplement<TestH12_RequestContentLength_Unknown_type, io_package.Reader>(Promoted = true)]
[assembly: GoImplement<TestH12_RequestContentLength_Unknown_type, io_package.Reader>]
[assembly: GoImplement<TestJar, go.net.http_package.CookieJar>(Pointer = true)]
[assembly: GoImplement<TestNewRequestContentLength_type, io_package.Reader>(Promoted = true)]
[assembly: GoImplement<TestNewRequestContentLength_type, io_package.Reader>]
[assembly: GoImplement<TestServerConnectionReuse_req, io_package.ReadCloser>(Promoted = true)]
[assembly: GoImplement<TestServerConnectionReuse_req, io_package.ReadCloser>]
[assembly: GoImplement<apiHandler, go.net.http_package.Handler>]
[assembly: GoImplement<blockingRemoteAddrConn, net_package.Conn>(Pointer = true)]
[assembly: GoImplement<blockingRemoteAddrListener, net_package.Listener>(Pointer = true)]
[assembly: GoImplement<bodyCloser, io_package.ReadCloser>(Pointer = true)]
[assembly: GoImplement<bodyLimitReader, io_package.Reader>(Pointer = true)]
[assembly: GoImplement<breakableConn, net_package.Conn>(Pointer = true)]
[assembly: GoImplement<bufio_package.ReadWriter, io_package.Reader>(Pointer = true)]
[assembly: GoImplement<bufio_package.ReadWriter, io_package.Writer>(Pointer = true)]
[assembly: GoImplement<bufio_package.Reader, io_package.Reader>(Pointer = true)]
[assembly: GoImplement<byteAtATimeReader, io_package.Reader>(Pointer = true)]
[assembly: GoImplement<byteFromChanReader, io_package.Reader>]
[assembly: GoImplement<bytes_package.Buffer, io_package.Reader>(Pointer = true)]
[assembly: GoImplement<bytes_package.Buffer, io_package.Writer>(Pointer = true)]
[assembly: GoImplement<bytes_package.Reader, io_package.ReadSeeker>(Pointer = true)]
[assembly: GoImplement<bytes_package.Reader, io_package.Reader>(Pointer = true)]
[assembly: GoImplement<cancelProto, go.net.http_package.RoundTripper>]
[assembly: GoImplement<cancelableTimeoutContext, context_package.Context>(Promoted = true)]
[assembly: GoImplement<cancelableTimeoutContext, context_package.Context>]
[assembly: GoImplement<closeWriteTestConn, io_package.Reader>(Promoted = true)]
[assembly: GoImplement<closeWriteTestConn, io_package.Writer>(Promoted = true)]
[assembly: GoImplement<closeWriteTestConn, net_package.Conn>(Pointer = true)]
[assembly: GoImplement<closerFunc, io_package.Closer>]
[assembly: GoImplement<countCloseListener, net_package.Listener>(Pointer = true)]
[assembly: GoImplement<countCloseReader, io_package.Reader>(Promoted = true)]
[assembly: GoImplement<countCloseReader, io_package.Reader>]
[assembly: GoImplement<countedConn, net_package.Conn>(Pointer = true)]
[assembly: GoImplement<countedConn, net_package.Conn>(Promoted = true)]
[assembly: GoImplement<countedContext, context_package.Context>(Pointer = true)]
[assembly: GoImplement<countedContext, context_package.Context>(Promoted = true)]
[assembly: GoImplement<delayedEOFReader, io_package.Reader>]
[assembly: GoImplement<doneContext, context_package.Context>(Promoted = true)]
[assembly: GoImplement<doneContext, context_package.Context>]
[assembly: GoImplement<dotFileHidingFile, go.net.http_package.File>(Promoted = true)]
[assembly: GoImplement<dotFileHidingFile, go.net.http_package.File>]
[assembly: GoImplement<dotFileHidingFileSystem, go.net.http_package.FileSystem>(Promoted = true)]
[assembly: GoImplement<dotFileHidingFileSystem, go.net.http_package.FileSystem>]
[assembly: GoImplement<dummyAddr, net_package.Addr>]
[assembly: GoImplement<eofListenerNotComparable, net_package.Listener>]
[assembly: GoImplement<eofReaderFunc, io_package.Reader>]
[assembly: GoImplement<errorListener, net_package.Listener>(Pointer = true)]
[assembly: GoImplement<fakeConnectionStateConn, net_package.Conn>(Pointer = true)]
[assembly: GoImplement<fakeConnectionStateConn, net_package.Conn>(Promoted = true)]
[assembly: GoImplement<fakeFS, go.net.http_package.FileSystem>(Pointer = true)]
[assembly: GoImplement<fakeFS, go.net.http_package.FileSystem>]
[assembly: GoImplement<fakeFile, go.net.http_package.File>(Pointer = true)]
[assembly: GoImplement<fakeFile, io_package.ReadSeeker>(Promoted = true)]
[assembly: GoImplement<fakeFileInfo, go.io.fs_package.FileInfo>(Pointer = true)]
[assembly: GoImplement<fakeNetConn, io_package.Reader>(Pointer = true)]
[assembly: GoImplement<fakeNetConn, net_package.Conn>(Pointer = true)]
[assembly: GoImplement<fakeNetListener, net_package.Listener>(Pointer = true)]
[assembly: GoImplement<fileServerCleanPathDir, go.net.http_package.FileSystem>]
[assembly: GoImplement<fooProto, go.net.http_package.RoundTripper>]
[assembly: GoImplement<funcConn, net_package.Conn>(Pointer = true)]
[assembly: GoImplement<funcConn, net_package.Conn>(Promoted = true)]
[assembly: GoImplement<funcConn, net_package.Conn>]
[assembly: GoImplement<funcRoundTripper, go.net.http_package.RoundTripper>]
[assembly: GoImplement<funcWriter, io_package.Writer>]
[assembly: GoImplement<global::go.net.http_package.Dir, global::go.net.http_package.FileSystem>]
[assembly: GoImplement<global::go.net.http_package.HandlerFunc, global::go.net.http_package.Handler>]
[assembly: GoImplement<global::go.net.http_package.ResponseWriter, io_package.Writer>]
[assembly: GoImplement<global::go.net.http_package.http2StreamError, error>]
[assembly: GoImplement<global::go.net.http_package.http2noCachedConnError, error>]
[assembly: GoImplement<global::go.net.http_package.noBody, io_package.ReadCloser>]
[assembly: GoImplement<global::go.net.http_package.nothingWrittenError, error>]
[assembly: GoImplement<global::go.net.http_package.transportReadFromServerError, error>]
[assembly: GoImplement<go.compress.gzip_package.Reader, io_package.Reader>(Pointer = true)]
[assembly: GoImplement<go.compress.gzip_package.Writer, io_package.Writer>(Pointer = true)]
[assembly: GoImplement<go.crypto.tls_package.Conn, io_package.Reader>(Pointer = true)]
[assembly: GoImplement<go.crypto.tls_package.Conn, io_package.Writer>(Pointer = true)]
[assembly: GoImplement<go.net.http.cookiejar_package.Jar, go.net.http_package.CookieJar>(Pointer = true)]
[assembly: GoImplement<go.net.http.httptest_package.ResponseRecorder, go.net.http_package.ResponseWriter>(Pointer = true)]
[assembly: GoImplement<go.net.http_package.noBody, io_package.Reader>]
[assembly: GoImplement<go.net.http_test_package.delegateReader, io_package.Reader>(Pointer = true)]
[assembly: GoImplement<go.net.http_test_package.dumpConn, io_package.Reader>(Promoted = true)]
[assembly: GoImplement<go.net.http_test_package.dumpConn, io_package.Writer>(Promoted = true)]
[assembly: GoImplement<go.net.http_test_package.dumpConn, net_package.Conn>(Pointer = true)]
[assembly: GoImplement<go.net.http_test_package.roundTripFunc, go.net.http_package.RoundTripper>]
[assembly: GoImplement<go.testing.fstest_package.MapFS, go.io.fs_package.FS>]
[assembly: GoImplement<gzipResponseWriter, go.net.http_package.ResponseWriter>(Promoted = true)]
[assembly: GoImplement<gzipResponseWriter, go.net.http_package.ResponseWriter>]
[assembly: GoImplement<http09Writer, go.net.http_package.ResponseWriter>(Pointer = true)]
[assembly: GoImplement<http09Writer, io_package.Writer>(Promoted = true)]
[assembly: GoImplement<infiniteReader, io_package.Reader>(Pointer = true)]
[assembly: GoImplement<issue12991FS, go.net.http_package.FileSystem>]
[assembly: GoImplement<issue12991File, go.net.http_package.File>(Promoted = true)]
[assembly: GoImplement<issue12991File, go.net.http_package.File>]
[assembly: GoImplement<issue15577Tripper, go.net.http_package.RoundTripper>]
[assembly: GoImplement<issue18239Body, io_package.Reader>]
[assembly: GoImplement<issue40382Body, io_package.Reader>(Pointer = true)]
[assembly: GoImplement<lockedBytesBuffer, io_package.Writer>(Pointer = true)]
[assembly: GoImplement<logWrites, io_package.Writer>]
[assembly: GoImplement<logWritesConn, net_package.Conn>(Pointer = true)]
[assembly: GoImplement<net_package.Conn, io_package.Reader>]
[assembly: GoImplement<net_package.Conn, io_package.Writer>]
[assembly: GoImplement<neverEnding, io_package.Reader>]
[assembly: GoImplement<nilBodyRoundTripper, go.net.http_package.RoundTripper>]
[assembly: GoImplement<noteCloseConn, net_package.Conn>(Promoted = true)]
[assembly: GoImplement<noteCloseConn, net_package.Conn>]
[assembly: GoImplement<oneConnListener, net_package.Listener>(Pointer = true)]
[assembly: GoImplement<os_package.File, io_package.ReadSeeker>(Pointer = true)]
[assembly: GoImplement<os_package.File, io_package.Reader>(Pointer = true)]
[assembly: GoImplement<panicOnSeek, io_package.ReadSeeker>(Promoted = true)]
[assembly: GoImplement<panicOnSeek, io_package.ReadSeeker>]
[assembly: GoImplement<recordingTransport, go.net.http_package.RoundTripper>(Pointer = true)]
[assembly: GoImplement<repeatReader, io_package.Reader>(Pointer = true)]
[assembly: GoImplement<responseWriterJustWriter, go.net.http_package.ResponseWriter>]
[assembly: GoImplement<responseWriterJustWriter, io_package.Writer>(Promoted = true)]
[assembly: GoImplement<roundTripperGetBody, go.net.http_package.RoundTripper>(Pointer = true)]
[assembly: GoImplement<roundTripperWithCloseIdle, go.net.http_package.RoundTripper>]
[assembly: GoImplement<roundTripperWithoutCloseIdle, go.net.http_package.RoundTripper>]
[assembly: GoImplement<rwTestConn, io_package.Reader>(Promoted = true)]
[assembly: GoImplement<rwTestConn, io_package.Writer>(Promoted = true)]
[assembly: GoImplement<rwTestConn, net_package.Conn>(Pointer = true)]
[assembly: GoImplement<slowTestConn, net_package.Conn>(Pointer = true)]
[assembly: GoImplement<slurpResult, io_package.ReadCloser>(Promoted = true)]
[assembly: GoImplement<slurpResult, io_package.ReadCloser>]
[assembly: GoImplement<stringHandler, go.net.http_package.Handler>]
[assembly: GoImplement<strings_package.Builder, io_package.Writer>(Pointer = true)]
[assembly: GoImplement<strings_package.Reader, io_package.ReadSeeker>(Pointer = true)]
[assembly: GoImplement<strings_package.Reader, io_package.Reader>(Pointer = true)]
[assembly: GoImplement<strings_package.Reader, io_package.ReaderAt>(Pointer = true)]
[assembly: GoImplement<terrorWriter, io_package.Writer>]
[assembly: GoImplement<testCloseConn, net_package.Conn>(Pointer = true)]
[assembly: GoImplement<testConn, net_package.Conn>(Pointer = true)]
[assembly: GoImplement<testContentTypeWithVariousSources_readerOnly, io_package.Reader>(Promoted = true)]
[assembly: GoImplement<testContentTypeWithVariousSources_readerOnly, io_package.Reader>]
[assembly: GoImplement<testErrorReader, io_package.Reader>]
[assembly: GoImplement<testFileSystem, go.net.http_package.FileSystem>(Pointer = true)]
[assembly: GoImplement<testHeadResponses_src, io_package.Reader>(Promoted = true)]
[assembly: GoImplement<testHeadResponses_src, io_package.Reader>]
[assembly: GoImplement<testLogWriter, io_package.Writer>]
[assembly: GoImplement<testMockTCPConn, net_package.Conn>(Pointer = true)]
[assembly: GoImplement<testRoundTripper, go.net.http_package.RoundTripper>]
[assembly: GoImplement<testServerExpect_type, io_package.Closer>(Promoted = true)]
[assembly: GoImplement<testServerExpect_type, io_package.WriteCloser>]
[assembly: GoImplement<testServerExpect_type, io_package.Writer>(Promoted = true)]
[assembly: GoImplement<testTransportClosesBodyOnError_body, io_package.Closer>(Promoted = true)]
[assembly: GoImplement<testTransportClosesBodyOnError_body, io_package.Reader>(Promoted = true)]
[assembly: GoImplement<testTransportClosesBodyOnError_body, io_package.Reader>]
[assembly: GoImplement<testing_package.B, testing_package.TB>(Pointer = true)]
[assembly: GoImplement<testing_package.T, testing_package.TB>(Pointer = true)]
[assembly: GoImplement<tlogWriter, io_package.Writer>]
[assembly: GoImplement<trackLastConnListener, net_package.Listener>(Promoted = true)]
[assembly: GoImplement<trackLastConnListener, net_package.Listener>]
[assembly: GoImplement<transportDialTesterConn, net_package.Conn>(Pointer = true)]
[assembly: GoImplement<wgReadCloser, io_package.ReadCloser>(Pointer = true)]
[assembly: GoImplement<wgReadCloser, io_package.Reader>(Promoted = true)]
[assembly: GoImplement<wrapWriter, go.net.http_package.ResponseWriter>(Promoted = true)]
[assembly: GoImplement<wrapWriter, go.net.http_package.ResponseWriter>]
[assembly: GoImplement<writeCountingConn, net_package.Conn>(Pointer = true)]
[assembly: GoImplement<writerFuncConn, net_package.Conn>(Pointer = true)]
[assembly: GoImplement<writerFuncConn, net_package.Conn>(Promoted = true)]
// </InterfaceImplementations>

// <ImplicitConversions>
// </ImplicitConversions>

// The struct types whose fields this package reaches through a pointer, as Go spells it, `p.f`:
// go2cs-gen emits a field property on the pointer for each of their fields.
[assembly: GoFieldAccess(typeof(RecordingJar))]
[assembly: GoFieldAccess(typeof(TestRedirectContentTypeAndBody_ctHeader))]
[assembly: GoFieldAccess(typeof(asyncResult<>))]
[assembly: GoFieldAccess(typeof(blockingRemoteAddrConn))]
[assembly: GoFieldAccess(typeof(bodyLimitReader))]
[assembly: GoFieldAccess(typeof(bufio_package.ReadWriter))]
[assembly: GoFieldAccess(typeof(clientServerTest))]
[assembly: GoFieldAccess(typeof(contextCounter))]
[assembly: GoFieldAccess(typeof(countCloseListener))]
[assembly: GoFieldAccess(typeof(countedConn))]
[assembly: GoFieldAccess(typeof(countedContext))]
[assembly: GoFieldAccess(typeof(countingDialer))]
[assembly: GoFieldAccess(typeof(deadlineContext))]
[assembly: GoFieldAccess(typeof(fakeFileInfo))]
[assembly: GoFieldAccess(typeof(fakeNetConn))]
[assembly: GoFieldAccess(typeof(fakeNetConnHalf))]
[assembly: GoFieldAccess(typeof(fakeNetListener))]
[assembly: GoFieldAccess(typeof(global::go.net.http_package.Cookie))]
[assembly: GoFieldAccess(typeof(global::go.net.http_package.Request))]
[assembly: GoFieldAccess(typeof(global::go.net.http_package.Response))]
[assembly: GoFieldAccess(typeof(global::go.net.http_package.Transport))]
[assembly: GoFieldAccess(typeof(global::go.net.http_package.conn))]
[assembly: GoFieldAccess(typeof(global::go.net.http_package.http2Transport))]
[assembly: GoFieldAccess(typeof(global::go.net.http_package.http2clientConnPool))]
[assembly: GoFieldAccess(typeof(global::go.net.http_package.pattern))]
[assembly: GoFieldAccess(typeof(global::go.net.http_package.persistConn))]
[assembly: GoFieldAccess(typeof(global::go.net.http_package.response))]
[assembly: GoFieldAccess(typeof(global::go.net.http_package.routingNode))]
[assembly: GoFieldAccess(typeof(go.crypto.tls_package.Config))]
[assembly: GoFieldAccess(typeof(go.crypto.tls_package.ConnectionState))]
[assembly: GoFieldAccess(typeof(go.mime.multipart_package.FileHeader))]
[assembly: GoFieldAccess(typeof(go.mime.multipart_package.Part))]
[assembly: GoFieldAccess(typeof(go.net.http.httptest_package.ResponseRecorder))]
[assembly: GoFieldAccess(typeof(go.net.http.httptest_package.Server))]
[assembly: GoFieldAccess(typeof(go.net.http.httptrace_package.ClientTrace))]
[assembly: GoFieldAccess(typeof(go.net.http.httputil_package.ReverseProxy))]
[assembly: GoFieldAccess(typeof(go.net.http_package.Client))]
[assembly: GoFieldAccess(typeof(go.net.http_package.Cookie))]
[assembly: GoFieldAccess(typeof(go.net.http_package.HTTP2Config))]
[assembly: GoFieldAccess(typeof(go.net.http_package.MaxBytesError))]
[assembly: GoFieldAccess(typeof(go.net.http_package.Request))]
[assembly: GoFieldAccess(typeof(go.net.http_package.Response))]
[assembly: GoFieldAccess(typeof(go.net.http_package.Server))]
[assembly: GoFieldAccess(typeof(go.net.http_package.Transport))]
[assembly: GoFieldAccess(typeof(go.net.http_test_package.delegateReader))]
[assembly: GoFieldAccess(typeof(go.net.url_package.Error))]
[assembly: GoFieldAccess(typeof(go.net.url_package.URL))]
[assembly: GoFieldAccess(typeof(go.os.exec_package.Cmd))]
[assembly: GoFieldAccess(typeof(go.testing.fstest_package.MapFile))]
[assembly: GoFieldAccess(typeof(handlerTest))]
[assembly: GoFieldAccess(typeof(http1TestConn))]
[assembly: GoFieldAccess(typeof(io_package.LimitedReader))]
[assembly: GoFieldAccess(typeof(issue40382Body))]
[assembly: GoFieldAccess(typeof(logWritesConn))]
[assembly: GoFieldAccess(typeof(oneConnListener))]
[assembly: GoFieldAccess(typeof(recordingTransport))]
[assembly: GoFieldAccess(typeof(rwTestConn))]
[assembly: GoFieldAccess(typeof(slowTestConn))]
[assembly: GoFieldAccess(typeof(testConn))]
[assembly: GoFieldAccess(typeof(testContentEncodingNoSniffing_setting))]
[assembly: GoFieldAccess(typeof(testMockTCPConn))]
[assembly: GoFieldAccess(typeof(testServerConnState_stateLog))]
[assembly: GoFieldAccess(typeof(time_package.Timer))]
[assembly: GoFieldAccess(typeof(transport100ContinueTest))]
[assembly: GoFieldAccess(typeof(transportDialTester))]
[assembly: GoFieldAccess(typeof(transportDialTesterConn))]
[assembly: GoFieldAccess(typeof(transportDialTesterRoundTrip))]

// Go source positions are recorded here, one `GoPositionMap` attribute per converted
// source file in this compilation, so that `runtime.Caller` and the tracebacks built on it
// can name the GO file and line a frame was converted from rather than the emitted C# one.
// Each record carries the Go file's identity and an encoded C#-line to Go-line table
// TOGETHER: a frame either has a record and reports a position that exists in the Go tree,
// or has none - golib, the BCL and hand-written conversions - and reports its own C# position.

// <GoSourcePositionMaps>
[assembly: GoPositionMap("net/http/alpn_test.go", "alpn_test.cs", "ACEogoKCgoKClIKUgqampoK2goKCgpSCgpSC3IKCgtySpoKCgoKC3IKCgoKCgpSCgoKUgqYACQiigoKClIKCgpSCgoKCggAHEII=", "23-34:1")]
[assembly: GoPositionMap("net/http/async_test.go", "async_test.cs", "AAwYAAcYwqaSgqKCgqiSgqqipKSC", "28-31:1", "", "", "31:21")]
[assembly: GoPositionMap("net/http/client_test.go", "client_test.cs", "AChEgoKqwoKCgoKClIKCgoKUlILKwoKUgoKCgoKUgoKAgsjSgoKCgpSCAAsQooLmgoKCgoKCgoKUgpSClAAKBIKCgpSCgoKUgpSClIKUgpSClAATBIKCgpSCgoKCgpSClIKUgpSAkqSCpoKCgIKkgoKUgIKklAARAoKCgpSCkqaCgpSmgoKAksiCgJLIgoKAksiCgoCStoKCgoKCgpSCgpSCgoCSpIKUgJLIgoKCgpSClIKmgoKClIKUgoK6gMKCgqaCgpKCtKS2goKCgpSCAAkUggALGAAXMIKS+IIACRQAFSyCkgAQCIKIgoKCgoKClIKCgoKCgoKCgqaCgpS4goKCkoKUgpSCpoKClIKUgoK4ooKCgpSCgpSCgrgACwKCgoKCgpSCgriCgoKUlIKClIKUgoKClIKUmJDigoKCgoKClIKClIKClILegAAIAoKCgoKUkoKUgoKCgpSCgpSCuNyCgpSCgpSCuOKCgoKCuIKClIKCgpSCgoKClJSCAAgGgoKCgoKCgpSCpIKkgqSCpIKCpIKCkgAIErKCgoKUgpSygoKmgoKCgoKCgoKCgpSCtoKCgpSCgoKCgqaCygARAoKCgoKUgoKmgoKCloKClIKClIKMggAKFoKmgoKmsoKCgpSCgoKSgoKCuIKCgpSCgoKCgpSClIKCpoKCggAkEoKCqpCCgqaCgoKClJSClIKClIKmgoKClIK4ggAJBIKClIKC2oKyuIKCgoKUgriCggALCIKCgoKCgpSClJSC1IKCgoK4goKCuILUgpKCgqSCgoKClIKmgoIAAxoACQL0goKmgoKCloKClKaC5IKCpoKCgoKWgoKUgoKUgpSasgAJBIKSlIKCuoDSgoKCpgAEEIKCgoKUgpSCgpSCygAIAoKCgoKCgoKClIKCgqamkoKClJKCgoKUgvSCgoKUgoKUgpSClIKUgoKCgoKUgoKmlAAJBIKCgqaCgoKUgoKUgpSClIKUgoKCgoKUgoKmlvSCggAVNLKigoLuAAoCoqqCgoKClIKCgpSUlIKCggAJFIKCgqaUgpSClIKCgoKCgoKUgpSClKaCgoKCpoKUgpSCgoKClIKUgoKUprqA4oKCkgAIEpCkgoKCgpSClIKClIKUgpSCgpSUmJCCgoKUkoKUlIKCgoKClIKCgpSWgIKCgqaCgoKClIKUgrjygoKSgoK4goKUgoKCpoLWtoLWtoLugoL2ggAYOIKCgpSCgpSCggAJEoLK6JLKrrAAGAKCmIKCAAcQgpSClKaSlJSCgu6ClKaCgoKCgoKClIKClIKUmKIACQSCgoKCgoKAguyktLS0tLaUgqiCgoKCgoKUgoKUlIIADQSCgoKCgoKClIKCypSSgoKCgoKClIKWgAAOApSCgoKUkoKClpKCgoK2goKClILGgoKClIK0goKClIK0graCgoKUgoKCgoKUgoKUgpSWgMKCgoKClKaSgpSCpO6CgrTcgoKCtNyCgrQAChKCpoK4goKUgoKCgoKCgoKCgoKUgoKU9pIAHkaCgoKClIKCgpSCgtziggAlVJSSgqaCsqKCpoKCgqaikpSmpoKCgqYADBqCgqaCgqqQ4oKCgpSCgpSCyoKClJSCgoKUgoKUgoKC3IKCgpSCuoD0goKCgpSClIKUgoKUlIKCkoKUgoKUgoKUgpSAggAMEqKClNq4gsSCgpSCgpSCgoLcggAJBoKmgoKClJSmqpCygoKmlIKSgoKCpJKUpIKCgqaUgoKCgpSAgqSAgqSClOyCAAsQgpSCgqaClJKCuIKCgpSWgIKCgsqCgoKClIKClAAMGoKUpIKkgpSC+KKClKbCgoKSgoK4goKCgqKCgoKCgpSClPi4koKCgoI=", "192-205:1;236-240:2;288-290:1;294-302:2;358-360:1;397-399:1;408-433:1;439-439:2;482-490:1;493-498:2;521-538:1;523-526:1.1;546-549:1;590-595:1;707-716:1;720-722:2;768-774:1;817-818:1;821-827:2;853-855:1;904-908:1;921-921:1;955-957:1;962-964:2;976-978:1;984-986:2;1007-1007:1;1019-1023:1;1054-1070:1;1189-1195:1;1206-1226:1;1303-1305:1;1313-1313:2;1349-1352:1;1372-1374:1;1393-1398:1;1498-1498:1;1516-1533:1;1534-1536:2;1540-1552:3;1579-1602:1;1606-1608:2;1628-1641:1;1661-1665:1;1675-1707:2;1732-1738:1;1740-1795:2;1922-1925:1;1929-1932:2;1940-1948:3;1944-1946:3.1;1983-1990:1;2035-2051:1;2100-2102:1;2119-2128:1;2137-2139:1;2144-2178:2;2204-2208:1;2220-2222:1;2275-2280:1;2286-2295:2", "", "1494=Error/1/1/1;1829=NewReader/1/1/3,NopCloser/1/1/3;2679=StatusText/1/1/2", "1676:17", "1633:61,1634:9,2703:70,2704:9")]
[assembly: GoPositionMap("net/http/clientconn_test.go", "clientconn_test.cs", "ABgkgoKCpoKygpTIgoKCgpSCgpSmpoKmgoKmgoKCgpSClKKCpILCgpSSlIKogIKCgsqClKSCgriCgpSAkqSAktqAgsyQgoKCuLyCgoKSgoKCgpSUlJSAkqSAksqAgoKCyoKCgpSmkgAODKIABRLcgoKCgu6CgoKU3IKSgoKCpoKmAAcQgoKClIKmgoIACAqSkoKCooK4goKClIKUgoCCpIKAkraCyoKmgoCSpICSpIKmgJKkgJKkgriCgqYABBCQgoKCgpKClILKgoKCgpKCgoKCgpS4goCSpICStoKCgpI=", "20-22:1;69-69:1;76-78:2;86-90:1;125-129:1;139-148:2;163-167:1;193-195:1;199-206:2;210-217:3;221-232:4;223-229:4.1;233-235:5;241-249:6;250-254:7;258-323:8;259-322:8.1;262-266:8.1.1;270-272:8.1.2;334-337:1;338-342:2;348-357:3", "", "", "40:17,310:29")]
[assembly: GoPositionMap("net/http/clientserver_test.go", "clientserver_test.cs", "AEFsgpSklNwABx4ADQKCgoKClIKC2Mi0xLaAgqSCkoKClIKUAAQQ0oKCAA4egoKmooKClIKCgpSmgoKUtoKmgoK4AAEgABECgpTclICCgoK4krq2goKCpoKUtLTEyILGlLS0grSCgrSkgoKCgqaCpoKCgqaSlO6CggAICJKCkoKmkoIADwiiioKCgoKCgoKClIKClIK0grSCpIKUgrjCgoKCgoKCpoKClIKClIKClIKUgpQADRyCgpSmgoKCkoKkgoKClIKCgqaAgoK2goKUgoKCpoKUgIKCgqSUooKCgoKCAAgS1KKClJSUgsqCtIKUgrqSAAoOgqbKgqaCgtyCtoKClIKCAAgIgoLIgoKCyIKCgsiCgoKCyIKmgpTKgqaClMqClIKmgoKClIKUggAFGNCCgoKSgoKCgoKCgqaCuIKClJSCgpQACQiilIKUgoKCyoKktoKCAAUSoIKCgoKCgqaSgoKUgpSCgpSClNSClIIACAqCpoIACgaC5oKUgrySAAUQkOKCgoKigoKCgpSUgoKUgoKUgriCgoKUlJSCgoKUgpSWgAAKAoKCgoKUgpSClILugqS4priCgoKUgrqSgqaCggAZCIKCgoKUgoLugoKmgoKmpoLcgpSCpoKCpoDKtoKmgMrKgMKCgoKUgoKUgoKCuAAOAoKCgoKCgpSSgoKClIKUgpSSgsqUgoKUkoKCgpSCgoKUgpSU0oKCkqaCgqYAEy6CgoKClIKCgpSClILKAA0CgoKmgoKUpgAHEtjY2MiCgoKCgoKUgoKCgpSCyoKCgoLKgoKSgoKmgoKUlNyCgpSUgoKCgpSClIKUgpTWpIKClJSClIKUgrqSlIKClKSkgraCgoKUgoCSpoCCpKSUgoKCgoKygoKmgoKCgqaCgoKUgpSClIKCgoKUgriCgoKClJSUlIL2koKAkoD2goKCgriCooKCgJKCgpSClIKmgrSk2tKCgpSUAAocgoKSgpSCgoKCgoKUgqTogoKCABAKgoKAkoCAkoAACwaClIKUgoKygpQACAiUpIKClIKCgoKUgpSCgoKUlJKCgoKUlIKClJSCgpSUlO6igoIACAiSlIKCgqaClIKCgpSClILegNKCgpSSgoKUgoKClJSCgoKCAAgSgoIACQqCgqaCgoK4lIKClIKCgoKUgoKUlAAMAoKCgoKCgpSCgpSClIKClICCpICCyILUgoKCgpSCgpSCgpSCkoKClIK40oKCkoKSgoKCgpTKpoKCgoKUgpSCvKKCpoIACQSCgoKCgoKCgoKUgoKCgoKkgoKUgoKClJK4ppSCgoKUgpSUgvSCgoK4goKUgoKSpoKCgoKigoKSgoKUpoKClIKCgoKUgpS0pLSC6KYACQaSlIKmgoKCpoKUygAKAoKCgoKSlIKCgpSSgoKUgoKClICSpJQACwKCgoKClIKCgpSUgpSmgpSCpoKCyoKUgoLKgrSUgpS0gra2lKaUgoKUlIKCpoKClA==", "95-97:1;110-119:2;115-117:2.1;127-131:1;128-130:1.1;174-176:1;214-218:1;215-217:1.1;278-280:2;296-300:1;297-299:1.1;301-305:2;302-304:2.1;313-318:1;348-352:1;482-483:1;490-492:1;499-504:1;509-509:1;517-519:1;523-525:1;529-532:1;536-539:1;543-547:1;553-558:1;565-570:1;576-579:1;580-592:2;605-619:1;637-645:1;652-652:1;654-659:2;668-674:1;694-697:1;702-702:1;706-706:1;710-710:1;715-718:1;719-721:2;722-726:3;736-742:1;780-797:1;801-803:2;805-807:3;825-827:1;830-832:1;837-853:1;907-909:1;925-954:1;930-940:1.1;942-952:1.2;974-976:1;1028-1030:1;1032-1037:2;1044-1044:3;1048-1048:4;1052-1052:5;1056-1056:6;1060-1060:7;1086-1090:1;1087-1089:1.1;1095-1099:1;1161-1163:1;1171-1180:2;1178-1178:2.1;1194-1213:3;1246-1249:1;1247-1247:1.1;1248-1248:1.2;1252-1257:1;1260-1274:2;1263-1263:2.1;1287-1289:1;1308-1311:2;1336-1340:1;1337-1337:1.1;1338-1338:1.2;1339-1339:1.3;1350-1359:1;1359-1361:2;1375-1379:3;1382-1403:4;1420-1425:1;1426-1441:2;1448-1450:1;1451-1462:2;1490-1492:1;1515-1521:1;1545-1556:1;1572-1590:1;1574-1588:1.1;1606-1608:1;1615-1628:1;1628-1630:2;1664-1668:1;1676-1678:2;1684-1694:3;1727-1730:1;1731-1736:2;1737-1742:3;1749-1758:1;1778-1792:1;1794-1806:2;1808-1816:3;1820-1838:4", "", "564=NewReader/1/1/1,NopCloser/1/1/1;584=run/1/1/4;596=run/1/1/5;605=run/1/1/8;626=run/1/1/2;637=run/1/1/2;644=run/1/1/3;652=run/1/1/3;660=run/1/1/4;669=run/1/1/8;681=run/1/1/8;693=run/1/1/18;763=run/1/1/10;777=run/1/1/10;827=run/1/1/5;864=run/1/1/13;959=Get/1/2/2,Get/2/2/3;967=NewReader/1/1/4;1270=Invoke/1/1/6;1527=Invoke/1/1/14;1746=run/1/1/23;2128=run/1/1/17", "900:17,1655:17,1938:21,2073:19", "1940:58,1941:13")]
[assembly: GoPositionMap("net/http/csrf_test.go", "csrf_test.cs", "ABAgkoKCgqaCABAGgoKUABAusqKCgpSCpoKUggAQDIKCgoKUlAAGGLKigoKCpoKUggAeDIKCgoKCgoKCgpQAGDyyooKCgqaClIIACwyClJSClIKUgqaCgpSUgpSCpoKmlIKUgqaUgpSClIIACQiClAAOJrKigoIACwyCgpSCgpSClIKmgoLCgoKCgpSmgoKClIKUggAMCIKCgoKUgqQACCCykoKClIKUgpSCgoKUgoKUlA==", "55-70:1;95-108:1;154-167:1;186-189:1;248-253:1;274-281:1;323-343:1", "", "", "350:21")]
[assembly: GoPositionMap("net/http/example_filesystem_test.go", "example_filesystem_test.cs", "ABAksoKCgqYACRjigoKCpoKUAAkYsoKmgoKUpoKCgg==")]
[assembly: GoPositionMap("net/http/example_test.go", "example_test.cs", "AB0kgoKCgoKUgoKCpoKCgoKCgpSCguaCgoKUgoKClIKU5pQACAa4prja1IKCgqaCgpQAGQyigsqClIKUgoKCuIKUgpKCgqaUlKaAlLYACgaCgriCggAIBqaCpoIACgaCgpSCpoKU1oKCAAkIgqamlKaCyoKUpoKmgoKUgoKClOaClIKmAAgS", "19-41:1;86-94:1;101-116:1;123-134:1;145-147:1;158-160:1;167-169:1;170-172:2;181-183:1;229-231:1", "", "324=NewCrossOriginProtection/1/1/6,Handler/1/1/6")]
[assembly: GoPositionMap("net/http/fs_test.go", "fs_test.cs", "ADpcABk6AA4CgoKUlJSCgqiSgoLuAAgSgoKCyoKCgpSSuIKCgoKUgoKUgpSCgoKUgoKUgoKCgoKUgqaCgoKClIKClIKClICCgqSCgoKCgpSCkpSCgoKUgoKmgoIADAyCAAsegoKCgpSCgoIACAySgoKCgoKC+pK4goKCgoKClIKC+gAFEMKClIKCgpSCkgAIEoIADAaCgoKSgqTOgoKCgoKCppQADAKCgoIACBaCgoL6toKCgoKClIKClIKClIKUuAAIAoKCgoIAECaUgoKUlIKClIKClJSCgoK4AAsCgoKAgqSCkoKClIKClIKUgIKkgIIAFAiCgpSCgpSSgoKUgoKClIKUgoKCgoKCuIKC5oKCgoKClIKCgoKmAAgCgoKCpMaklJKCgpSClJSCgqbigoKUgoKUgoKCuIKCgpSCgpSCgrqAwoKCgpSCgpSCgryQgoKCggAIEpSCgpSCgryQ8oKCgoKCAAgSlIKClIKCgpSCgoKUgpSAkraAgqSClIK4AAoCgoKCgpSCtIKkgoKUgoKClIKClIKU3MKCgoKkgoKClIKClIKUlJSygpSCgpSCgoKUgoKCgpSClJSCgpTKgoKUgoLMgoKCuIKClIKCAA0egoKCgoKCgpSmggAJFIKCgoKUlIKClIKmgpTcgoKCgpSClKYACAKCgoKCgsoACBKUgoKUgoKUgpSUgoKmgpSCgoKUgpSmlIKClIKUpoKCgpSmAB4CggAAEJKCgpSClJYAAB4A1QGsA4KCgoKClJKUlJSCpu6CgpSCpoKCgpSCgoKUgJKkgJKkgJLIAAkGkoKCgoKCgoLs2IL0goKClIIAFQiCgpQABxCCkoKCgoKUgoKCgoKClIKClIKCgoKUABEOkoKCgpSCpoKClIKClKaCpoKUgpSUgoKCgoKCgqaCgpSCgpSmgpSCgoKUlKKCgpSCgpQACgqigpSCgoKClIKCgpSCgoKUlpKCgpSCABAKgpSSgpSCgqaCgoKClILIgoKUguyCgqaCAAgGggAEEoKCgoKCgpSCAAgSgoKUlAAMCoIACRyCgoLOovSClAAKHrKigoKUgoKClICSpIKCgpSAkuyClIKUgoLuAAkUgoKCgpSCgoKUgoKUgpSSAAgKgoKCpoKkgoKUgoKUgpSClIKCgqaSlKSCgpSCgpSClIKUAA0cgoKmkoKCkoKCpIKClIKClIKUgu6CpoKCgrqA4oKCgqSCgpSSlIKUkqaSuIKClIIAFgaCgpSCkoKCgoKCgoKUpIKClJSCgoKmgpSCgpSUgJKkgJKkgJKkgJKkgJKkgJKkgJKkgJKkgJKkgJKk", "77-79:1;305-308:1;431-442:1;459-472:1;488-495:1;504-513:1;514-523:2;531-533:1;547-549:1;564-566:1;581-593:1;608-622:1;668-686:1;929-938:1;1248-1255:1;1249-1251:1.1;1252-1254:1.2;1270-1276:1;1392-1394:1;1404-1411:1;1405-1407:1.1;1406-1406:1.1.1;1408-1410:1.2;1409-1409:1.2.1;1426-1446:1;1427-1445:1.1;1543-1564:1;1646-1648:1;1684-1689:1;1725-1737:1;1739-1741:2;1743-1745:3;1749-1751:1;1752-1754:2;1761-1770:1;1788-1793:2", "", "411=Unix/1/1/2,UTC/1/1/2;1141=UTC/1/7/10,Format/1/7/10,UTC/2/7/18,Format/2/7/18,UTC/3/7/28,Format/3/7/28,Date/1/3/121,Date/2/3/133,Date/3/3/144,NewReader/1/1/155,Unix/1/1/156,UTC/4/7/198,Format/4/7/198,UTC/5/7/202,Format/5/7/202,Add/1/1/208,UTC/6/7/208,Format/6/7/208,UTC/7/7/211,Format/7/7/211;1374=Base/1/1/1;1492=New/1/1/2;1700=Is/1/1/1;1710=Is/1/1/1", "1363:25,1985:21")]
[assembly: GoPositionMap("net/http/http1_server_test.go", "http1_server_test.cs", "AB8ygoKkgsqokqiS6JKCgoKClJKUgoL+AAcSsoKCkrqSgoKCgoKUqJKCgoKCupKCgoKC", "27-27:1;56-58:1", "", "74=NewReader/1/1/3")]
[assembly: GoPositionMap("net/http/main_test.go", "main_test.cs", "ABUolIKCgoKUABgGooKCgICAgIKCggACGJSCkIKCqJKmpoKCgoKCgoKUgqaUgoKU7LKClIL4goKClIKmyoKCgpTcAAgSlIIABxCCgoKCgoKmgoK4lKqigoKCgoKC", "34-52:1", "", "67=Contains/1/10/1,Contains/2/10/2,Contains/3/10/3,Contains/4/10/4,Contains/5/10/5,Contains/6/10/6,Contains/7/10/8,Contains/8/10/9,Contains/9/10/10,Contains/10/10/11")]
[assembly: GoPositionMap("net/http/netconn_test.go", "netconn_test.cs", "ABUogtyCAA4iggAKDIKClLiigpSCgoKCgoKCgoKUpqKCgoKUgoKmooKCgqaCAAIQ0oKCgoKCgoKCAA8okoKUqqKClKiygpSosoKUgqaosoKmgoKCgpSCgpSCgoKUqJKokqiSgoKokoKokoKqoqaCgoIAGDiCAAcQgqiSABISkoKClLS0tMrWtKTWgsSkpMrWtKTWgsSkpMiigoKmooKUgoKUpqKCgoKUooKCgoKmpqKClIKClJKClAAKGLKCgoKUqLKCpoKmgpSUlIKUgoKUlJKmgoKCgoKC", "440-445:1", "", "23=MustParseAddrPort/1/1/3")]
[assembly: GoPositionMap("net/http/request_test.go", "request_test.cs", "ACc+goKCgvyigpSCgpSCggAUCoKUlIKUgpSClIKUgpSClIKUgpSClIL6koKUgoKClIIACgqCAAoYpMqClLS0AAoOgoK4goKClIIACQqCAAUSgsqCgoKUlIIAGQySAAAi3O6CgqaCgqbugqa4gviCyoKCpoKCggAQCpKOyoKClIK+stSCgriCgqaCgoKClIKUgpSCgpSSgoKUgpK4woKCpIK0tMiCgoKUgoKCAA0IgoKCkvi4goCCpJKCgIKkgsiigoKClJKClKaCkoKmgpSmggAKCJKCgoKUgoLqkoKClIKC7KKCgIKkgIL8ooKAgqSSgIKkyKKCgIKkgIIACQgAKmCCgoKCgqaClKaC+gAOIoKCgoKClIIADwqCgoKUgoKUgoKCpoKCgoIAFQiCgoKClAAXIoKCgpSCAAkKABkygoKCggARJAAFEoKCgoKCgsqCgoKUgoIACAoADyaCgoKCgoIAChaCgqaCgqaCgoKC3IIACQiCgoKClIKCgtyC+IKCgoKUgoLcggAKCIKCgpSClIIACBKClIKCpoKUgoK4goKCgoKCggAHEIIABxCygoKUpoKCuIIACAyigoKCgoKCgoKUgoKUgpSCpgAEEIKCggAPDqKCAESSAYKUlIKmggAJCoKCgriCgoIACwyigoK4lJSClIIACQyigpSCuICSpICSyICSpICSyoCCgqSCgpSCuIIACwqSzoKCgoKUgoKUgoKUgoKUgoKUgoKUggAICoKCgpSClIIACAiCgoKClIKCABEGgoCSpICSpICCtoKCpoKCgoKCgpSCuILEgoKClIKUgoKClIKUAAgKogAKHoKClIKCgriClIKUggAKCoIAKVyykoKClIKmlIKCgpQAE0iigoKCgoKCgoKCAAsYgoKCABEGlAAMGJQADA6UAA4OlAAKEpSqgqaCpoLmgoKCppKCpoKmkpSUooKCgoKmgpSUlIKUgoKmgpKCppSCgoKmguiCgriEkoCSpIKAkgAKCIIAJlCCkoKCgqaCpoKSgoKUlNSCgoLKgpSCgriCkoKClIIAFQSUkoKCgoKCgoKkAA0kgoKUgoKUgoCSpICStg==", "123-138:1;300-308:1;338-348:1;402-406:1;601-605:1;894-914:1;1088-1088:1;1180-1184:1;1309-1327:1;1321-1324:1.1;1457-1460:1;1466-1468:2;1472-1482:1;1573-1583:1;1596-1610:1;1622-1622:1", "", "56=NewReader/1/1/1;86=NewReader/1/1/1;129=NewReader/1/1/1;163=NewReader/1/1/3,NopCloser/1/1/3;220=NopCloser/1/1/3;262=NewReader/1/1/3,NopCloser/1/1/3;310=NopCloser/1/1/3;343=NewReader/1/1/3,NopCloser/1/1/3;623=Error/1/2/7,Error/2/2/8;775=NewReader/1/6/4,NewBuffer/1/1/5,NewReader/2/6/6,NewReader/3/6/7,NewReader/4/6/13,NewReader/5/6/14,NewSectionReader/1/2/14,NewReader/6/6/15,NewSectionReader/2/2/15,Invoke/1/1/15;896=EncodeToString/1/7/4,EncodeToString/2/7/7,EncodeToString/3/7/8,EncodeToString/4/7/10,EncodeToString/5/7/11,EncodeToString/6/7/12,EncodeToString/7/7/13;1082=NewReader/1/1/2,NopCloser/1/1/2;1355=NewReader/1/2/3,NewReader/2/2/4,NewBuffer/1/1/5", "477:17,499:17,591:17", "508:60,509:9,1768:58,1769:9")]
[assembly: GoPositionMap("net/http/responsecontroller_test.go", "responsecontroller_test.cs", "ABUkwoKCkoKCgoKUgqaCgpSUgoKCgqaCgpSUAAgCgoKCgoKCgoKUgpSCgpSUgoKUkriClIKCgoKClIKmgoLcgpSCgriCgpSCgoKUlIKUgoKCooKCgpSCgpSCpoKCgpSCgoKUgoKUlILUgoKCooKCgoKCgoKUgoKUgoKUuIKClIKClJSCgoKygpKC5taCtoKCgoKClJSC9IKCgoKClIKClJSCgoKUgoKClILcgqaCgoKCgoKUgpSCpoKClIKClIKUgoKCyoKmgoKCgoKClIKmgoKClIKCgpSCgpSCpoKUgoKCgpSUgoKU", "21-30:1;55-70:1;84-109:1;128-140:1;164-194:1;199-214:2;227-237:1;261-273:1;286-308:1;331-337:1", "", "", "191:21,231:21")]
[assembly: GoPositionMap("net/http/serve_test.go", "serve_test.cs", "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", "190-193:1;195-197:2;315-317:1;411-415:1;479-481:1;541-543:1;549-551:2;653-655:1;669-671:1;684-684:1;739-741:1;746-748:1;748-751:2;824-825:1;828-836:2;839-844:3;846-871:4;847-870:4.1;881-886:1;886-888:2;908-914:1;914-918:2;921-926:3;950-965:1;965-968:2;993-997:1;997-1000:2;1020-1025:3;1057-1060:1;1060-1063:2;1089-1089:1;1090-1092:2;1135-1139:1;1136-1138:1.1;1144-1152:1;1152-1154:2;1195-1199:1;1196-1198:1.1;1204-1212:1;1242-1258:1;1258-1260:2;1264-1272:3;1307-1322:1;1439-1441:1;1446-1448:1;1454-1456:1;1460-1462:1;1466-1469:1;1493-1496:1;1521-1523:1;1572-1574:1;1574-1579:2;1585-1600:3;1639-1650:1;1679-1681:1;1706-1706:1;1707-1710:2;1733-1740:1;1740-1742:2;1795-1803:1;1807-1817:2;1845-1847:1;1848-1848:2;1855-1855:3;1883-1885:1;1885-1888:2;1970-1972:1;1988-1990:1;2010-2012:1;2018-2018:2;2100-2110:1;2112-2187:2;2127-2169:2.1;2210-2214:1;2217-2230:2;2253-2262:1;2408-2412:1;2417-2424:2;2468-2474:1;2503-2509:1;2631-2637:1;2665-2669:1;2720-2729:1;2745-2753:2;2747-2747:2.1;2762-2764:1;2779-2791:2;2781-2781:2.1;2801-2806:1;2859-2861:1;2885-2899:1;2925-2927:1;2945-2947:1;2948-2950:2;3084-3093:1;3121-3123:1;3127-3129:1;3134-3136:1;3151-3160:1;3164-3166:2;3170-3178:3;3206-3219:1;3219-3221:2;3233-3235:1;3239-3241:1;3245-3248:1;3261-3264:1;3280-3301:2;3317-3319:1;3395-3411:1;3449-3449:1;3476-3481:1;3507-3558:1;3517-3519:1.1;3530-3533:1.2;3534-3540:1.3;3563-3567:1;3587-3587:1;3619-3624:1;3630-3638:2;3661-3670:1;3677-3686:2;3716-3721:1;3744-3767:1;3790-3813:1;3835-3837:1;3887-3889:1;3889-3891:2;3926-3928:1;3929-3937:2;3941-3946:3;3947-3958:4;3962-3965:5;3966-3971:6;3975-3979:7;3980-3988:8;3992-3997:9;3998-4009:10;4013-4016:11;4017-4022:12;4026-4029:13;4030-4035:14;4039-4040:15;4041-4046:16;4050-4052:17;4053-4058:18;4062-4065:19;4066-4074:20;4117-4117:1;4135-4148:1;4141-4147:1.1;4166-4177:1;4194-4194:1;4246-4265:1;4249-4252:1.1;4288-4296:1;4319-4323:1;4356-4426:1;4363-4378:1.1;4381-4384:1.2;4387-4416:1.3;4403-4403:1.3.1;4443-4449:1;4444-4447:1.1;4453-4468:2;4482-4485:1;4500-4502:1;4503-4506:2;4507-4511:3;4512-4517:4;4532-4547:5;4549-4551:6;4551-4573:7;4553-4572:7.1;4574-4577:8;4581-4601:9;4603-4606:10;4608-4611:11;4613-4615:12;4617-4619:13;4621-4627:14;4629-4639:15;4641-4657:16;4664-4665:1;4665-4667:2;4682-4684:1;4689-4708:2;4719-4723:1;4724-4724:2;4768-4779:1;4809-4813:1;4813-4815:2;4818-4827:3;4858-4861:1;4904-4906:1;4933-4937:1;4968-4974:1;4997-5000:1;5011-5014:1;5015-5026:2;5088-5088:1;5108-5130:1;5192-5192:1;5212-5220:1;5244-5248:1;5264-5270:1;5283-5285:1;5303-5306:1;5318-5323:1;5339-5341:1;5366-5370:1;5367-5369:1.1;5376-5378:1;5381-5400:2;5441-5444:1;5474-5477:1;5514-5520:1;5539-5542:2;5556-5566:3;5583-5586:1;5620-5623:1;5674-5678:1;5703-5706:1;5722-5726:1;5731-5734:1;5739-5742:1;5747-5749:1;5763-5766:1;5780-5786:1;5805-5808:1;5832-5832:1;5833-5833:2;5847-5910:1;5848-5851:1.1;5851-5854:1.2;5861-5875:1.3;5932-5934:1;5939-5939:2;5959-5967:3;5982-6016:1;5984-5990:1.1;5986-5988:1.1.1;6018-6020:2;6019-6019:2.1;6044-6046:1;6046-6051:2;6058-6060:3;6107-6107:1;6112-6120:2;6124-6127:3;6158-6196:1;6159-6166:1.1;6166-6169:1.2;6174-6179:1.3;6212-6250:1;6213-6216:1.1;6292-6317:1;6302-6305:1.1;6336-6359:1;6390-6405:1;6436-6460:1;6544-6547:1;6578-6580:1;6581-6583:2;6601-6603:1;6603-6616:2;6604-6609:2.1;6610-6615:2.2;6637-6639:1;6639-6646:2;6640-6645:2.1;6670-6672:1;6726-6732:1;6738-6744:2;6749-6755:3;6771-6796:4;6772-6777:4.1;6834-6902:1;6839-6847:1.1;6924-6930:1;6941-6954:1;6954-6956:2;7005-7026:1;7026-7029:2;7080-7080:1;7094-7105:2;7096-7099:2.1;7100-7103:2.2;7109-7124:1;7132-7134:2;7158-7162:1;7159-7161:1.1;7177-7253:1;7185-7189:1.1;7201-7208:1.2;7257-7280:1;7258-7271:1.1;7266-7268:1.1.1;7284-7294:1;7303-7306:1;7329-7342:1;7379-7382:1;7380-7380:1.1;7381-7381:1.2;7388-7391:1;7389-7389:1.1;7390-7390:1.2;7395-7403:1;7440-7443:1;7456-7458:2;7475-7478:1;7520-7525:1;7525-7527:2;7551-7557:1;7552-7556:1.1;7557-7559:2;7578-7585:1;7579-7583:1.1;7585-7587:2;7610-7644:1;7612-7618:1.1;7683-7683:1;7696-7698:2;7699-7702:3;7757-7761:1;7773-7777:2;7823-7825:3;7839-7846:4;7857-7864:5;7868-7893:6;7872-7892:6.1;7901-7925:1;7903-7910:1.1", "", "203=NewReader/1/1/1;209=New/1/1/1;361=serve/1/4/4,serve/2/4/5,serve/3/4/6,serve/4/4/7;1459=Invoke/1/1/8;1921=ParseIP/1/1/1;1935=ParseIP/1/1/1;2450=expectTest/1/8/2,expectTest/2/8/3,expectTest/3/8/6,expectTest/4/8/10,expectTest/5/8/12,expectTest/6/8/15,expectTest/7/8/18,expectTest/8/8/20;2539=NopCloser/1/1/5;2787=connectionHeader/1/1/2;2793=connectionHeader/1/1/3;4056=Bytes/1/1/1;4339=NewReader/1/1/1;4821=New/1/1/2;4840=NewReader/1/1/1;4876=NewReader/1/1/1;5529=NewReader/1/1/2;5723=NewReader/1/1/1;5760=NewReader/1/1/1;5802=NewReader/1/1/1;5830=Repeat/1/1/4;6014=Repeat/1/1/12;6352=Sprintf/1/2/1,Sprintf/2/2/2,Environ/1/1/3;7501=Repeat/1/1/1;7906=Sprintf/1/1/12;8358=NewReader/1/1/1", "214:15,947:25,999:29,1008:27,2222:17,2419:17,2610:21,2611:21,2645:21,2814:21,2873:25,2901:25,3051:19,3661:17,3732:21,4048:21,4294:17,4351:25,4437:21,4864:21,4894:21,5205:17,5637:21,5730:21,5766:21,5809:21,5836:21,5940:19,6055:19,6629:21,6666:21,6731:21,7044:17,7061:17,7365:21,7424:21,7471:21,7528:25,7926:25", "478:72,479:9,3186:68,3187:17,3227:74,3228:17,4118:65,4119:13,5124:78,5125:13,5359:55,5360:9")]
[assembly: GoPositionMap("net/http/sniff_test.go", "sniff_test.cs", "ABkmADp+goKCgsqCgoKCgoKCpqSCkoKC7oKClIKUgoKCgpSUmJCCgoKCpoKCpoKCgpTugoKUgpSCgqYAEgKCqr6Cgu6CgoKCAAYQhIKC7oKCgu6CgviSlIKClIKUkpSCgoKClM7CgoKCgoKClIKmgpKClIKUgg==", "93-100:1;135-138:1;181-187:1;190-199:2;202-210:3;213-220:4;223-229:5;231-252:6;259-269:1")]
[assembly: GoPositionMap("net/http/transport_dial_test.go", "transport_dial_test.cs", "ABkskoKmgoKCgqaCgrqSgqaCgoK4goKCvKKCgtyCgoKmgqaCgoKUgoKmgoKCgoKCgoLuspSCgpTcgoKCpoKmpoKUgrqSgsiCgoKmgoKUgoK8ooKmgoKCyoKCgtyCgoKUupKCgriCgoKCgsySgqaCgoKmgoKCgpS6koKCuIKCgqamgoKCgrqSgriCgoKCgqaCgoKCgvqSgoK4goKCpoKCgqaCgoKmgoKCpoKCgoKC7KKClIK4uIKCgqaCgoK4gqaCgoIAKViigqaS7oKClLSCxoKmgpK4lMSCgqaUoqSigoKUuIKUgoKUturSgoKClMS2koKC3IKSgpSipIKClKaCgoKCgpSosoKCgpSClIKUgIKkgJLKkoKCgpSCvKKUgoKUgqaClIKCgoKosoKCgoKClIKCgoKCqJKCgoKmgoKmgtaCpA==", "23-37:1;42-57:1;63-100:1;64-68:1.1;109-137:1;110-112:1.1;112-116:1.2;142-160:1;143-143:1.1;166-193:1;198-211:1;199-201:1.1;216-233:1;238-258:1;239-241:1.1;263-282:1;287-323:1;288-290:1.1;329-362:1;332-336:1.1;336-338:1.2;410-439:1;433-435:1.1;440-448:2;448-470:3;449-451:3.1;452-469:3.2;497-500:1;501-517:2;503-509:2.1")]
[assembly: GoPositionMap("net/http/transport_test.go", "transport_test.cs", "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goKC0oKCgqaUgoKUgKaCgpS0lIKIgpSWkgAJBIKCpoKCkoKClJSClJKUgoKUgoKClJSCgoKCypKCgoKUlJSUlIKClIK4goKSlJSUgoKUgoKWktSClIKkgoKmkoKCgrKCpoKCgpSClJSUgoKUgpqggoKCgqKCgoKClLiClIKkgoKmgoKUgoKUgqaCpoKUyKLcAAgGgoKCgoKCgpSCgpSCgpTUgoKC3IKClJaSgoKCgpSCuAALAoKCgpKCgpSClJSCgoKigrSClOqUgoKClIKCpoIACArKtOiUgoKClJKmgoKUgoKUggANBpKUgoKUooKCgoKCgoKClIKClIKCgpSCgoKCkqaCAAoSgoLMpIKC2IKCppK4kpSSgoKClIKUkpSCgsqCgpKUmKLUgoKCgoKUlJSClIKmgoKUlIKCgpSUwoKCgoKUlIKUgoKClMqCpqaCxIKClIKCgoKUlIKUgpSCpoKCgpSCgryilIKCgoKCgpSCgpSCgpQACxyCgoKCpoKUgoKUgoKUgoKUgoKUgoKmAB4+goKCgpSCgpKClIIADQiCgoKykoKCgoKCpgAJBIKCgrKSgoKCgoKmlIKUhJKUgoKCpoKCkJKUgoK6goKCgoIADh6CpoKmmrKUgoKmlJSSgpSCggAKCIKCgpSCgoKUooKCgpSCpsyCgoKClIKCgpSCgoKUgpSClJaS1KKCkoKCgoKClKaClIKCgoKCgoKUgoKClILKgoKClIKCgpSUgpSUggAIErKClIKClIIAAhLi5IKClIKIgoKCgoKCgoKCpoKSgqaCgoKUgoKCgpSCkoKmlIKCooKCgqaCgoKUgoKCmJCCgtyCgpSUgoKUypKUuO4AARwADAIAFgSCgoKClKYAM3iykpiSgoKCgpSSgqaCgrKCgoKClNaCgpSCypKUlIKCgoKCgoKCgpSUgoK4goKCAAwWgpS6gAAJAoKCkoKUgoKC7PimgoKUgpSClNaklILUgoKUgoKClIKSgoKCgoKUpoKClIKCgpSCuMKCgoK8goKClIKCgoKCpoKClIKCgpSCgoKUkriClIKCgryCgoKUgpKCgoKCgpSmgoKUgoKClIKCgpSSAAgMopiUlJSCABUKkoKSgoKUgpSCgpSClIKCgpSCgpSUgoKUgpQACQqigpKCgpSClIKSgpSCpqaCgoKUAAIQ9tSCgpSCgpSU3IKSlIKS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", "109-117:1;144-146:1;178-188:1;214-236:1;270-296:1;360-390:1;371-378:1.1;435-445:1;486-499:1;509-526:2;510-516:2.1;570-575:1;580-584:2;591-608:3;594-596:3.1;640-645:1;655-662:2;664-687:3;666-670:3.1;671-673:3.2;692-695:4;745-750:1;789-791:1;796-812:2;820-829:3;843-867:1;844-850:1.1;900-908:1;924-938:2;949-955:1;984-991:1;997-997:2;1035-1050:1;1101-1128:1;1118-1120:1.1;1219-1227:1;1233-1235:2;1243-1250:3;1336-1397:1;1406-1408:2;1410-1432:3;1447-1549:1;1449-1451:1.1;1453-1492:1.2;1487-1490:1.2.1;1557-1571:1;1621-1653:1;1657-1659:2;1690-1692:1;1694-1736:2;1731-1734:2.1;1751-1763:3;1759-1761:3.1;1766-1775:4;1801-1811:1;1803-1809:1.1;1818-1848:2;1852-1854:3;1879-1881:1;1882-1884:2;1927-1931:1;1958-1961:1;1985-1988:1;2029-2034:1;2043-2052:2;2100-2101:1;2158-2158:1;2178-2186:1;2230-2230:1;2254-2257:1;2264-2284:2;2268-2281:2.1;2312-2315:1;2320-2328:2;2340-2345:1;2377-2406:1;2382-2384:1.1;2413-2415:1;2443-2445:1;2456-2456:2;2464-2488:3;2499-2501:1;2506-2516:2;2538-2540:1;2541-2544:2;2549-2559:3;2610-2613:1;2614-2618:2;2691-2706:1;2694-2696:1.1;2697-2699:1.2;2700-2704:1.3;2712-2712:1;2715-2718:2;2719-2721:3;2722-2726:4;2735-2737:1;2738-2740:2;2741-2745:3;2750-2762:1;2752-2754:1.1;2756-2758:1.2;2759-2761:1.3;2775-2779:1;2807-2816:2;2824-2826:1;2835-2838:2;2841-2852:3;2856-2858:1;2862-2864:1;2883-2890:1;2896-2901:2;2913-2915:3;2941-2945:1;2974-2983:2;2988-2995:1;2989-2991:1.1;2992-2994:1.2;2999-3001:1;3023-3027:1;3033-3036:2;3064-3073:1;3170-3174:1;3175-3177:2;3183-3194:3;3208-3230:4;3231-3233:5;3251-3251:1;3252-3252:2;3254-3298:3;3301-3315:4;3307-3311:4.1;3321-3337:5;3353-3358:1;3365-3368:2;3385-3391:1;3420-3426:1;3432-3435:2;3454-3460:1;3485-3489:1;3566-3573:1;3581-3588:1;3600-3604:1;3608-3608:2;3613-3615:3;3655-3657:1;3683-3691:1;3694-3696:2;3729-3738:1;3812-3814:1;3822-3832:2;3833-3836:3;3838-3854:4;3850-3853:4.1;3880-3889:1;3933-3939:1;3958-3960:2;3970-3972:3;3981-3983:4;3994-3996:5;4002-4082:6;4007-4012:6.1;4014-4017:6.2;4021-4039:6.3;4030-4037:6.3.1;4041-4043:6.4;4090-4093:1;4102-4108:2;4134-4138:1;4140-4149:2;4175-4179:1;4181-4186:2;4219-4223:1;4225-4234:2;4258-4260:1;4276-4283:1;4316-4323:1;4325-4325:2;4331-4334:3;4359-4361:1;4362-4363:2;4371-4373:3;4375-4377:4;4380-4387:5;4411-4417:6;4435-4439:1;4440-4442:2;4446-4453:3;4480-4483:1;4484-4486:2;4491-4498:3;4522-4529:1;4544-4548:1;4584-4607:1;4586-4591:1.1;4616-4616:1;4617-4629:2;4618-4628:2.1;4621-4623:2.1.1;4624-4626:2.1.2;4636-4638:3;4691-4693:1;4696-4701:2;4703-4714:3;4746-4748:1;4756-4764:2;4805-4859:1;4810-4817:1.1;4829-4836:1.2;4912-4914:1;4940-4943:1;4974-4974:1;4979-4995:2;5009-5014:3;5011-5013:3.1;5016-5018:4;5019-5033:5;5048-5050:1;5054-5056:1;5062-5069:1;5073-5073:2;5074-5074:3;5075-5075:4;5076-5076:5;5077-5077:6;5107-5111:1;5138-5140:1;5145-5147:1;5153-5165:1;5165-5169:2;5176-5181:3;5190-5196:4;5202-5202:5;5203-5203:6;5204-5204:7;5205-5205:8;5206-5206:9;5207-5207:10;5208-5208:11;5209-5214:12;5215-5217:13;5218-5220:14;5221-5221:15;5222-5222:16;5223-5226:17;5229-5229:18;5230-5232:19;5267-5271:20;5272-5276:21;5338-5343:1;5345-5347:2;5347-5352:3;5348-5351:3.1;5365-5365:4;5366-5368:5;5382-5386:6;5420-5425:1;5429-5429:2;5430-5430:3;5431-5431:4;5432-5432:5;5446-5450:6;5485-5485:1;5490-5494:2;5495-5502:3;5531-5533:1;5542-5544:2;5546-5554:3;5590-5592:1;5598-5604:2;5607-5642:3;5610-5614:3.1;5653-5661:4;5679-5681:1;5691-5713:2;5744-5744:1;5747-5759:2;5749-5752:2.1;5753-5756:2.2;5774-5787:1;5787-5791:2;5799-5805:3;5809-5814:4;5815-5819:5;5843-5854:1;5857-5859:2;5885-5896:1;5899-5901:2;5907-5912:3;6031-6040:1;6068-6072:1;6083-6088:1;6149-6170:1;6157-6157:1.1;6211-6239:1;6220-6220:1.1;6276-6288:1;6324-6354:1;6393-6395:1;6415-6418:2;6501-6506:1;6526-6546:1;6540-6543:1.1;6548-6550:2;6549-6549:2.1;6590-6653:3;6598-6614:3.1;6599-6613:3.1.1;6619-6623:3.2;6659-6659:1;6660-6662:2;6663-6663:3;6664-6664:4;6665-6665:5;6666-6666:6;6678-6678:7;6684-6684:8;6749-6758:1;6778-6786:2;6796-6805:1;6835-6837:1;6898-6912:2;6942-6942:1;6949-6957:2;6970-6973:3;6974-6980:4;7009-7014:1;7023-7034:2;7039-7042:3;7087-7091:1;7093-7099:2;7111-7114:1;7164-7166:1;7172-7188:2;7232-7237:1;7249-7268:2;7252-7259:2.1;7287-7300:3;7315-7318:1;7323-7334:2;7345-7349:1;7365-7376:1;7397-7412:1;7415-7415:2;7441-7450:3;7458-7460:1;7472-7488:2;7521-7523:1;7528-7534:2;7539-7543:3;7548-7551:4;7556-7564:5;7569-7573:6;7578-7585:7;7590-7593:8;7598-7602:9;7607-7609:10;7610-7616:11;7621-7623:12;7624-7630:13;7635-7638:14;7639-7643:15;7648-7651:16;7652-7655:17;7660-7663:18;7664-7667:19;7672-7675:20;7676-7679:21;7684-7687:22;7688-7691:23;7694-7751:24;7701-7703:24.1;7727-7734:24.2;7735-7738:24.3;7768-7769:1;7769-7771:2;7775-7783:3", "", "1230=FormValue/1/1/1;1972=New/1/1/10;3641=String/1/1/4,NewReader/1/1/4,NopCloser/1/1/4;4116=New/1/1/20;4619=New/1/2/39,New/2/2/50;4790=LimitReader/1/1/4,ErrReader/1/1/4,MultiReader/1/1/4;5634=NewReader/1/1/1", "573:17,913:17,1441:21,1578:17,1647:25,1754:37,1905:17,2026:33,2137:21,2866:17,3245:17,3294:17,3306:21,3375:17,3422:25,3459:17,3518:17,3754:17,3838:21,3839:21,4320:17,5493:21,5559:21,5794:17,6708:17,6712:17,7115:21,7403:17,7500:17,7544:17,8447:17,8449:17,8466:21,8512:21,8636:25,9172:25", "614:74,615:13,1328:63,1329:17,3800:66,3801:9,4467:89,4468:9,4486:74,4487:9,7151:53,7152:9,7256:86,7257:17,7334:81,7335:13")]
// </GoSourcePositionMaps>

namespace go.net;

using static global::go.net.http_test_package;
using context = global::go.context_package;
using fs = global::go.io.fs_package;
using io = global::go.io_package;
using net = global::go.net_package;
using testing = global::go.testing_package;
using time = global::go.time_package;
using tls = global::go.crypto.tls_package;
using url = global::go.net.url_package;
using Δhttp = global::go.net.http_package;
using ꓸꓸꓸany = variadic<any>;
using ꓸꓸꓸstring = variadic<@string>;

[GoPackage("http_test")]
public static partial class http_test_package
{
    // C# nested types declared with no access modifier are always private, and the
    // Go type declarations in this package's converted sources are deliberately
    // bare so they read more like the original Go code. The real accessibility for
    // the types - public for a Go-exported name, internal otherwise - are defined
    // via declarations below.

    // <TypeAccessibility>
    internal partial struct TestClientConnReserveAndConsume_type {}
    internal partial struct TestCrossOriginProtectionAddTrustedOriginErrors_tests {}
    internal partial struct TestCrossOriginProtectionPatternBypass_tests {}
    internal partial struct TestCrossOriginProtectionSecFetchSite_tests {}
    internal partial struct TestCrossOriginProtectionServer_tests {}
    internal partial struct TestCrossOriginProtectionTrustedOriginBypass_tests {}
    internal partial struct TestFileServerCleanPath_tests {}
    internal partial struct TestFileServerCleans_tests {}
    internal partial struct TestH12_RequestContentLength_Unknown_type {}
    internal partial struct TestHeaderToWire_tests {}
    internal partial struct TestInvalidChunkedBodies_type {}
    internal partial struct TestIs408_tests {}
    internal partial struct TestMaxBytesReaderDifferentLimits_tests {}
    internal partial struct TestMaxBytesReaderStickyError_tests {}
    internal partial struct TestMultipartReader_tests {}
    internal partial struct TestNewRequestContentLength_tests {}
    internal partial struct TestNewRequestContentLength_type {}
    internal partial struct TestNewRequestGetBody_tests {}
    internal partial struct TestOnProxyConnectResponse_type {}
    internal partial struct TestParseFormUnknownContentType_type {}
    [GoLocalName("version")] internal partial struct TestParseHTTPVersion_version {}
    internal partial struct TestPathValueAndPattern_type {}
    internal partial struct TestQuerySemicolon_tests {}
    [GoLocalName("ctHeader")] internal partial struct TestRedirectContentTypeAndBody_ctHeader {}
    internal partial struct TestRedirectContentTypeAndBody_type {}
    internal partial struct TestRedirect_type {}
    internal partial struct TestReferer_tests {}
    internal partial struct TestRequestCookie_type {}
    internal partial struct TestRequestCookiesByName_tests {}
    internal partial struct TestScanETag_tests {}
    internal partial struct TestServeFile_DotDot_tests {}
    internal partial struct TestServeWithSlashRedirectForHostPatterns_tests {}
    internal partial struct TestServerConnectionReuse_req {}
    internal partial struct TestServerConnectionReuse_type {}
    internal partial struct TestServerUnencryptedHTTP2HeaderTimeout_type {}
    internal partial struct TestServerValidatesHeaders_tests {}
    internal partial struct TestServerValidatesHostHeader_tests {}
    internal partial struct TestServerValidatesMethod_tests {}
    internal partial struct TestShouldCopyHeaderOnRedirect_tests {}
    internal partial struct TestStatus_type {}
    internal partial struct TestStripPasswordFromError_testCases {}
    internal partial struct TestTransportProxy_testCases {}
    internal partial struct TestTransportRequestReplayable_tests {}
    internal partial struct TestTransportServerProtocols_type {}
    internal partial struct apiHandler {}
    [GoValueClone("res")] internal partial struct asyncResult<T> {}
    internal partial struct basicAuthCredentialsTest {}
    [GoLocalName("test")] internal partial struct benchmarkServeMux_test {}
    internal partial struct blockingRemoteAddrConn {}
    internal partial struct blockingRemoteAddrListener {}
    internal partial struct bodyCloser {}
    internal partial struct bodyLimitReader {}
    internal partial struct breakableConn {}
    internal partial struct brokenState {}
    internal partial struct byteAtATimeReader {}
    internal partial struct byteFromChanReader {}
    internal partial struct cancelProto {}
    internal partial struct cancelTest {}
    internal partial struct cancelableTimeoutContext {}
    internal partial struct clientServerTest {}
    internal partial struct closeWriteTestConn {}
    internal partial struct contextCounter {}
    internal partial struct countCloseListener {}
    internal partial struct countCloseReader {}
    internal partial struct countedConn {}
    internal partial struct countedContext {}
    internal partial struct countingDialer {}
    internal partial struct deadlineContext {}
    internal partial struct delayedEOFReader {}
    internal partial struct delegateReader {}
    internal partial struct doneContext {}
    internal partial struct dotFileHidingFile {}
    internal partial struct dotFileHidingFileSystem {}
    internal partial struct dummyAddr {}
    internal partial struct dumpConn {}
    internal partial struct eofListenerNotComparable {}
    internal partial struct errorListener {}
    internal partial struct fakeConnectionStateConn {}
    internal partial struct fakeFS {}
    internal partial struct fakeFile {}
    internal partial struct fakeFileInfo {}
    internal partial struct fakeNetConn {}
    internal partial struct fakeNetConnHalf {}
    internal partial struct fakeNetListener {}
    internal partial struct fileServerCleanPathDir {}
    internal partial struct fooProto {}
    internal partial struct fsRedirectTestDataᴛ1 {}
    internal partial struct funcConn {}
    internal partial struct getBasicAuthTest {}
    internal partial struct getBasicAuthTestsᴛ1 {}
    internal partial struct gzipResponseWriter {}
    internal partial struct h12Compare {}
    internal partial struct handlerBodyCloseTest {}
    internal partial struct handlerTest {}
    internal partial struct handlersᴛ1 {}
    internal partial struct http09Writer {}
    internal partial struct http1ServerTest {}
    internal partial struct http1TestConn {}
    internal partial struct infiniteReader {}
    internal partial struct issue12991FS {}
    internal partial struct issue12991File {}
    internal partial struct issue15577Tripper {}
    internal partial struct issue18239Body {}
    internal partial struct issue40382Body {}
    internal partial struct lockedBytesBuffer {}
    internal partial struct logWrites {}
    internal partial struct logWritesConn {}
    internal partial struct neverEnding {}
    internal partial struct newRequestHostTestsᴛ1 {}
    internal partial struct nilBodyRoundTripper {}
    internal partial struct noopConn {}
    internal partial struct noteCloseConn {}
    internal partial struct oneConnListener {}
    internal partial struct panicOnSeek {}
    internal partial struct parseBasicAuthTestsᴛ1 {}
    internal partial struct parseHTTPVersionTestsᴛ1 {}
    internal partial struct proxyFromEnvTest {}
    internal partial struct readRequestErrorTestsᴛ1 {}
    internal partial struct recordingTransport {}
    internal partial struct redirectTest {}
    internal partial struct repeatReader {}
    internal partial struct responseWriterJustWriter {}
    internal partial struct roundTripTestsᴛ1 {}
    internal partial struct roundTripperGetBody {}
    internal partial struct roundTripperWithoutCloseIdle {}
    internal partial struct rwTestConn {}
    internal partial struct serveMuxRegisterᴛ1 {}
    internal partial struct serveMuxTests2ᴛ1 {}
    internal partial struct serveMuxTestsᴛ1 {}
    internal partial struct serverExpectTest {}
    internal partial struct slowTestConn {}
    internal partial struct slurpResult {}
    internal partial struct sniffTestsᴛ1 {}
    internal partial struct stringHandler {}
    internal partial struct terrorWriter {}
    internal partial struct testAddMode {}
    internal partial struct testClientHeadContentLength_tests {}
    internal partial struct testClientRedirectTypes_tests {}
    internal partial struct testCloseConn {}
    internal partial struct testConn {}
    [GoLocalName("connKey")] internal partial struct testConnContextNotModifyingAllContexts_connKey {}
    internal partial struct testConnSet {}
    internal partial struct testConnectRequest_tests {}
    [GoLocalName("setting")] internal partial struct testContentEncodingNoSniffing_setting {}
    [GoLocalName("readerOnly")] internal partial struct testContentTypeWithVariousSources_readerOnly {}
    internal partial struct testContentTypeWithVariousSources_type {}
    internal partial struct testErrorReader {}
    internal partial struct testFileServerEscapesNames_tests {}
    internal partial struct testFileSystem {}
    internal partial struct testHTTP10ConnectionHeader_tests {}
    internal partial struct testHandlerBodyConsumer {}
    internal partial struct testHeadResponses_src {}
    [GoLocalName("data")] internal partial struct testKeepAliveFinalChunkWithEOF_data {}
    internal partial struct testLogWriter {}
    internal partial struct testMockTCPConn {}
    internal partial struct testMode {}
    internal partial struct testNewClientServerTest_got {}
    internal partial struct testNotParallelOpt {}
    internal partial struct testRedirectsByMethod_log {}
    internal partial struct testRetryRequestsOnError_testCases {}
    [GoLocalName("serveParam")] internal partial struct testServeContent_serveParam {}
    [GoLocalName("testCase")] internal partial struct testServeContent_testCase {}
    internal partial struct testServeFileRejectsInvalidSuffixLengths_tests {}
    internal partial struct testServeWithSlashRedirectKeepsQueryString_tests {}
    [GoLocalName("stateLog")] internal partial struct testServerConnState_stateLog {}
    [GoLocalName("baseKey")] internal partial struct testServerContexts_baseKey {}
    [GoLocalName("connKey")] internal partial struct testServerContexts_connKey {}
    internal partial struct testServerExpect_type {}
    internal partial struct testSkipMode {}
    internal partial struct testStripPrefix_cases {}
    internal partial struct testTimeoutHandlerSuperfluousLogs_tests {}
    [GoLocalName("roundTripResult")] internal partial struct testTransportCONNECTRejected_roundTripResult {}
    internal partial struct testTransportClosesBodyOnError_body {}
    internal partial struct testTransportClosesBodyOnInvalidRequests_tests {}
    internal partial struct testTransportNoReuseAfterEarlyResponse_sconn {}
    internal partial struct testTransportRejectsInvalidHeaders_tests {}
    internal partial struct testTransportRequestWriteRoundTrip_cases {}
    internal partial struct testTransportRespectRequestWantsClose_tests {}
    internal partial struct testTransportResponseHeaderTimeout_tests {}
    internal partial struct testTransportUserAgent_tests {}
    internal partial struct testValidateClientRequestTrailers_cases {}
    internal partial struct tlogWriter {}
    internal partial struct trackLastConnListener {}
    internal partial struct transport100ContinueTest {}
    internal partial struct transportDialTester {}
    internal partial struct transportDialTesterConn {}
    internal partial struct transportDialTesterRoundTrip {}
    internal partial struct vtestsᴛ1 {}
    internal partial struct wantRange {}
    internal partial struct wgReadCloser {}
    internal partial struct wrapWriter {}
    internal partial struct writeCountingConn {}
    internal partial struct writerFuncConn {}
    public partial interface TBRun<T> {}
    public partial struct RecordingJar {}
    public partial struct ServeFileRangeTestsᴛ1 {}
    public partial struct TestJar {}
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

    // A generic declaration under a non-self method-set constraint can take a SHAPE WITNESS: its type
    // parameter stays the Go type itself, and a method call through it goes through a witness struct.
    // Each constraint's witness interface, its generic witness for a type that implements it in C#, and
    // one witness per (pointer, constraint) pair are declared once here, so every use names the same type.

    // <ShapeWitnesses>
    public interface TBRunΔshape<TΔself, T> { static abstract @string ArtifactDir(TΔself self); static abstract void Attr(TΔself self, @string key, @string value); static abstract void Chdir(TΔself self, @string dir); static abstract void Cleanup(TΔself self, Action p0); static abstract context_package.Context Context(TΔself self); static abstract void Error(TΔself self, params global::go.variadic<any> args); static abstract void Errorf(TΔself self, @string format, params global::go.variadic<any> args); static abstract void Fail(TΔself self); static abstract void FailNow(TΔself self); static abstract bool Failed(TΔself self); static abstract void Fatal(TΔself self, params global::go.variadic<any> args); static abstract void Fatalf(TΔself self, @string format, params global::go.variadic<any> args); static abstract void Helper(TΔself self); static abstract void Log(TΔself self, params global::go.variadic<any> args); static abstract void Logf(TΔself self, @string format, params global::go.variadic<any> args); static abstract @string Name(TΔself self); static abstract io_package.Writer Output(TΔself self); static abstract bool Run(TΔself self, @string p0, Action<T> p1); static abstract void Setenv(TΔself self, @string key, @string value); static abstract void Skip(TΔself self, params global::go.variadic<any> args); static abstract void SkipNow(TΔself self); static abstract void Skipf(TΔself self, @string format, params global::go.variadic<any> args); static abstract bool Skipped(TΔself self); static abstract @string TempDir(TΔself self); }
    public readonly partial struct TBRunΔshapeOf<TΔself, T> : TBRunΔshape<TΔself, T> where TΔself : TBRun<T> { public static @string ArtifactDir(TΔself self) => self.ArtifactDir(); public static void Attr(TΔself self, @string key, @string value) => self.Attr(key, value); public static void Chdir(TΔself self, @string dir) => self.Chdir(dir); public static void Cleanup(TΔself self, Action p0) => self.Cleanup(p0); public static context_package.Context Context(TΔself self) => self.Context(); public static void Error(TΔself self, params global::go.variadic<any> args) => self.Error(args); public static void Errorf(TΔself self, @string format, params global::go.variadic<any> args) => self.Errorf(format, args); public static void Fail(TΔself self) => self.Fail(); public static void FailNow(TΔself self) => self.FailNow(); public static bool Failed(TΔself self) => self.Failed(); public static void Fatal(TΔself self, params global::go.variadic<any> args) => self.Fatal(args); public static void Fatalf(TΔself self, @string format, params global::go.variadic<any> args) => self.Fatalf(format, args); public static void Helper(TΔself self) => self.Helper(); public static void Log(TΔself self, params global::go.variadic<any> args) => self.Log(args); public static void Logf(TΔself self, @string format, params global::go.variadic<any> args) => self.Logf(format, args); public static @string Name(TΔself self) => self.Name(); public static io_package.Writer Output(TΔself self) => self.Output(); public static bool Run(TΔself self, @string p0, Action<T> p1) => self.Run(p0, p1); public static void Setenv(TΔself self, @string key, @string value) => self.Setenv(key, value); public static void Skip(TΔself self, params global::go.variadic<any> args) => self.Skip(args); public static void SkipNow(TΔself self) => self.SkipNow(); public static void Skipf(TΔself self, @string format, params global::go.variadic<any> args) => self.Skipf(format, args); public static bool Skipped(TΔself self) => self.Skipped(); public static @string TempDir(TΔself self) => self.TempDir(); }
    public readonly partial struct testingꓸBжTBRunΔshape : TBRunΔshape<ж<global::go.testing_package.B>, ж<global::go.testing_package.B>> { public static @string ArtifactDir(ж<global::go.testing_package.B> self) => self.ArtifactDir(); public static void Attr(ж<global::go.testing_package.B> self, @string key, @string value) => self.Attr(key, value); public static void Chdir(ж<global::go.testing_package.B> self, @string dir) => self.Chdir(dir); public static void Cleanup(ж<global::go.testing_package.B> self, Action p0) => self.Cleanup(p0); public static context_package.Context Context(ж<global::go.testing_package.B> self) => self.Context(); public static void Error(ж<global::go.testing_package.B> self, params global::go.variadic<any> args) => self.Error(args); public static void Errorf(ж<global::go.testing_package.B> self, @string format, params global::go.variadic<any> args) => self.Errorf(format, args); public static void Fail(ж<global::go.testing_package.B> self) => self.Fail(); public static void FailNow(ж<global::go.testing_package.B> self) => self.FailNow(); public static bool Failed(ж<global::go.testing_package.B> self) => self.Failed(); public static void Fatal(ж<global::go.testing_package.B> self, params global::go.variadic<any> args) => self.Fatal(args); public static void Fatalf(ж<global::go.testing_package.B> self, @string format, params global::go.variadic<any> args) => self.Fatalf(format, args); public static void Helper(ж<global::go.testing_package.B> self) => self.Helper(); public static void Log(ж<global::go.testing_package.B> self, params global::go.variadic<any> args) => self.Log(args); public static void Logf(ж<global::go.testing_package.B> self, @string format, params global::go.variadic<any> args) => self.Logf(format, args); public static @string Name(ж<global::go.testing_package.B> self) => self.Name(); public static io_package.Writer Output(ж<global::go.testing_package.B> self) => self.Output(); public static bool Run(ж<global::go.testing_package.B> self, @string p0, Action<ж<global::go.testing_package.B>> p1) => self.Run(p0, p1); public static void Setenv(ж<global::go.testing_package.B> self, @string key, @string value) => self.Setenv(key, value); public static void Skip(ж<global::go.testing_package.B> self, params global::go.variadic<any> args) => self.Skip(args); public static void SkipNow(ж<global::go.testing_package.B> self) => self.SkipNow(); public static void Skipf(ж<global::go.testing_package.B> self, @string format, params global::go.variadic<any> args) => self.Skipf(format, args); public static bool Skipped(ж<global::go.testing_package.B> self) => self.Skipped(); public static @string TempDir(ж<global::go.testing_package.B> self) => self.TempDir(); }
    public readonly partial struct testingꓸTжTBRunΔshape : TBRunΔshape<ж<global::go.testing_package.T>, ж<global::go.testing_package.T>> { public static @string ArtifactDir(ж<global::go.testing_package.T> self) => self.ArtifactDir(); public static void Attr(ж<global::go.testing_package.T> self, @string key, @string value) => self.Attr(key, value); public static void Chdir(ж<global::go.testing_package.T> self, @string dir) => self.Chdir(dir); public static void Cleanup(ж<global::go.testing_package.T> self, Action p0) => self.Cleanup(p0); public static context_package.Context Context(ж<global::go.testing_package.T> self) => self.Context(); public static void Error(ж<global::go.testing_package.T> self, params global::go.variadic<any> args) => self.Error(args); public static void Errorf(ж<global::go.testing_package.T> self, @string format, params global::go.variadic<any> args) => self.Errorf(format, args); public static void Fail(ж<global::go.testing_package.T> self) => self.Fail(); public static void FailNow(ж<global::go.testing_package.T> self) => self.FailNow(); public static bool Failed(ж<global::go.testing_package.T> self) => self.Failed(); public static void Fatal(ж<global::go.testing_package.T> self, params global::go.variadic<any> args) => self.Fatal(args); public static void Fatalf(ж<global::go.testing_package.T> self, @string format, params global::go.variadic<any> args) => self.Fatalf(format, args); public static void Helper(ж<global::go.testing_package.T> self) => self.Helper(); public static void Log(ж<global::go.testing_package.T> self, params global::go.variadic<any> args) => self.Log(args); public static void Logf(ж<global::go.testing_package.T> self, @string format, params global::go.variadic<any> args) => self.Logf(format, args); public static @string Name(ж<global::go.testing_package.T> self) => self.Name(); public static io_package.Writer Output(ж<global::go.testing_package.T> self) => self.Output(); public static bool Run(ж<global::go.testing_package.T> self, @string p0, Action<ж<global::go.testing_package.T>> p1) => self.Run(p0, p1); public static void Setenv(ж<global::go.testing_package.T> self, @string key, @string value) => self.Setenv(key, value); public static void Skip(ж<global::go.testing_package.T> self, params global::go.variadic<any> args) => self.Skip(args); public static void SkipNow(ж<global::go.testing_package.T> self) => self.SkipNow(); public static void Skipf(ж<global::go.testing_package.T> self, @string format, params global::go.variadic<any> args) => self.Skipf(format, args); public static bool Skipped(ж<global::go.testing_package.T> self) => self.Skipped(); public static @string TempDir(ж<global::go.testing_package.T> self) => self.TempDir(); }
    // </ShapeWitnesses>
    // Go runs every `init` in the package under test - the production files' included -
    // before the first test. The production package is a REFERENCED assembly here, whose
    // module constructor .NET would not run until something in it is touched, so that
    // initialization is forced before anything else in this test module runs.
    [GoInit] internal static void initᴛᴛproduction() {
        builtin.initPackage(typeof(global::go.net.http_package));
    }
}

// A Go method is an extension method on its receiver type. The methods of one type are
// in a class of their own beside the package class, so that a method and a package-level
// type, constant or variable can share a name as they do in Go. Each class is declared
// below with the type it holds the methods of; its blocks are in the converted sources,
// in Go's declaration order.

// <MethodHolders>
[GoMethodHost(typeof(http_test_package.RecordingJar)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class http_testᴛRecordingJar;
[GoMethodHost(typeof(http_test_package.TestJar)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class http_testᴛTestJar;
[GoMethodHost(typeof(http_test_package.apiHandler)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class http_testᴛapiHandler;
[GoMethodHost(typeof(http_test_package.asyncResult<>)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class http_testᴛasyncResult;
[GoMethodHost(typeof(http_test_package.blockingRemoteAddrConn)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class http_testᴛblockingRemoteAddrConn;
[GoMethodHost(typeof(http_test_package.blockingRemoteAddrListener)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class http_testᴛblockingRemoteAddrListener;
[GoMethodHost(typeof(http_test_package.bodyCloser)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class http_testᴛbodyCloser;
[GoMethodHost(typeof(http_test_package.bodyLimitReader)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class http_testᴛbodyLimitReader;
[GoMethodHost(typeof(http_test_package.breakableConn)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class http_testᴛbreakableConn;
[GoMethodHost(typeof(http_test_package.byteAtATimeReader)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class http_testᴛbyteAtATimeReader;
[GoMethodHost(typeof(http_test_package.byteFromChanReader)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class http_testᴛbyteFromChanReader;
[GoMethodHost(typeof(http_test_package.cancelProto)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class http_testᴛcancelProto;
[GoMethodHost(typeof(http_test_package.cancelableTimeoutContext)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class http_testᴛcancelableTimeoutContext;
[GoMethodHost(typeof(http_test_package.clientServerTest)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class http_testᴛclientServerTest;
[GoMethodHost(typeof(http_test_package.closeWriteTestConn)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class http_testᴛcloseWriteTestConn;
[GoMethodHost(typeof(http_test_package.closerFunc)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class http_testᴛcloserFunc;
[GoMethodHost(typeof(http_test_package.contextCounter)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class http_testᴛcontextCounter;
[GoMethodHost(typeof(http_test_package.countCloseListener)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class http_testᴛcountCloseListener;
[GoMethodHost(typeof(http_test_package.countCloseReader)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class http_testᴛcountCloseReader;
[GoMethodHost(typeof(http_test_package.countingDialer)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class http_testᴛcountingDialer;
[GoMethodHost(typeof(http_test_package.deadlineContext)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class http_testᴛdeadlineContext;
[GoMethodHost(typeof(http_test_package.delayedEOFReader)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class http_testᴛdelayedEOFReader;
[GoMethodHost(typeof(http_test_package.delegateReader)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class http_testᴛdelegateReader;
[GoMethodHost(typeof(http_test_package.doneContext)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class http_testᴛdoneContext;
[GoMethodHost(typeof(http_test_package.dotFileHidingFile)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class http_testᴛdotFileHidingFile;
[GoMethodHost(typeof(http_test_package.dotFileHidingFileSystem)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class http_testᴛdotFileHidingFileSystem;
[GoMethodHost(typeof(http_test_package.dummyAddr)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class http_testᴛdummyAddr;
[GoMethodHost(typeof(http_test_package.dumpConn)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class http_testᴛdumpConn;
[GoMethodHost(typeof(http_test_package.eofListenerNotComparable)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class http_testᴛeofListenerNotComparable;
[GoMethodHost(typeof(http_test_package.eofReaderFunc)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class http_testᴛeofReaderFunc;
[GoMethodHost(typeof(http_test_package.errorListener)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class http_testᴛerrorListener;
[GoMethodHost(typeof(http_test_package.fakeConnectionStateConn)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class http_testᴛfakeConnectionStateConn;
[GoMethodHost(typeof(http_test_package.fakeFS)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class http_testᴛfakeFS;
[GoMethodHost(typeof(http_test_package.fakeFile)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class http_testᴛfakeFile;
[GoMethodHost(typeof(http_test_package.fakeFileInfo)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class http_testᴛfakeFileInfo;
[GoMethodHost(typeof(http_test_package.fakeNetConn)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class http_testᴛfakeNetConn;
[GoMethodHost(typeof(http_test_package.fakeNetConnHalf)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class http_testᴛfakeNetConnHalf;
[GoMethodHost(typeof(http_test_package.fakeNetListener)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class http_testᴛfakeNetListener;
[GoMethodHost(typeof(http_test_package.fileServerCleanPathDir)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class http_testᴛfileServerCleanPathDir;
[GoMethodHost(typeof(http_test_package.fooProto)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class http_testᴛfooProto;
[GoMethodHost(typeof(http_test_package.funcConn)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class http_testᴛfuncConn;
[GoMethodHost(typeof(http_test_package.funcRoundTripper)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class http_testᴛfuncRoundTripper;
[GoMethodHost(typeof(http_test_package.funcWriter)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class http_testᴛfuncWriter;
[GoMethodHost(typeof(http_test_package.gzipResponseWriter)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class http_testᴛgzipResponseWriter;
[GoMethodHost(typeof(http_test_package.h12Compare)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class http_testᴛh12Compare;
[GoMethodHost(typeof(http_test_package.handlerBodyCloseTest)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class http_testᴛhandlerBodyCloseTest;
[GoMethodHost(typeof(http_test_package.handlerTest)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class http_testᴛhandlerTest;
[GoMethodHost(typeof(http_test_package.http09Writer)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class http_testᴛhttp09Writer;
[GoMethodHost(typeof(http_test_package.http1ServerTest)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class http_testᴛhttp1ServerTest;
[GoMethodHost(typeof(http_test_package.http1TestConn)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class http_testᴛhttp1TestConn;
[GoMethodHost(typeof(http_test_package.infiniteReader)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class http_testᴛinfiniteReader;
[GoMethodHost(typeof(http_test_package.issue12991FS)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class http_testᴛissue12991FS;
[GoMethodHost(typeof(http_test_package.issue12991File)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class http_testᴛissue12991File;
[GoMethodHost(typeof(http_test_package.issue15577Tripper)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class http_testᴛissue15577Tripper;
[GoMethodHost(typeof(http_test_package.issue18239Body)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class http_testᴛissue18239Body;
[GoMethodHost(typeof(http_test_package.issue40382Body)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class http_testᴛissue40382Body;
[GoMethodHost(typeof(http_test_package.lockedBytesBuffer)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class http_testᴛlockedBytesBuffer;
[GoMethodHost(typeof(http_test_package.logWrites)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class http_testᴛlogWrites;
[GoMethodHost(typeof(http_test_package.logWritesConn)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class http_testᴛlogWritesConn;
[GoMethodHost(typeof(http_test_package.neverEnding)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class http_testᴛneverEnding;
[GoMethodHost(typeof(http_test_package.nilBodyRoundTripper)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class http_testᴛnilBodyRoundTripper;
[GoMethodHost(typeof(http_test_package.noopConn)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class http_testᴛnoopConn;
[GoMethodHost(typeof(http_test_package.noteCloseConn)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class http_testᴛnoteCloseConn;
[GoMethodHost(typeof(http_test_package.oneConnListener)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class http_testᴛoneConnListener;
[GoMethodHost(typeof(http_test_package.proxyFromEnvTest)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class http_testᴛproxyFromEnvTest;
[GoMethodHost(typeof(http_test_package.recordingTransport)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class http_testᴛrecordingTransport;
[GoMethodHost(typeof(http_test_package.repeatReader)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class http_testᴛrepeatReader;
[GoMethodHost(typeof(http_test_package.responseWriterJustWriter)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class http_testᴛresponseWriterJustWriter;
[GoMethodHost(typeof(http_test_package.roundTripFunc)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class http_testᴛroundTripFunc;
[GoMethodHost(typeof(http_test_package.roundTripperGetBody)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class http_testᴛroundTripperGetBody;
[GoMethodHost(typeof(http_test_package.roundTripperWithCloseIdle)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class http_testᴛroundTripperWithCloseIdle;
[GoMethodHost(typeof(http_test_package.roundTripperWithoutCloseIdle)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class http_testᴛroundTripperWithoutCloseIdle;
[GoMethodHost(typeof(http_test_package.rwTestConn)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class http_testᴛrwTestConn;
[GoMethodHost(typeof(http_test_package.slowTestConn)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class http_testᴛslowTestConn;
[GoMethodHost(typeof(http_test_package.slurpResult)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class http_testᴛslurpResult;
[GoMethodHost(typeof(http_test_package.stringHandler)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class http_testᴛstringHandler;
[GoMethodHost(typeof(http_test_package.terrorWriter)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class http_testᴛterrorWriter;
[GoMethodHost(typeof(http_test_package.testCloseConn)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class http_testᴛtestCloseConn;
[GoMethodHost(typeof(http_test_package.testConn)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class http_testᴛtestConn;
[GoMethodHost(typeof(http_test_package.testConnSet)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class http_testᴛtestConnSet;
[GoMethodHost(typeof(http_test_package.testErrorReader)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class http_testᴛtestErrorReader;
[GoMethodHost(typeof(http_test_package.testFileSystem)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class http_testᴛtestFileSystem;
[GoMethodHost(typeof(http_test_package.testLogWriter)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class http_testᴛtestLogWriter;
[GoMethodHost(typeof(http_test_package.testMockTCPConn)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class http_testᴛtestMockTCPConn;
[GoMethodHost(typeof(http_test_package.testMode)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class http_testᴛtestMode;
[GoMethodHost(typeof(http_test_package.testRoundTripper)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class http_testᴛtestRoundTripper;
[GoMethodHost(typeof(http_test_package.tlogWriter)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class http_testᴛtlogWriter;
[GoMethodHost(typeof(http_test_package.trackLastConnListener)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class http_testᴛtrackLastConnListener;
[GoMethodHost(typeof(http_test_package.transport100ContinueTest)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class http_testᴛtransport100ContinueTest;
[GoMethodHost(typeof(http_test_package.transportDialTester)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class http_testᴛtransportDialTester;
[GoMethodHost(typeof(http_test_package.transportDialTesterConn)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class http_testᴛtransportDialTesterConn;
[GoMethodHost(typeof(http_test_package.transportDialTesterRoundTrip)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class http_testᴛtransportDialTesterRoundTrip;
[GoMethodHost(typeof(http_test_package.wgReadCloser)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class http_testᴛwgReadCloser;
[GoMethodHost(typeof(http_test_package.wrapWriter)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class http_testᴛwrapWriter;
[GoMethodHost(typeof(http_test_package.writeCountingConn)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class http_testᴛwriteCountingConn;
[GoMethodHost(typeof(http_test_package.writerFuncConn)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class http_testᴛwriterFuncConn;
// </MethodHolders>

// A Go method's body sits in its package class beside its type, named with a trailing U+2054 (`String⁔`),
// which no Go identifier can spell. The Go-named extension method its holder declares is a one-line
// forwarder to that body: every call, interface and method set reads the forwarder, and the runtime names
// the body's frame as the Go method.
// <MethodForwarders>
partial class http_testᴛRecordingJar {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void SetCookies(this ж<RecordingJar> Ꮡj, ж<url.URL> Ꮡu, slice<ж<Δhttp.Cookie>> cookies) => http_test_package.SetCookies⁔(Ꮡj, Ꮡu, cookies);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static slice<ж<Δhttp.Cookie>> Cookies(this ж<RecordingJar> Ꮡj, ж<url.URL> Ꮡu) => http_test_package.Cookies⁔(Ꮡj, Ꮡu);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void logf(this ж<RecordingJar> Ꮡj, @string format, params ꓸꓸꓸany argsʗp) => http_test_package.logf⁔(Ꮡj, format, argsʗp);
}
partial class http_testᴛTestJar {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void SetCookies(this ж<TestJar> Ꮡj, ж<url.URL> Ꮡu, slice<ж<Δhttp.Cookie>> cookies) => http_test_package.SetCookies⁔(Ꮡj, Ꮡu, cookies);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static slice<ж<Δhttp.Cookie>> Cookies(this ж<TestJar> Ꮡj, ж<url.URL> Ꮡu) => http_test_package.Cookies⁔(Ꮡj, Ꮡu);
}
partial class http_testᴛapiHandler {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void ServeHTTP(this apiHandler _Δp0, Δhttp.ResponseWriter _Δp1, ж<Δhttp.Request> _Δp2) => http_test_package.ServeHTTP⁔(_Δp0, _Δp1, _Δp2);
}
partial class http_testᴛasyncResult {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static bool done<T>(this ref asyncResult<T> r) => http_test_package.done⁔<T>(ref r);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (T, error) result<T>(this ref asyncResult<T> r) => http_test_package.result⁔<T>(ref r);
}
partial class http_testᴛblockingRemoteAddrConn {
    [global::go.GoPromoted(Depth = 1)] [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error Close(this blockingRemoteAddrConn recvᴛ) => http_test_package.Close⁔(recvᴛ);
    [global::go.GoPromoted(Depth = 1)] [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static net.Addr LocalAddr(this blockingRemoteAddrConn recvᴛ) => http_test_package.LocalAddr⁔(recvᴛ);
    [global::go.GoPromoted(Depth = 1)] [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (nint, error) Read(this blockingRemoteAddrConn recvᴛ, slice<byte> b) => http_test_package.Read⁔(recvᴛ, b);
    [global::go.GoPromoted(Depth = 1)] [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error SetDeadline(this blockingRemoteAddrConn recvᴛ, time.Time t) => http_test_package.SetDeadline⁔(recvᴛ, t);
    [global::go.GoPromoted(Depth = 1)] [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error SetReadDeadline(this blockingRemoteAddrConn recvᴛ, time.Time t) => http_test_package.SetReadDeadline⁔(recvᴛ, t);
    [global::go.GoPromoted(Depth = 1)] [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error SetWriteDeadline(this blockingRemoteAddrConn recvᴛ, time.Time t) => http_test_package.SetWriteDeadline⁔(recvᴛ, t);
    [global::go.GoPromoted(Depth = 1)] [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (nint, error) Write(this blockingRemoteAddrConn recvᴛ, slice<byte> b) => http_test_package.Write⁔(recvᴛ, b);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static net.Addr RemoteAddr(this ref blockingRemoteAddrConn c) => http_test_package.RemoteAddr⁔(ref c);
}
partial class http_testᴛblockingRemoteAddrListener {
    [global::go.GoPromoted(Depth = 1)] [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static net.Addr Addr(this blockingRemoteAddrListener recvᴛ) => http_test_package.Addr⁔(recvᴛ);
    [global::go.GoPromoted(Depth = 1)] [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error Close(this blockingRemoteAddrListener recvᴛ) => http_test_package.Close⁔(recvᴛ);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (net.Conn, error) Accept(this ref blockingRemoteAddrListener l) => http_test_package.Accept⁔(ref l);
}
partial class http_testᴛbodyCloser {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error Close(this ref bodyCloser bc) => http_test_package.Close⁔(ref bc);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (nint n, error err) Read(this ref bodyCloser bc, slice<byte> b) => http_test_package.Read⁔(ref bc, b);
}
partial class http_testᴛbodyLimitReader {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (nint, error) Read(this ж<bodyLimitReader> Ꮡr, slice<byte> p) => http_test_package.Read⁔(Ꮡr, p);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error Close(this ж<bodyLimitReader> Ꮡr) => http_test_package.Close⁔(Ꮡr);
}
partial class http_testᴛbreakableConn {
    [global::go.GoPromoted(Depth = 1)] [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error Close(this breakableConn recvᴛ) => http_test_package.Close⁔(recvᴛ);
    [global::go.GoPromoted(Depth = 1)] [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static net.Addr LocalAddr(this breakableConn recvᴛ) => http_test_package.LocalAddr⁔(recvᴛ);
    [global::go.GoPromoted(Depth = 1)] [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (nint, error) Read(this breakableConn recvᴛ, slice<byte> b) => http_test_package.Read⁔(recvᴛ, b);
    [global::go.GoPromoted(Depth = 1)] [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static net.Addr RemoteAddr(this breakableConn recvᴛ) => http_test_package.RemoteAddr⁔(recvᴛ);
    [global::go.GoPromoted(Depth = 1)] [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error SetDeadline(this breakableConn recvᴛ, time.Time t) => http_test_package.SetDeadline⁔(recvᴛ, t);
    [global::go.GoPromoted(Depth = 1)] [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error SetReadDeadline(this breakableConn recvᴛ, time.Time t) => http_test_package.SetReadDeadline⁔(recvᴛ, t);
    [global::go.GoPromoted(Depth = 1)] [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error SetWriteDeadline(this breakableConn recvᴛ, time.Time t) => http_test_package.SetWriteDeadline⁔(recvᴛ, t);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (nint n, error err) Write(this ж<breakableConn> Ꮡw, slice<byte> b) => http_test_package.Write⁔(Ꮡw, b);
}
partial class http_testᴛbyteAtATimeReader {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (nint n, error err) Read(this ref byteAtATimeReader b, slice<byte> p) => http_test_package.Read⁔(ref b, p);
}
partial class http_testᴛbyteFromChanReader {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (nint n, error err) Read(this byteFromChanReader c, slice<byte> p) => http_test_package.Read⁔(c, p);
}
partial class http_testᴛcancelProto {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (ж<Δhttp.Response>, error) RoundTrip(this cancelProto _, ж<Δhttp.Request> Ꮡreq) => http_test_package.RoundTrip⁔(_, Ꮡreq);
}
partial class http_testᴛcancelableTimeoutContext {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error Err(this cancelableTimeoutContext c) => http_test_package.Err⁔(c);
}
partial class http_testᴛclientServerTest {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void close(this ref clientServerTest t) => http_test_package.close⁔(ref t);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string getURL(this ж<clientServerTest> Ꮡt, @string u) => http_test_package.getURL⁔(Ꮡt, u);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string scheme(this ref clientServerTest t) => http_test_package.scheme⁔(ref t);
}
partial class http_testᴛcloseWriteTestConn {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error CloseWrite(this ref closeWriteTestConn c) => http_test_package.CloseWrite⁔(ref c);
}
partial class http_testᴛcloserFunc {
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] internal static error Close(this closerFunc f) => http_test_package.Close⁔(f);
}
partial class http_testᴛcontextCounter {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static context.Context Track(this ж<contextCounter> Ꮡcc, context.Context ctx) => http_test_package.Track⁔(Ꮡcc, ctx);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void decrement(this ж<contextCounter> Ꮡcc, ж<countedContext> _) => http_test_package.decrement⁔(Ꮡcc, _);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static int64 /*live*/ Read(this ж<contextCounter> Ꮡcc) => http_test_package.Read⁔(Ꮡcc);
}
partial class http_testᴛcountCloseListener {
    [global::go.GoPromoted(Depth = 1)] [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (net.Conn, error) Accept(this countCloseListener recvᴛ) => http_test_package.Accept⁔(recvᴛ);
    [global::go.GoPromoted(Depth = 1)] [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static net.Addr Addr(this countCloseListener recvᴛ) => http_test_package.Addr⁔(recvᴛ);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error Close(this ж<countCloseListener> Ꮡp) => http_test_package.Close⁔(Ꮡp);
}
partial class http_testᴛcountCloseReader {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error Close(this countCloseReader cr) => http_test_package.Close⁔(cr);
}
partial class http_testᴛcountingDialer {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (net.Conn, error) DialContext(this ж<countingDialer> Ꮡd, context.Context ctx, @string network, @string address) => http_test_package.DialContext⁔(Ꮡd, ctx, network, address);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void decrement(this ж<countingDialer> Ꮡd, ж<countedConn> _) => http_test_package.decrement⁔(Ꮡd, _);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (int64 total, int64 live) Read(this ж<countingDialer> Ꮡd) => http_test_package.Read⁔(Ꮡd);
}
partial class http_testᴛdeadlineContext {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static context.Context context(this ж<deadlineContext> Ꮡt) => http_test_package.context⁔(Ꮡt);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void setDeadline(this ж<deadlineContext> Ꮡt, time.Time deadline) => http_test_package.setDeadline⁔(Ꮡt, deadline);
}
partial class http_testᴛdelayedEOFReader {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (nint n, error err) Read(this delayedEOFReader dr, slice<byte> p) => http_test_package.Read⁔(dr, p);
}
partial class http_testᴛdelegateReader {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (nint, error) Read(this ref http_test_package.delegateReader r, slice<byte> p) => http_test_package.Read⁔(ref r, p);
}
partial class http_testᴛdoneContext {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static /*<-*/channel<EmptyStruct> Done(this doneContext _) => http_test_package.Done⁔(_);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error Err(this doneContext d) => http_test_package.Err⁔(d);
}
partial class http_testᴛdotFileHidingFile {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (slice<fs.FileInfo> fis, error err) Readdir(this dotFileHidingFile f, nint n) => http_test_package.Readdir⁔(f, n);
}
partial class http_testᴛdotFileHidingFileSystem {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (Δhttp.File, error) Open(this dotFileHidingFileSystem fsys, @string name) => http_test_package.Open⁔(fsys, name);
}
partial class http_testᴛdummyAddr {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string Network(this dummyAddr a) => http_test_package.Network⁔(a);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string String(this dummyAddr a) => http_test_package.String⁔(a);
}
partial class http_testᴛdumpConn {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error Close(this ref http_test_package.dumpConn c) => http_test_package.Close⁔(ref c);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static net.Addr LocalAddr(this ref http_test_package.dumpConn c) => http_test_package.LocalAddr⁔(ref c);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static net.Addr RemoteAddr(this ref http_test_package.dumpConn c) => http_test_package.RemoteAddr⁔(ref c);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error SetDeadline(this ref http_test_package.dumpConn c, time.Time t) => http_test_package.SetDeadline⁔(ref c, t);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error SetReadDeadline(this ref http_test_package.dumpConn c, time.Time t) => http_test_package.SetReadDeadline⁔(ref c, t);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error SetWriteDeadline(this ref http_test_package.dumpConn c, time.Time t) => http_test_package.SetWriteDeadline⁔(ref c, t);
}
partial class http_testᴛeofListenerNotComparable {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (net.Conn, error) Accept(this eofListenerNotComparable _) => http_test_package.Accept⁔(_);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static net.Addr Addr(this eofListenerNotComparable _) => http_test_package.Addr⁔(_);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error Close(this eofListenerNotComparable _) => http_test_package.Close⁔(_);
}
partial class http_testᴛeofReaderFunc {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (nint n, error err) Read(this eofReaderFunc f, slice<byte> p) => http_test_package.Read⁔(f, p);
}
partial class http_testᴛerrorListener {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (net.Conn c, error err) Accept(this ref errorListener l) => http_test_package.Accept⁔(ref l);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error Close(this ref errorListener l) => http_test_package.Close⁔(ref l);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static net.Addr Addr(this ref errorListener l) => http_test_package.Addr⁔(ref l);
}
partial class http_testᴛfakeConnectionStateConn {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static tls.ConnectionState ConnectionState(this ref fakeConnectionStateConn fcsc) => http_test_package.ConnectionState⁔(ref fcsc);
}
partial class http_testᴛfakeFS {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (Δhttp.File, error) Open(this fakeFS fsys, @string name) => http_test_package.Open⁔(fsys, name);
}
partial class http_testᴛfakeFile {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error Close(this ref fakeFile f) => http_test_package.Close⁔(ref f);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (fs.FileInfo, error) Stat(this ref fakeFile f) => http_test_package.Stat⁔(ref f);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (slice<fs.FileInfo>, error) Readdir(this ref fakeFile f, nint count) => http_test_package.Readdir⁔(ref f, count);
}
partial class http_testᴛfakeFileInfo {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string Name(this ref fakeFileInfo f) => http_test_package.Name⁔(ref f);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static any Sys(this ref fakeFileInfo f) => http_test_package.Sys⁔(ref f);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static time.Time ModTime(this ref fakeFileInfo f) => http_test_package.ModTime⁔(ref f);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static bool IsDir(this ref fakeFileInfo f) => http_test_package.IsDir⁔(ref f);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static int64 Size(this ref fakeFileInfo f) => http_test_package.Size⁔(ref f);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static fs.FileMode Mode(this ref fakeFileInfo f) => http_test_package.Mode⁔(ref f);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string String(this ж<fakeFileInfo> Ꮡf) => http_test_package.String⁔(Ꮡf);
}
partial class http_testᴛfakeNetConn {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (nint n, error err) Read(this ref fakeNetConn c, slice<byte> b) => http_test_package.Read⁔(ref c, b);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static slice<byte> Peek(this ref fakeNetConn c) => http_test_package.Peek⁔(ref c);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (nint n, error err) Write(this ж<fakeNetConn> Ꮡc, slice<byte> b) => http_test_package.Write⁔(Ꮡc, b);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static bool IsClosedByPeer(this ж<fakeNetConn> Ꮡc) => http_test_package.IsClosedByPeer⁔(Ꮡc);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error Close(this ж<fakeNetConn> Ꮡc) => http_test_package.Close⁔(Ꮡc);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static net.Addr LocalAddr(this ref fakeNetConn c) => http_test_package.LocalAddr⁔(ref c);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static net.Addr RemoteAddr(this ref fakeNetConn c) => http_test_package.RemoteAddr⁔(ref c);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error SetDeadline(this ref fakeNetConn c, time.Time t) => http_test_package.SetDeadline⁔(ref c, t);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error SetReadDeadline(this ref fakeNetConn c, time.Time t) => http_test_package.SetReadDeadline⁔(ref c, t);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error SetWriteDeadline(this ref fakeNetConn c, time.Time t) => http_test_package.SetWriteDeadline⁔(ref c, t);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void SetReadBufferSize(this ref fakeNetConn c, nint size) => http_test_package.SetReadBufferSize⁔(ref c, size);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void SetReadError(this ref fakeNetConn c, error err) => http_test_package.SetReadError⁔(ref c, err);
}
partial class http_testᴛfakeNetConnHalf {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void @lock(this ref fakeNetConnHalf h) => http_test_package.lock⁔(ref h);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void unlock(this ref fakeNetConnHalf h) => http_test_package.unlock⁔(ref h);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error waitAndLockForRead(this ж<fakeNetConnHalf> Ꮡh) => http_test_package.waitAndLockForRead⁔(Ꮡh);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error waitAndLockForWrite(this ж<fakeNetConnHalf> Ꮡh) => http_test_package.waitAndLockForWrite⁔(Ꮡh);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static slice<byte> peek(this ж<fakeNetConnHalf> Ꮡh) => http_test_package.peek⁔(Ꮡh);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (nint n, error err) read(this ж<fakeNetConnHalf> Ꮡh, slice<byte> b) => http_test_package.read⁔(Ꮡh, b);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void setReadBufferSize(this ж<fakeNetConnHalf> Ꮡh, nint size) => http_test_package.setReadBufferSize⁔(Ꮡh, size);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (nint n, error err) write(this ж<fakeNetConnHalf> Ꮡh, slice<byte> b) => http_test_package.write⁔(Ꮡh, b);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (nint n, error err) writePartial(this ж<fakeNetConnHalf> Ꮡh, slice<byte> b) => http_test_package.writePartial⁔(Ꮡh, b);
}
partial class http_testᴛfakeNetListener {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void @lock(this ref fakeNetListener li) => http_test_package.lock⁔(ref li);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void unlock(this ref fakeNetListener li) => http_test_package.unlock⁔(ref li);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static ж<fakeNetConn> connect(this ж<fakeNetListener> Ꮡli) => http_test_package.connect⁔(Ꮡli);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (net.Conn, error) Accept(this ж<fakeNetListener> Ꮡli) => http_test_package.Accept⁔(Ꮡli);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error Close(this ж<fakeNetListener> Ꮡli) => http_test_package.Close⁔(Ꮡli);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static net.Addr Addr(this ref fakeNetListener li) => http_test_package.Addr⁔(ref li);
}
partial class http_testᴛfileServerCleanPathDir {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (Δhttp.File, error) Open(this fileServerCleanPathDir d, @string path) => http_test_package.Open⁔(d, path);
}
partial class http_testᴛfooProto {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (ж<Δhttp.Response>, error) RoundTrip(this fooProto _, ж<Δhttp.Request> Ꮡreq) => http_test_package.RoundTrip⁔(_, Ꮡreq);
}
partial class http_testᴛfuncConn {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (nint, error) Read(this funcConn c, slice<byte> p) => http_test_package.Read⁔(c, p);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (nint, error) Write(this funcConn c, slice<byte> p) => http_test_package.Write⁔(c, p);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error Close(this funcConn c) => http_test_package.Close⁔(c);
}
partial class http_testᴛfuncRoundTripper {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (ж<Δhttp.Response>, error) RoundTrip(this funcRoundTripper fn, ж<Δhttp.Request> _) => http_test_package.RoundTrip⁔(fn, _);
}
partial class http_testᴛfuncWriter {
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] internal static (nint, error) Write(this funcWriter f, slice<byte> p) => http_test_package.Write⁔(f, p);
}
partial class http_testᴛgzipResponseWriter {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (nint, error) Write(this gzipResponseWriter grw, slice<byte> b) => http_test_package.Write⁔(grw, b);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void Flush(this gzipResponseWriter grw) => http_test_package.Flush⁔(grw);
}
partial class http_testᴛh12Compare {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static reqFunc reqFunc(this h12Compare tt) => http_test_package.reqFunc⁔(tt);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void run(this h12Compare tt, ж<testing.T> Ꮡt) => http_test_package.run⁔(tt, Ꮡt);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void normalizeRes(this h12Compare tt, ж<testing.T> Ꮡt, ж<Δhttp.Response> Ꮡres, @string wantProto) => http_test_package.normalizeRes⁔(tt, Ꮡt, Ꮡres, wantProto);
}
partial class http_testᴛhandlerBodyCloseTest {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string connectionHeader(this handlerBodyCloseTest t) => http_test_package.connectionHeader⁔(t);
}
partial class http_testᴛhandlerTest {
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] internal static @string rawResponse(this ж<handlerTest> Ꮡht, @string req) => http_test_package.rawResponse⁔(Ꮡht, req);
}
partial class http_testᴛhttp09Writer {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static Δhttp.Header Header(this http09Writer w) => http_test_package.Header⁔(w);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void WriteHeader(this http09Writer w, nint _) => http_test_package.WriteHeader⁔(w, _);
}
partial class http_testᴛhttp1ServerTest {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static ж<Δhttp.Client> client(this ref http1ServerTest st) => http_test_package.client⁔(ref st);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static ж<Δhttp.Transport> transport(this ref http1ServerTest st) => http_test_package.transport⁔(ref st);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static ж<http1TestConn> dial(this ref http1ServerTest st) => http_test_package.dial⁔(ref st);
}
partial class http_testᴛhttp1TestConn {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void writeMessage(this ref http1TestConn tc, params ꓸꓸꓸstring linesʗp) => http_test_package.writeMessage⁔(ref tc, linesʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static ж<Δhttp.Response> readResponse(this ref http1TestConn tc) => http_test_package.readResponse⁔(ref tc);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void wantIdle(this ref http1TestConn tc) => http_test_package.wantIdle⁔(ref tc);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void wantClosed(this ref http1TestConn tc) => http_test_package.wantClosed⁔(ref tc);
}
partial class http_testᴛinfiniteReader {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (nint, error) Read(this ref infiniteReader r, slice<byte> b) => http_test_package.Read⁔(ref r, b);
}
partial class http_testᴛissue12991FS {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (Δhttp.File, error) Open(this issue12991FS _Δp0, @string _Δp1) => http_test_package.Open⁔(_Δp0, _Δp1);
}
partial class http_testᴛissue12991File {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (fs.FileInfo, error) Stat(this issue12991File _) => http_test_package.Stat⁔(_);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error Close(this issue12991File _) => http_test_package.Close⁔(_);
}
partial class http_testᴛissue15577Tripper {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (ж<Δhttp.Response>, error) RoundTrip(this issue15577Tripper _Δp0, ж<Δhttp.Request> _Δp1) => http_test_package.RoundTrip⁔(_Δp0, _Δp1);
}
partial class http_testᴛissue18239Body {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (nint, error) Read(this issue18239Body b, slice<byte> _) => http_test_package.Read⁔(b, _);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error Close(this issue18239Body b) => http_test_package.Close⁔(b);
}
partial class http_testᴛissue40382Body {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (nint, error) Read(this ref issue40382Body b, slice<byte> p) => http_test_package.Read⁔(ref b, p);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] internal static error Close(this ж<issue40382Body> Ꮡb) => http_test_package.Close⁔(Ꮡb);
}
partial class http_testᴛlockedBytesBuffer {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (nint, error) Write(this ж<lockedBytesBuffer> Ꮡb, slice<byte> p) => http_test_package.Write⁔(Ꮡb, p);
}
partial class http_testᴛlogWrites {
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] internal static error WriteByte(this logWrites l, byte c) => http_test_package.WriteByte⁔(l, c);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (nint n, error err) Write(this logWrites l, slice<byte> p) => http_test_package.Write⁔(l, p);
}
partial class http_testᴛlogWritesConn {
    [global::go.GoPromoted(Depth = 1)] [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static net.Addr LocalAddr(this logWritesConn recvᴛ) => http_test_package.LocalAddr⁔(recvᴛ);
    [global::go.GoPromoted(Depth = 1)] [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static net.Addr RemoteAddr(this logWritesConn recvᴛ) => http_test_package.RemoteAddr⁔(recvᴛ);
    [global::go.GoPromoted(Depth = 1)] [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error SetDeadline(this logWritesConn recvᴛ, time.Time t) => http_test_package.SetDeadline⁔(recvᴛ, t);
    [global::go.GoPromoted(Depth = 1)] [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error SetReadDeadline(this logWritesConn recvᴛ, time.Time t) => http_test_package.SetReadDeadline⁔(recvᴛ, t);
    [global::go.GoPromoted(Depth = 1)] [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error SetWriteDeadline(this logWritesConn recvᴛ, time.Time t) => http_test_package.SetWriteDeadline⁔(recvᴛ, t);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (nint n, error err) Write(this ж<logWritesConn> Ꮡc, slice<byte> p) => http_test_package.Write⁔(Ꮡc, p);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (nint n, error err) Read(this ref logWritesConn c, slice<byte> p) => http_test_package.Read⁔(ref c, p);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error Close(this ref logWritesConn c) => http_test_package.Close⁔(ref c);
}
partial class http_testᴛneverEnding {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (nint n, error err) Read(this neverEnding b, slice<byte> p) => http_test_package.Read⁔(b, p);
}
partial class http_testᴛnilBodyRoundTripper {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (ж<Δhttp.Response>, error) RoundTrip(this nilBodyRoundTripper _, ж<Δhttp.Request> Ꮡreq) => http_test_package.RoundTrip⁔(_, Ꮡreq);
}
partial class http_testᴛnoopConn {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static net.Addr LocalAddr(this noopConn _) => http_test_package.LocalAddr⁔(_);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static net.Addr RemoteAddr(this noopConn _) => http_test_package.RemoteAddr⁔(_);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error SetDeadline(this noopConn _, time.Time t) => http_test_package.SetDeadline⁔(_, t);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error SetReadDeadline(this noopConn _, time.Time t) => http_test_package.SetReadDeadline⁔(_, t);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error SetWriteDeadline(this noopConn _, time.Time t) => http_test_package.SetWriteDeadline⁔(_, t);
}
partial class http_testᴛnoteCloseConn {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error Close(this noteCloseConn x) => http_test_package.Close⁔(x);
}
partial class http_testᴛoneConnListener {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (net.Conn c, error err) Accept(this ref oneConnListener l) => http_test_package.Accept⁔(ref l);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error Close(this ref oneConnListener l) => http_test_package.Close⁔(ref l);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static net.Addr Addr(this ref oneConnListener l) => http_test_package.Addr⁔(ref l);
}
partial class http_testᴛproxyFromEnvTest {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string String(this proxyFromEnvTest t) => http_test_package.String⁔(t);
}
partial class http_testᴛrecordingTransport {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (ж<Δhttp.Response> resp, error err) RoundTrip(this ref recordingTransport t, ж<Δhttp.Request> Ꮡreq) => http_test_package.RoundTrip⁔(ref t, Ꮡreq);
}
partial class http_testᴛrepeatReader {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (nint n, error err) Read(this ref repeatReader r, slice<byte> p) => http_test_package.Read⁔(ref r, p);
}
partial class http_testᴛresponseWriterJustWriter {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static Δhttp.Header Header(this responseWriterJustWriter _) => http_test_package.Header⁔(_);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void WriteHeader(this responseWriterJustWriter _Δp0, nint _Δp1) => http_test_package.WriteHeader⁔(_Δp0, _Δp1);
}
partial class http_testᴛroundTripFunc {
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] internal static (ж<Δhttp.Response>, error) RoundTrip(this http_test_package.roundTripFunc f, ж<Δhttp.Request> Ꮡr) => http_test_package.RoundTrip⁔(f, Ꮡr);
}
partial class http_testᴛroundTripperGetBody {
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] internal static (ж<Δhttp.Response>, error) RoundTrip(this ref roundTripperGetBody r, ж<Δhttp.Request> Ꮡreq) => http_test_package.RoundTrip⁔(ref r, Ꮡreq);
}
partial class http_testᴛroundTripperWithCloseIdle {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (ж<Δhttp.Response>, error) RoundTrip(this roundTripperWithCloseIdle _Δp0, ж<Δhttp.Request> _Δp1) => http_test_package.RoundTrip⁔(_Δp0, _Δp1);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] internal static void CloseIdleConnections(this roundTripperWithCloseIdle f) => http_test_package.CloseIdleConnections⁔(f);
}
partial class http_testᴛroundTripperWithoutCloseIdle {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (ж<Δhttp.Response>, error) RoundTrip(this roundTripperWithoutCloseIdle _Δp0, ж<Δhttp.Request> _Δp1) => http_test_package.RoundTrip⁔(_Δp0, _Δp1);
}
partial class http_testᴛrwTestConn {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error Close(this ref rwTestConn c) => http_test_package.Close⁔(ref c);
}
partial class http_testᴛslowTestConn {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error SetDeadline(this ж<slowTestConn> Ꮡc, time.Time t) => http_test_package.SetDeadline⁔(Ꮡc, t);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error SetReadDeadline(this ж<slowTestConn> Ꮡc, time.Time t) => http_test_package.SetReadDeadline⁔(Ꮡc, t);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error SetWriteDeadline(this ж<slowTestConn> Ꮡc, time.Time t) => http_test_package.SetWriteDeadline⁔(Ꮡc, t);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (nint n, error err) Read(this ж<slowTestConn> Ꮡc, slice<byte> b) => http_test_package.Read⁔(Ꮡc, b);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error Close(this ref slowTestConn c) => http_test_package.Close⁔(ref c);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (nint, error) Write(this ref slowTestConn c, slice<byte> b) => http_test_package.Write⁔(ref c, b);
}
partial class http_testᴛslurpResult {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string String(this slurpResult sr) => http_test_package.String⁔(sr);
}
partial class http_testᴛstringHandler {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void ServeHTTP(this stringHandler s, Δhttp.ResponseWriter w, ж<Δhttp.Request> Ꮡr) => http_test_package.ServeHTTP⁔(s, w, Ꮡr);
}
partial class http_testᴛterrorWriter {
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] internal static (nint, error) Write(this terrorWriter w, slice<byte> p) => http_test_package.Write⁔(w, p);
}
partial class http_testᴛtestCloseConn {
    [global::go.GoPromoted(Depth = 1)] [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static net.Addr LocalAddr(this testCloseConn recvᴛ) => http_test_package.LocalAddr⁔(recvᴛ);
    [global::go.GoPromoted(Depth = 1)] [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (nint, error) Read(this testCloseConn recvᴛ, slice<byte> b) => http_test_package.Read⁔(recvᴛ, b);
    [global::go.GoPromoted(Depth = 1)] [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static net.Addr RemoteAddr(this testCloseConn recvᴛ) => http_test_package.RemoteAddr⁔(recvᴛ);
    [global::go.GoPromoted(Depth = 1)] [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error SetDeadline(this testCloseConn recvᴛ, time.Time t) => http_test_package.SetDeadline⁔(recvᴛ, t);
    [global::go.GoPromoted(Depth = 1)] [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error SetReadDeadline(this testCloseConn recvᴛ, time.Time t) => http_test_package.SetReadDeadline⁔(recvᴛ, t);
    [global::go.GoPromoted(Depth = 1)] [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error SetWriteDeadline(this testCloseConn recvᴛ, time.Time t) => http_test_package.SetWriteDeadline⁔(recvᴛ, t);
    [global::go.GoPromoted(Depth = 1)] [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (nint, error) Write(this testCloseConn recvᴛ, slice<byte> b) => http_test_package.Write⁔(recvᴛ, b);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error Close(this ж<testCloseConn> Ꮡc) => http_test_package.Close⁔(Ꮡc);
}
partial class http_testᴛtestConn {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (nint, error) Read(this ж<testConn> Ꮡc, slice<byte> b) => http_test_package.Read⁔(Ꮡc, b);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (nint, error) Write(this ref testConn c, slice<byte> b) => http_test_package.Write⁔(ref c, b);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error Close(this ref testConn c) => http_test_package.Close⁔(ref c);
}
partial class http_testᴛtestConnSet {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void insert(this ж<testConnSet> Ꮡtcs, net.Conn c) => http_test_package.insert⁔(Ꮡtcs, c);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void remove(this ж<testConnSet> Ꮡtcs, net.Conn c) => http_test_package.remove⁔(Ꮡtcs, c);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void check(this ж<testConnSet> Ꮡtcs, ж<testing.T> Ꮡt) => http_test_package.check⁔(Ꮡtcs, Ꮡt);
}
partial class http_testᴛtestErrorReader {
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] internal static (nint n, error err) Read(this testErrorReader r, slice<byte> p) => http_test_package.Read⁔(r, p);
}
partial class http_testᴛtestFileSystem {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (Δhttp.File, error) Open(this ref testFileSystem fs, @string name) => http_test_package.Open⁔(ref fs, name);
}
partial class http_testᴛtestLogWriter {
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] internal static (nint, error) Write(this testLogWriter w, slice<byte> b) => http_test_package.Write⁔(w, b);
}
partial class http_testᴛtestMockTCPConn {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (int64, error) ReadFrom(this ref testMockTCPConn c, io.Reader r) => http_test_package.ReadFrom⁔(ref c, r);
}
partial class http_testᴛtestMode {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string Scheme(this testMode m) => http_test_package.Scheme⁔(m);
}
partial class http_testᴛtestRoundTripper {
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] internal static (ж<Δhttp.Response>, error) RoundTrip(this testRoundTripper t, ж<Δhttp.Request> Ꮡreq) => http_test_package.RoundTrip⁔(t, Ꮡreq);
}
partial class http_testᴛtlogWriter {
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] internal static (nint, error) Write(this tlogWriter w, slice<byte> p) => http_test_package.Write⁔(w, p);
}
partial class http_testᴛtrackLastConnListener {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (net.Conn c, error err) Accept(this trackLastConnListener l) => http_test_package.Accept⁔(l);
}
partial class http_testᴛtransport100ContinueTest {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void respond(this ref transport100ContinueTest test, params ꓸꓸꓸstring linesʗp) => http_test_package.respond⁔(ref test, linesʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void wantBodySent(this ref transport100ContinueTest test) => http_test_package.wantBodySent⁔(ref test);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void wantRequestDone(this ref transport100ContinueTest test, nint want) => http_test_package.wantRequestDone⁔(ref test, want);
}
partial class http_testᴛtransportDialTester {
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] internal static ж<transportDialTesterRoundTrip> roundTrip(this ж<transportDialTester> Ꮡdt, params ꓸꓸꓸany optsʗp) => http_test_package.roundTrip⁔(Ꮡdt, optsʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static ж<transportDialTesterConn> wantDial(this ж<transportDialTester> Ꮡdt) => http_test_package.wantDial⁔(Ꮡdt);
}
partial class http_testᴛtransportDialTesterConn {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void finish(this ref transportDialTesterConn c, error err) => http_test_package.finish⁔(ref c, err);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] internal static void wantClosed(this ref transportDialTesterConn c) => http_test_package.wantClosed⁔(ref c);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error Close(this ref transportDialTesterConn c) => http_test_package.Close⁔(ref c);
}
partial class http_testᴛtransportDialTesterRoundTrip {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void wantDone(this ref transportDialTesterRoundTrip rt, ж<transportDialTesterConn> Ꮡc, @string wantProto) => http_test_package.wantDone⁔(ref rt, Ꮡc, wantProto);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void wantError(this ref transportDialTesterRoundTrip rt) => http_test_package.wantError⁔(ref rt);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void finish(this ref transportDialTesterRoundTrip rt) => http_test_package.finish⁔(ref rt);
}
partial class http_testᴛwgReadCloser {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error Close(this ref wgReadCloser c) => http_test_package.Close⁔(ref c);
}
partial class http_testᴛwrapWriter {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static Δhttp.ResponseWriter Unwrap(this wrapWriter w) => http_test_package.Unwrap⁔(w);
}
partial class http_testᴛwriteCountingConn {
    [global::go.GoPromoted(Depth = 1)] [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error Close(this writeCountingConn recvᴛ) => http_test_package.Close⁔(recvᴛ);
    [global::go.GoPromoted(Depth = 1)] [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static net.Addr LocalAddr(this writeCountingConn recvᴛ) => http_test_package.LocalAddr⁔(recvᴛ);
    [global::go.GoPromoted(Depth = 1)] [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (nint, error) Read(this writeCountingConn recvᴛ, slice<byte> b) => http_test_package.Read⁔(recvᴛ, b);
    [global::go.GoPromoted(Depth = 1)] [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static net.Addr RemoteAddr(this writeCountingConn recvᴛ) => http_test_package.RemoteAddr⁔(recvᴛ);
    [global::go.GoPromoted(Depth = 1)] [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error SetDeadline(this writeCountingConn recvᴛ, time.Time t) => http_test_package.SetDeadline⁔(recvᴛ, t);
    [global::go.GoPromoted(Depth = 1)] [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error SetReadDeadline(this writeCountingConn recvᴛ, time.Time t) => http_test_package.SetReadDeadline⁔(recvᴛ, t);
    [global::go.GoPromoted(Depth = 1)] [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error SetWriteDeadline(this writeCountingConn recvᴛ, time.Time t) => http_test_package.SetWriteDeadline⁔(recvᴛ, t);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (nint, error) Write(this ref writeCountingConn c, slice<byte> p) => http_test_package.Write⁔(ref c, p);
}
partial class http_testᴛwriterFuncConn {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (nint n, error err) Write(this writerFuncConn c, slice<byte> p) => http_test_package.Write⁔(c, p);
}
// </MethodForwarders>
