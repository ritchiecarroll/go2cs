namespace go.github.com.stretchr.testify;

partial class require_package {

partial struct Assertions {
    internal TestingT t;
}

public static ж<Assertions> New(TestingT t) {
    return Ꮡ(new Assertions(
        t: t
    ));
}

} // end require_package
