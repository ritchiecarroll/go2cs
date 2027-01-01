# The hand-written parts of the pages of net-cs (NugetgoPages.psm1 says what each is).
@{
    What    = 'the Go project''s further packages for networks'
    Source  = 'https://github.com/golang/net'
    About   = '[golang.org/x/net](https://pkg.go.dev/golang.org/x/net) has what Go''s net and net/http leave out: a reader for HTML, HTTP/2 by hand, WebSocket, proxies, names outside ASCII, the list of public suffixes, and the socket options of IPv4 and IPv6.

`quic`, and the HTTP/3 that is built on it, are not in this package.'
    NewCode = 'New C# code has `HttpClient`, `System.Net.Sockets` and AngleSharp for HTML.'
    Limits  = @(
        'NETLIMITS'
    )
    Tested  = @(
        'NETTESTED'
    )
    Thanks  = 'The library is the work of The Go Authors: [golang.org/x/net](https://github.com/golang/net). Thank you.'
}
