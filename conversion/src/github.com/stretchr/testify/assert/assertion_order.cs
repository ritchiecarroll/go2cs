namespace go.github.com.stretchr.testify;

using fmt = fmt_package;
using reflect = reflect_package;
using ꓸꓸꓸany = variadic<any>;

partial class assert_package {

internal static bool isOrdered(TestingT t, any @object, slice<compareResult> allowedComparesResults, @string failMessage, params ꓸꓸꓸany msgAndArgsʗp) {
    var msgAndArgs = msgAndArgsʗp.slice();

    reflect.Kind objKind = reflect.TypeOf(@object).Kind();
    if (objKind != reflect.Slice && objKind != reflect.Array) {
        return Fail(t, fmt.Sprintf("object %T is not an ordered collection"u8, @object), msgAndArgs.ꓸꓸꓸ);
    }

    var objValue = reflect.ValueOf(@object);
    nint objLen = objValue.Len();

    if (objLen <= 1) {
        return true;
    }

    var value = objValue.Index(0);
    var valueInterface = value.Interface();
    reflect.Kind firstValueKind = value.Kind();

    for (nint i = 1; i < objLen; i++) {
        var prevValue = value;
        var prevValueInterface = valueInterface;

        value = objValue.Index(i);
        valueInterface = value.Interface();

        var (compareResult, isComparable) = compare(prevValueInterface, valueInterface, firstValueKind);

        if (!isComparable) {
            return Fail(t, fmt.Sprintf(@"Can not compare type ""%T"" and ""%T"""u8, value, prevValue), msgAndArgs.ꓸꓸꓸ);
        }

        if (!containsValue(allowedComparesResults, compareResult)) {
            return Fail(t, fmt.Sprintf(failMessage, prevValue, value), msgAndArgs.ꓸꓸꓸ);
        }
    }

    return true;
}

public static partial bool IsIncreasing(TestingT t, any @object, params ꓸꓸꓸany msgAndArgsʗp) {
    var msgAndArgs = msgAndArgsʗp;

    var (h, ok) = t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    return isOrdered(t, @object, slice<compareResult>([compareLess]), "\"%v\" is not less than \"%v\""u8, msgAndArgs.ꓸꓸꓸ);
}

public static partial bool IsNonIncreasing(TestingT t, any @object, params ꓸꓸꓸany msgAndArgsʗp) {
    var msgAndArgs = msgAndArgsʗp;

    var (h, ok) = t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    return isOrdered(t, @object, slice<compareResult>([compareEqual, compareGreater]), "\"%v\" is not greater than or equal to \"%v\""u8, msgAndArgs.ꓸꓸꓸ);
}

public static partial bool IsDecreasing(TestingT t, any @object, params ꓸꓸꓸany msgAndArgsʗp) {
    var msgAndArgs = msgAndArgsʗp;

    var (h, ok) = t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    return isOrdered(t, @object, slice<compareResult>([compareGreater]), "\"%v\" is not greater than \"%v\""u8, msgAndArgs.ꓸꓸꓸ);
}

public static partial bool IsNonDecreasing(TestingT t, any @object, params ꓸꓸꓸany msgAndArgsʗp) {
    var msgAndArgs = msgAndArgsʗp;

    var (h, ok) = t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    return isOrdered(t, @object, slice<compareResult>([compareLess, compareEqual]), "\"%v\" is not less than or equal to \"%v\""u8, msgAndArgs.ꓸꓸꓸ);
}

} // end assert_package
