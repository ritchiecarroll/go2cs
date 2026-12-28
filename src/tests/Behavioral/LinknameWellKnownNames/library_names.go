package main

import (
	"bufio"
	"crypto/cipher"
	"crypto/tls"
	"crypto/x509"
	"database/sql"
	"database/sql/driver"
	_ "debug/buildinfo"
	"fmt"
	_ "go/build"
	"io"
	_ "math"
	"math/big"
	"mime/multipart"
	"net"
	"net/http"
	"net/url"
	_ "os"
	"strings"
	"syscall"
	"time"
	_ "unsafe"
)

var libraryNames = []test{
	{"bytes.Repeat", testBytesRepeat},
	{"crypto/tls.aeadAESGCMTLS13", testCryptoTlsAeadAESGCMTLS13},
	{"crypto/tls.errNoCertificates", testCryptoTlsErrNoCertificates},
	{"crypto/tls.defaultCipherSuitesTLS13", testCryptoTlsDefaultCipherSuitesTLS13},
	{"crypto/tls.defaultCipherSuitesTLS13NoAES", testCryptoTlsDefaultCipherSuitesTLS13NoAES},
	{"crypto/x509.systemRoots", testCryptoX509SystemRoots},
	{"database/sql.convertAssign", testDatabaseSqlConvertAssign},
	{"database/sql.drivers", testDatabaseSqlDrivers},
	{"debug/buildinfo.errNotGoExe", testDebugBuildinfoErrNotGoExe},
	{"go/build.defaultToolTags", testGoBuildDefaultToolTags},
	{"go/build.defaultReleaseTags", testGoBuildDefaultReleaseTags},
	{"go/build.parseFileHeader", testGoBuildParseFileHeader},
	{"go/build.readComments", testGoBuildReadComments},
	{"internal/poll.IsPollDescriptor", testInternalPollIsPollDescriptor},
	{"math/big.addVW", testMathBigAddVW},
	{"math/big.subVW", testMathBigSubVW},
	{"math/big.addVV", testMathBigAddVV},
	{"math/big.subVV", testMathBigSubVV},
	{"math/big.shlVU", testMathBigShlVU},
	{"math/big.mulAddVWW", testMathBigMulAddVWW},
	{"math/big.addMulVVW", testMathBigAddMulVVW},
	{"math.Float32bits", testMathFloat32bits},
	{"net.isDomainName", testNetIsDomainName},
	{"net.defaultNS", testNetDefaultNS},
	{"net/http.cloneURLValues", testNetHttpCloneURLValues},
	{"net/http.cloneURL", testNetHttpCloneURL},
	{"net/http.cloneMultipartForm", testNetHttpCloneMultipartForm},
	{"net/http.cloneMultipartFileHeader", testNetHttpCloneMultipartFileHeader},
	{"net/http.cloneOrMakeHeader", testNetHttpCloneOrMakeHeader},
	{"net/http.parseBasicAuth", testNetHttpParseBasicAuth},
	{"net/http.readRequest", testNetHttpReadRequest},
	{"net/http.(*Transport).RoundTrip", testNetHttpTransportRoundTrip},
	{"net/http.cloneTLSConfig", testNetHttpCloneTLSConfig},
	{"net.loopbackIP", testNetLoopbackIP},
	{"net.ipToSockaddr", testNetIpToSockaddr},
	{"net.listenerBacklog", testNetListenerBacklog},
	{"net/url.(*URL).setPath", testNetUrlURLSetPath},
	{"time.now", testTimeNow},
	{"time.nextStdChunk", testTimeNextStdChunk},
	{"syscall.runtime_BeforeFork", testSyscallRuntimeBeforeFork},
}

//go:linkname bytesRepeat bytes.Repeat
func bytesRepeat(b []byte, count int) []byte

func testBytesRepeat() {
	fmt.Println(string(bytesRepeat([]byte("ab"), 3)))
}

//go:linkname cryptoTlsAeadAESGCMTLS13 crypto/tls.aeadAESGCMTLS13
func cryptoTlsAeadAESGCMTLS13(key, nonceMask []byte) cipher.AEAD

func testCryptoTlsAeadAESGCMTLS13() {
	a := cryptoTlsAeadAESGCMTLS13(make([]byte, 16), make([]byte, 12))
	fmt.Printf("%d %d %x\n", a.NonceSize(), a.Overhead(), a.Seal(nil, make([]byte, a.NonceSize()), []byte("hello"), nil))
}

//go:linkname cryptoTlsErrNoCertificates crypto/tls.errNoCertificates
var cryptoTlsErrNoCertificates error

func testCryptoTlsErrNoCertificates() {
	fmt.Println(cryptoTlsErrNoCertificates)
}

//go:linkname cryptoTlsDefaultCipherSuitesTLS13 crypto/tls.defaultCipherSuitesTLS13
var cryptoTlsDefaultCipherSuitesTLS13 []uint16

func testCryptoTlsDefaultCipherSuitesTLS13() {
	fmt.Println(len(cryptoTlsDefaultCipherSuitesTLS13))
	cryptoTlsDefaultCipherSuitesTLS13 = cryptoTlsDefaultCipherSuitesTLS13[:1]
	fmt.Println(len(cryptoTlsDefaultCipherSuitesTLS13))
}

//go:linkname cryptoTlsDefaultCipherSuitesTLS13NoAES crypto/tls.defaultCipherSuitesTLS13NoAES
var cryptoTlsDefaultCipherSuitesTLS13NoAES []uint16

func testCryptoTlsDefaultCipherSuitesTLS13NoAES() {
	fmt.Println(cryptoTlsDefaultCipherSuitesTLS13NoAES)
}

//go:linkname cryptoX509SystemRoots crypto/x509.systemRoots
var cryptoX509SystemRoots *x509.CertPool

func testCryptoX509SystemRoots() {
	fmt.Println(cryptoX509SystemRoots == nil)
	cryptoX509SystemRoots = x509.NewCertPool()
	fmt.Println(cryptoX509SystemRoots != nil)
}

//go:linkname databaseSqlConvertAssign database/sql.convertAssign
func databaseSqlConvertAssign(dest, src any) error

func testDatabaseSqlConvertAssign() {
	var n int
	err := databaseSqlConvertAssign(&n, "42")
	fmt.Println(n, err)
	err = databaseSqlConvertAssign(&n, "x")
	fmt.Println(n, err)
}

type drv struct{}

func (drv) Open(string) (driver.Conn, error) { return nil, nil }

//go:linkname databaseSqlDrivers database/sql.drivers
var databaseSqlDrivers map[string]driver.Driver

func testDatabaseSqlDrivers() {
	sql.Register("d1", drv{})
	fmt.Println(len(databaseSqlDrivers), databaseSqlDrivers["d1"] != nil)
	delete(databaseSqlDrivers, "d1")
	fmt.Println(sql.Drivers())
}

//go:linkname debugBuildinfoErrNotGoExe debug/buildinfo.errNotGoExe
var debugBuildinfoErrNotGoExe error

func testDebugBuildinfoErrNotGoExe() {
	fmt.Println(debugBuildinfoErrNotGoExe)
}

//go:linkname goBuildDefaultToolTags go/build.defaultToolTags
var goBuildDefaultToolTags []string

func testGoBuildDefaultToolTags() {
	fmt.Println(goBuildDefaultToolTags != nil || len(goBuildDefaultToolTags) == 0)
}

//go:linkname goBuildDefaultReleaseTags go/build.defaultReleaseTags
var goBuildDefaultReleaseTags []string

func testGoBuildDefaultReleaseTags() {
	fmt.Println(len(goBuildDefaultReleaseTags), goBuildDefaultReleaseTags[len(goBuildDefaultReleaseTags)-1])
}

//go:linkname goBuildParseFileHeader go/build.parseFileHeader
func goBuildParseFileHeader(_ []byte) ([]byte, []byte, bool, error)

func testGoBuildParseFileHeader() {
	a, b, c, d := goBuildParseFileHeader([]byte("// x\n\n//go:build linux\n\npackage p\n"))
	fmt.Printf("%q %q %v %v\n", a, b, c, d)
}

//go:linkname goBuildReadComments go/build.readComments
func goBuildReadComments(_ io.Reader) ([]byte, error)

func testGoBuildReadComments() {
	a, err := goBuildReadComments(strings.NewReader("// x\n/* y */ package p\nvar a int\n"))
	fmt.Printf("%q %v\n", a, err)
}

//go:linkname internalPollIsPollDescriptor internal/poll.IsPollDescriptor
func internalPollIsPollDescriptor(fd uintptr) bool

func testInternalPollIsPollDescriptor() {
	fmt.Println(internalPollIsPollDescriptor(1))
}

//go:linkname mathBigAddVW math/big.addVW
func mathBigAddVW(z, x []big.Word, y big.Word) (c big.Word)

func testMathBigAddVW() {
	z := make([]big.Word, 2)
	c := mathBigAddVW(z, []big.Word{^big.Word(0), 1}, 5)
	fmt.Println(z, c)
}

//go:linkname mathBigSubVW math/big.subVW
func mathBigSubVW(z, x []big.Word, y big.Word) (c big.Word)

func testMathBigSubVW() {
	z := make([]big.Word, 2)
	c := mathBigSubVW(z, []big.Word{0, 1}, 5)
	fmt.Println(z, c)
}

//go:linkname mathBigAddVV math/big.addVV
func mathBigAddVV(z, x, y []big.Word) (c big.Word)

func testMathBigAddVV() {
	z := make([]big.Word, 2)
	c := mathBigAddVV(z, []big.Word{1, ^big.Word(0)}, []big.Word{3, 4})
	fmt.Println(z, c)
}

//go:linkname mathBigSubVV math/big.subVV
func mathBigSubVV(z, x, y []big.Word) (c big.Word)

func testMathBigSubVV() {
	z := make([]big.Word, 2)
	c := mathBigSubVV(z, []big.Word{1, 2}, []big.Word{3, 4})
	fmt.Println(z, c)
}

//go:linkname mathBigShlVU math/big.shlVU
func mathBigShlVU(z, x []big.Word, s uint) (c big.Word)

func testMathBigShlVU() {
	z := make([]big.Word, 2)
	c := mathBigShlVU(z, []big.Word{^big.Word(0), 2}, 3)
	fmt.Println(z, c)
}

//go:linkname mathBigMulAddVWW math/big.mulAddVWW
func mathBigMulAddVWW(z, x []big.Word, y, r big.Word) (c big.Word)

func testMathBigMulAddVWW() {
	z := make([]big.Word, 2)
	c := mathBigMulAddVWW(z, []big.Word{^big.Word(0), 2}, 3, 7)
	fmt.Println(z, c)
}

//go:linkname mathBigAddMulVVW math/big.addMulVVW
func mathBigAddMulVVW(z, x []big.Word, y big.Word) (c big.Word)

func testMathBigAddMulVVW() {
	z := []big.Word{1, 2}
	c := mathBigAddMulVVW(z, []big.Word{^big.Word(0), 2}, 3)
	fmt.Println(z, c)
}

//go:linkname mathFloat32bits math.Float32bits
func mathFloat32bits(f float32) uint32

func testMathFloat32bits() {
	fmt.Println(mathFloat32bits(1.5))
}

//go:linkname netIsDomainName net.isDomainName
func netIsDomainName(domain string) bool

func testNetIsDomainName() {
	fmt.Println(netIsDomainName("a.example"), netIsDomainName("a..b"))
}

//go:linkname netDefaultNS net.defaultNS
var netDefaultNS []string

func testNetDefaultNS() {
	fmt.Println(netDefaultNS)
	netDefaultNS = []string{"dns.test:53"}
	fmt.Println(netDefaultNS)
}

//go:linkname netHttpCloneURLValues net/http.cloneURLValues
func netHttpCloneURLValues(v url.Values) url.Values

func testNetHttpCloneURLValues() {
	a := url.Values{"a": {"1"}}
	b := netHttpCloneURLValues(a)
	b["a"][0] = "2"
	fmt.Println(a, b)
}

//go:linkname netHttpCloneURL net/http.cloneURL
func netHttpCloneURL(u *url.URL) *url.URL

func testNetHttpCloneURL() {
	a, _ := url.Parse("http://u:p@h/x")
	b := netHttpCloneURL(a)
	b.Host = "z"
	fmt.Println(a, b)
}

//go:linkname netHttpCloneMultipartForm net/http.cloneMultipartForm
func netHttpCloneMultipartForm(f *multipart.Form) *multipart.Form

func testNetHttpCloneMultipartForm() {
	a := &multipart.Form{Value: map[string][]string{"a": {"1"}}}
	b := netHttpCloneMultipartForm(a)
	b.Value["a"][0] = "2"
	fmt.Println(a.Value, b.Value)
}

//go:linkname netHttpCloneMultipartFileHeader net/http.cloneMultipartFileHeader
func netHttpCloneMultipartFileHeader(fh *multipart.FileHeader) *multipart.FileHeader

func testNetHttpCloneMultipartFileHeader() {
	a := &multipart.FileHeader{Filename: "f"}
	b := netHttpCloneMultipartFileHeader(a)
	b.Filename = "g"
	fmt.Println(a.Filename, b.Filename, netHttpCloneMultipartFileHeader(nil) == nil)
}

//go:linkname netHttpCloneOrMakeHeader net/http.cloneOrMakeHeader
func netHttpCloneOrMakeHeader(hdr http.Header) http.Header

func testNetHttpCloneOrMakeHeader() {
	fmt.Println(netHttpCloneOrMakeHeader(nil) != nil, netHttpCloneOrMakeHeader(http.Header{"A": {"1"}}))
}

//go:linkname netHttpParseBasicAuth net/http.parseBasicAuth
func netHttpParseBasicAuth(auth string) (username, password string, ok bool)

func testNetHttpParseBasicAuth() {
	fmt.Println(netHttpParseBasicAuth("Basic dTpw"))
}

//go:linkname netHttpReadRequest net/http.readRequest
func netHttpReadRequest(b *bufio.Reader) (req *http.Request, err error)

func testNetHttpReadRequest() {
	r, err := netHttpReadRequest(bufio.NewReader(strings.NewReader("GET /x HTTP/1.1\r\nHost: h\r\n\r\n")))
	fmt.Println(r.Method, r.URL, r.Host, r.Header, err)
}

//go:linkname netHttpTransportRoundTrip net/http.(*Transport).RoundTrip
func netHttpTransportRoundTrip(t *http.Transport, req *http.Request) (*http.Response, error)

func testNetHttpTransportRoundTrip() {
	r, _ := http.NewRequest("GET", "zz://h/", nil)
	_, err := netHttpTransportRoundTrip(&http.Transport{}, r)
	fmt.Println(err)
}

//go:linkname netHttpCloneTLSConfig net/http.cloneTLSConfig
func netHttpCloneTLSConfig(cfg *tls.Config) *tls.Config

func testNetHttpCloneTLSConfig() {
	a := &tls.Config{ServerName: "a"}
	b := netHttpCloneTLSConfig(a)
	b.ServerName = "b"
	fmt.Println(a.ServerName, b.ServerName, netHttpCloneTLSConfig(nil) != nil)
}

//go:linkname netLoopbackIP net.loopbackIP
func netLoopbackIP(net string) net.IP

func testNetLoopbackIP() {
	fmt.Println(netLoopbackIP("tcp4"), netLoopbackIP("tcp6"))
}

//go:linkname netIpToSockaddr net.ipToSockaddr
func netIpToSockaddr(family int, ip net.IP, port int, zone string) (syscall.Sockaddr, error)

func testNetIpToSockaddr() {
	s, err := netIpToSockaddr(syscall.AF_INET, net.IPv4(1, 2, 3, 4), 80, "")
	fmt.Println(s.(*syscall.SockaddrInet4).Port, s.(*syscall.SockaddrInet4).Addr, err)
}

//go:linkname netListenerBacklog net.listenerBacklog
func netListenerBacklog() int

func testNetListenerBacklog() {
	fmt.Println(netListenerBacklog() > 0)
}

//go:linkname netUrlURLSetPath net/url.(*URL).setPath
func netUrlURLSetPath(u *url.URL, p string) error

func testNetUrlURLSetPath() {
	u := &url.URL{}
	err := netUrlURLSetPath(u, "/a%2fb")
	fmt.Println(u.Path, u.RawPath, err)
	fmt.Println(netUrlURLSetPath(u, "%zz"))
}

//go:linkname timeNow time.now
func timeNow() (sec int64, nsec int32, mono int64)

func testTimeNow() {
	s, n, m := timeNow()
	t := time.Now()
	fmt.Println(t.Unix()-s < 3, n >= 0, m > 0)
}

//go:linkname timeNextStdChunk time.nextStdChunk
func timeNextStdChunk(layout string) (prefix string, std int, suffix string)

func testTimeNextStdChunk() {
	fmt.Println(timeNextStdChunk("a 2006-01"))
}

//go:linkname syscallRuntimeBeforeFork syscall.runtime_BeforeFork
func syscallRuntimeBeforeFork()

func testSyscallRuntimeBeforeFork() {
	fmt.Println("not called")
	if len(fmt.Sprint()) > 0 {
		syscallRuntimeBeforeFork()
	}
}
