# twcmp: what M:N loses between two versions

Reads built dlls, runs nothing. It lists every M:N twin (`Xꞏtwin`) that one side has and the other has not, and every function whose
async code awaits at fewer places than before: a wait that holds its thread again shows as one or the other.

    dotnet run -c Release -- <packages> <version> <linux|win|osx> <folder of built dlls>...
    dotnet run -c Release -- pair <folder of an older build> <folder of a newer build>

The first form compares a build of the library with published packages, unpacked as `<packages>/go.<name>/<version>/...`. The second
compares two builds of one program with twins (`GoTwins`, or `GoTwinsFor` for named projects).

- `GONE`: a twin that the older side has alone. `NEW`: the newer side alone. `KIND`: a twin became a plain forwarder, or changed its visibility.
- `LESS`: a function with fewer awaits, and what it awaited by name. `WAIT`: other awaits, as many or more.

Each `GONE`, `KIND` and `LESS` wants a reason: the function cannot wait any more, or a wait holds its thread.
It sees only forms that occur in what it is given. The library has no iterator that waits before it is returned and inside, so the loss that
`twins/tw6` shows does not appear in a comparison of the library; compare builds of the programs in `twins` as well.
