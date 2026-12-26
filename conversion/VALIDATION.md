> unofficial go2cs C# conversion of github.com/inconshreveable/mousetrap v1.1.0, built on the Go 1.26.12 standard library; not affiliated with or endorsed by Alan Shreve or the Go project. Security: the Go standard library this package is built on includes no Go security fixes released after Go 1.26.12; review before any production use.

> Flavors: this package carries RID-specific assemblies; its go2cs/source-metadata.txt describes the linux/amd64 flavor's package metadata, and the windows/amd64, darwin/amd64, linux/arm64 and darwin/arm64 flavors' metadata is not described.

# `github.com/inconshreveable/mousetrap` -- behavioral proof (upstream has no Go tests)

`github.com/inconshreveable/mousetrap` v1.1.0 ships no Go tests, so this page is not a test comparison. Each row below is a sample
program run on that RID's own host: the program converted by go2cs against this package, built for that RID and run
with dotnet, and the Go program run with `go run`, printed the same bytes. Each row names the assembly that loaded,
which is the package's own for that RID, and the host it ran on. No row stands for another RID.

| RID | Host | Assembly | Outputs equal |
|:--|:--|:--|:--|
| win-x64 | windows-latest (image win25-vs2026 20261213.340.1) (Windows X64: Microsoft Windows 10.0.26100) | `github.com.inconshreveable.mousetrap.dll sha256-e7f7b74d57f0297a15c0b1b2fc277533de14289563ff1ca5329d9834e3bba6c7` | true (go go1.26.12, dotnet 10.0.405) |
| linux-x64 | ubuntu-latest (image ubuntu26 20261214.36.1) (Linux X64: Ubuntu 26.04.1 LTS) | `github.com.inconshreveable.mousetrap.dll sha256-4d3aff02f2e12d17ed3817fd73a300f4940c52957689a647f94fd39ba6cc870b` | true (go go1.26.12, dotnet 10.0.405) |
| osx-x64 | macos-15-intel (image macos15 20261215.0925.1) (macOS X64: macOS 15.8.3) | `github.com.inconshreveable.mousetrap.dll sha256-4d3aff02f2e12d17ed3817fd73a300f4940c52957689a647f94fd39ba6cc870b` | true (go go1.26.12, dotnet 10.0.405) |
| linux-arm64 | ubuntu-24.04-arm (image ubuntu24-arm64 20261213.212.1) (Linux ARM64: Ubuntu 24.04.5 LTS) | `github.com.inconshreveable.mousetrap.dll sha256-4d3aff02f2e12d17ed3817fd73a300f4940c52957689a647f94fd39ba6cc870b` | true (go go1.26.12, dotnet 10.0.405) |
| osx-arm64 | macos-15 (image macos15 20261215.0602.1) (macOS ARM64: macOS 15.8.3) | `github.com.inconshreveable.mousetrap.dll sha256-4d3aff02f2e12d17ed3817fd73a300f4940c52957689a647f94fd39ba6cc870b` | true (go go1.26.12, dotnet 10.0.405) |
