# The hand-written parts of the pages of gorilla-websocket-cs (NugetgoPages.psm1 says what each is).
@{
    What    = 'a WebSocket client and server for Go'
    Source  = 'https://github.com/gorilla/websocket'
    About   = '[gorilla/websocket](https://github.com/gorilla/websocket) is a WebSocket client and server on Go''s net/http, for converted Go code that uses it. New C# code has System.Net.WebSockets.

2 of the 60 matched tests fail in Go in the same way, with Go 1.26 on the host that ran them, so they show nothing: both dial through a proxy.'
    NewCode = 'New C# code has `System.Net.WebSockets`.'
    Limits  = @(
        'The example programs of the module are in this repository and not in the NuGet package.'
    )
    Tested  = @(
        '2 of the 60 matched tests fail in Go in the same way, with Go 1.26 on the host that ran them, so they show nothing: both dial through a proxy.'
    )
    Thanks  = 'The library is the work of The Gorilla WebSocket Authors: [github.com/gorilla/websocket](https://github.com/gorilla/websocket). Thank you.'
}
