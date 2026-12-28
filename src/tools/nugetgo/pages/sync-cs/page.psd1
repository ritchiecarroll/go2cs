# The hand-written parts of the pages of sync-cs (NugetgoPages.psm1 says what each is).
@{
    What    = 'the Go project''s module of additional tools for goroutines that work together'
    Source  = 'https://github.com/golang/sync'
    AboutHead = 'About golang.org/x/sync'
    About   = '[golang.org/x/sync](https://github.com/golang/sync) is a module from the Go project with concurrency tools beyond the standard library''s sync package. errgroup runs a group of goroutines and returns the first error any of them reports, optionally limiting how many run at once; semaphore is a weighted semaphore; singleflight lets concurrent callers asking for the same key share the result of one call; and syncmap is the concurrent map that became the standard library''s sync.Map.'
    NewCode = 'New C# code has `Task.WhenAll` and `SemaphoreSlim`.'
    Limits  = @(
        'One test of `semaphore`, `TestWeightedAcquire`, differs: it allows 10 ms for a call, and the first call takes longer in .NET, because .NET compiles the code then.'
    )
    Thanks  = 'The library is the work of The Go Authors: [golang.org/x/sync](https://github.com/golang/sync). Thank you.'
}
