# The hand-written parts of the pages of net-cs (NugetgoPages.psm1 says what each is).
@{
    What    = 'the Go project''s further packages for networks'
    Source  = 'https://github.com/golang/net'
    About   = '[golang.org/x/net](https://pkg.go.dev/golang.org/x/net) has what Go''s net and net/http leave out: a reader for HTML, HTTP/2 by hand, WebSocket, proxies, names outside ASCII, the list of public suffixes, and the socket options of IPv4 and IPv6.

`quic`, and the HTTP/3 that is built on it, are not in this package.'
    NewCode = 'New C# code has `HttpClient`, `System.Net.Sockets` and AngleSharp for HTML.'
    Options = @('-inline-arrays=+golang.org/x/sys/...,+golang.org/x/net/...')
    Limits  = @(
        'A socket cannot take a packet filter: `SetBPF` of `ipv4` and of `ipv6` stops with a message. The package `bpf` itself writes filters and runs them. A later release of go2cs mends this.'
        '`quic`, and the HTTP/3 that is built on it, are not in the NuGet package. They need golang.org/x/crypto, which needs this module.'
        'Two pointers to one field inside an array of a struct can be unequal, where they are equal in Go. Compare the values, or the indexes.'
        '6 tests count the memory that a function takes, and the number is higher in C#. What the functions return is Go''s.'
    )
    Tested  = @(
        '46 of the disclosed tests give a filter to a socket: 45 of `bpf`, each of which also asks the system what its filter does, and one of `ipv4`. The other 7 are the 6 that count memory and the test that holds one of them.'
    )
    Thanks  = 'The library is the work of The Go Authors: [golang.org/x/net](https://github.com/golang/net). Thank you.'
}
