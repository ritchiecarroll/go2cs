# The hand-written parts of the pages of cors-cs (NugetgoPages.psm1 says what each is).
@{
    What    = 'a Go handler that answers cross-origin requests of browsers'
    Source  = 'https://github.com/rs/cors'
    About   = '[rs/cors](https://github.com/rs/cors) answers cross-origin requests for a net/http service: it handles the preflight request and sets the headers that let a browser on another site use the service.'
    NewCode = 'New C# services have the CORS support of ASP.NET Core.'
    Limits  = @()
    Thanks  = 'The library is the work of Olivier Poitrey and the contributors: [github.com/rs/cors](https://github.com/rs/cors). Thank you.'
    Request = 'curl -i -H "Origin: https://example.com" http://127.0.0.1:8080/'
}
