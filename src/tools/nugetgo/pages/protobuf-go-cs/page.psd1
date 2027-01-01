# The hand-written parts of the pages of protobuf-go-cs (NugetgoPages.psm1 says what each is).
@{
    What    = 'Go''s package for Protocol Buffers'
    Source  = 'https://github.com/protocolbuffers/protobuf-go'
    About   = '[google.golang.org/protobuf](https://pkg.go.dev/google.golang.org/protobuf) writes and reads Protocol Buffers messages in the binary form, as JSON and as text, and has the types that Google ships, such as `timestamppb` and `structpb`. It is for converted Go code whose messages `protoc-gen-go` made.

The generator `protoc-gen-go` is a program of its own and not in this package.'
    NewCode = 'New C# code has Google.Protobuf.'
    Limits  = @(
        '`protoc-gen-go` is not in the NuGet package. Make the Go files with it as before, and convert them.'
        '3 tests count the objects that a function allocates, and the number is higher in C#. What `proto.HasExtension` returns is Go''s.'
        'A build of the C# source in the conversion repository warns once, `CS8794`, in go-cmp''s report_reflect.cs. It is a test of a number that is always true. The program is the same with it, and the NuGet package gives no warning.'
    )
    Tested  = @(
        'The 4 disclosed tests are those 3 and the test that holds them.'
    )
    Thanks  = 'The library is the work of The Go Authors: [github.com/protocolbuffers/protobuf-go](https://github.com/protocolbuffers/protobuf-go). Thank you.'
}
