namespace go.github.com.stretchr;

using sha1 = crypto.sha1_package;
using hex = encoding.hex_package;
using crypto;
using encoding;

partial class objx_package {

public static @string HashWithKey(@string data, @string key) {
    var d = sha1.Sum(slice<byte>(data + ":" + key));
    return hex.EncodeToString(d[..]);
}

} // end objx_package
