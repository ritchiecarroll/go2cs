namespace go.OwnTypeNamedAsPath.crypto.compress;

using gzip = go.compress.gzip_package;
using crypto = crypto_package;
using dsa = go.crypto.dsa_package;
using sha3 = go.crypto.sha3_package;
using io = io_package;
using big = math.big_package;
using net = net_package;
using url = go.net.url_package;
using go.compress;
using go.crypto;
using go.net;
using math;

partial class box_package {

partial struct box {
    internal nint size;
}

partial struct compress {
    internal nint level;
}

partial struct key {
    /*embed*/ public ж<go.crypto.dsa_package.PrivateKey> PrivateKey;
    internal crypto.Hash hash;
}

partial struct sum {
    /*embed*/ public ж<go.crypto.sha3_package.SHAKE> SHAKE;
}

partial struct address {
    /*embed*/ public ж<go.net.url_package.URL> URL;
    internal net.IP ip;
}

partial struct writer {
    /*embed*/ public ж<go.compress.gzip_package.Writer> Writer;
    /*embed*/ internal ж<compress> compress;
    /*embed*/ internal ж<box> box;
}

partial struct All {
    /*embed*/ internal key key;
    /*embed*/ internal sum sum;
    /*embed*/ internal address address;
    /*embed*/ internal writer writer;
}

public static ж<All> New() {
    ref var k = ref heap<key>(new key(Ꮡ(new dsa.PrivateKey(X: big.NewInt(5))), crypto.SHA256), out var Ꮡk);
    ref var a = ref heap<address>(new address(Ꮡ(new url.URL(Scheme: "https", Host: "go.dev")), net.IPv4(1, 2, 3, 4)), out var Ꮡa);

    return Ꮡ(new All(k, new sum(sha3.NewSHAKE128()), a, new writer(gzip.NewWriter(io.Discard), Ꮡ(new compress(9)), Ꮡ(new box(2)))));
}

internal static (int64, nint, @string, @string, nint, nint) Describe⁔(/*this*/ ref All a) {
    return (a.X.Int64(), a.BlockSize(), a.Hostname(), a.ip.String(), a.level, a.size);
}

} // end box_package
