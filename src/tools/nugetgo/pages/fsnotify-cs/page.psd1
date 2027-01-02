# The hand-written parts of the pages of fsnotify-cs (NugetgoPages.psm1 says what each is).
@{
    What    = 'a Go package that reports changes in a folder'
    Source  = 'https://github.com/fsnotify/fsnotify'
    About   = '[fsnotify/fsnotify](https://github.com/fsnotify/fsnotify) tells a program when a file in a folder is made, written, renamed or deleted. It uses what the system has for that: inotify, kqueue or ReadDirectoryChangesW.'
    NewCode = 'New C# code has `FileSystemWatcher`.'
    Limits  = @(
        'The module asks for an older `golang.org/x/sys` than v0.51.0. This package was made and tested with that version. A Go program that you convert with go2cs takes the package once it asks for it too; before that, go2cs converts the module from its source and says so.'
    )
    Tested  = @(
        'The tests ran on Linux, so the parts for Windows and macOS were built and not tested.'
    )
    Thanks  = 'The library is the work of The Go Authors and the fsnotify Authors: [github.com/fsnotify/fsnotify](https://github.com/fsnotify/fsnotify). Thank you.'
}
