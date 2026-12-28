namespace go.github.com.stretchr.testify;

using http = net.http_package;
using mock = global::go.github.com.stretchr.testify.mock_package;
using global::go.github.com.stretchr.testify;
using net;

partial class http_package {

partial struct TestRoundTripper {
    /*embed*/ public global::go.github.com.stretchr.testify.mock_package.Mock Mock;
}

internal static (ж<http.Response>, error) RoundTrip⁔(/*this*/ ж<TestRoundTripper> Ꮡt, ж<http.Request> req) {
    var args = Ꮡt.of(TestRoundTripper.ᏑMock).Called(req.OrTypedNil());
    return (args.Get(0)._<ж<http.Response>>(), args.Error(1));
}

} // end http_package
