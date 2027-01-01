# The hand-written parts of the pages of sys-cs (NugetgoPages.psm1 says what each is).
@{
    What    = 'the Go project''s package for calls to the operating system'
    Source  = 'https://github.com/golang/sys'
    About   = '[golang.org/x/sys](https://pkg.go.dev/golang.org/x/sys) reaches what Go''s standard library leaves out of the operating system: `unix` has the system calls of Linux and macOS, `windows` the Windows API with `windows/registry` and `windows/svc`, and `cpu` says what the processor can do. Most larger Go modules need it.'
    NewCode = 'New C# code has P/Invoke, and CsWin32 for the Windows API.'
    Options = @('-inline-arrays=+golang.org/x/sys/...')
    Limits  = @(
        '`windows` and the packages under it have content on Windows alone, and `unix` on Linux and macOS. On the other systems the package is there and empty, so that `using` compiles; naming something of it does not.'
        'Two pointers to one field inside an array of a struct can be unequal, where they are equal in Go. Compare the values, or the indexes.'
        'A local array read as one number through an unsafe pointer, `*(*uint64)(unsafe.Pointer(&buffer))`, stops with a message. One test of the timer descriptors does so, and it is disclosed.'
    )
    Tested  = @(
        'The tests ran on Linux. Those of `windows` and the packages under it did not run: Go has no file of them there.'
        '2 of the 3 disclosed tests count allocated objects. The third reads a local array through an unsafe pointer.'
    )
    Thanks  = 'The library is the work of The Go Authors: [golang.org/x/sys](https://github.com/golang/sys). Thank you.'
}
