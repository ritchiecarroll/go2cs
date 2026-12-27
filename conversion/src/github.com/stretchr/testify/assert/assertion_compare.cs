global using CompareType = go.github.com.stretchr.testify.assert_package.compareResult;

namespace go.github.com.stretchr.testify;

using bytes = bytes_package;
using fmt = fmt_package;
using reflect = reflect_package;
using time = time_package;
using ꓸꓸꓸany = variadic<any>;

partial class assert_package {

public partial struct compareResult /*num:nint*/;

internal static compareResult compareLess => /* iota - 1 */ -1;
internal static compareResult compareEqual => 0;
internal static compareResult compareGreater => 1;

internal static reflect.Type intType = reflect.TypeOf((nint)1);
internal static reflect.Type int8Type = reflect.TypeOf((int8)1);
internal static reflect.Type int16Type = reflect.TypeOf((int16)1);
internal static reflect.Type int32Type = reflect.TypeOf((int32)1);
internal static reflect.Type int64Type = reflect.TypeOf((int64)1);
internal static reflect.Type uintType = reflect.TypeOf((nuint)1);
internal static reflect.Type uint8Type = reflect.TypeOf((uint8)1);
internal static reflect.Type uint16Type = reflect.TypeOf((uint16)1);
internal static reflect.Type uint32Type = reflect.TypeOf((uint32)1);
internal static reflect.Type uint64Type = reflect.TypeOf((uint64)1);
internal static reflect.Type uintptrType = reflect.TypeOf((uintptr)1);
internal static reflect.Type float32Type = reflect.TypeOf((float32)1F);
internal static reflect.Type float64Type = reflect.TypeOf((float64)1D);
internal static reflect.Type stringType = reflect.TypeOf("");
internal static reflect.Type timeType = reflect.TypeOf(new time.Time());
internal static reflect.Type bytesType = reflect.TypeOf(slice<byte>([]));

internal static (compareResult, bool) compare(any obj1, any obj2, reflect.Kind kind) {
    var obj1Value = reflect.ValueOf(obj1);
    var obj2Value = reflect.ValueOf(obj2);

    switch (kind) {
    case var ᴛ when ᴛ == reflect.Int: {
        {
            var (intobj1, ok) = obj1._<nint>(ᐧ);
            if (!ok) {
                intobj1 = obj1Value.Convert(intType).Interface()._<nint>();
            }
            (var intobj2, ok) = obj2._<nint>(ᐧ);
            if (!ok) {
                intobj2 = obj2Value.Convert(intType).Interface()._<nint>();
            }
            if (intobj1 > intobj2) {
                return (compareGreater, true);
            }
            if (intobj1 == intobj2) {
                return (compareEqual, true);
            }
            if (intobj1 < intobj2) {
                return (compareLess, true);
            }
        }
        break;
    }
    case var ᴛ when ᴛ == reflect.Int8: {
        {
            var (int8obj1, ok) = obj1._<int8>(ᐧ);
            if (!ok) {
                int8obj1 = obj1Value.Convert(int8Type).Interface()._<int8>();
            }
            (var int8obj2, ok) = obj2._<int8>(ᐧ);
            if (!ok) {
                int8obj2 = obj2Value.Convert(int8Type).Interface()._<int8>();
            }
            if (int8obj1 > int8obj2) {
                return (compareGreater, true);
            }
            if (int8obj1 == int8obj2) {
                return (compareEqual, true);
            }
            if (int8obj1 < int8obj2) {
                return (compareLess, true);
            }
        }
        break;
    }
    case var ᴛ when ᴛ == reflect.Int16: {
        {
            var (int16obj1, ok) = obj1._<int16>(ᐧ);
            if (!ok) {
                int16obj1 = obj1Value.Convert(int16Type).Interface()._<int16>();
            }
            (var int16obj2, ok) = obj2._<int16>(ᐧ);
            if (!ok) {
                int16obj2 = obj2Value.Convert(int16Type).Interface()._<int16>();
            }
            if (int16obj1 > int16obj2) {
                return (compareGreater, true);
            }
            if (int16obj1 == int16obj2) {
                return (compareEqual, true);
            }
            if (int16obj1 < int16obj2) {
                return (compareLess, true);
            }
        }
        break;
    }
    case var ᴛ when ᴛ == reflect.Int32: {
        {
            var (int32obj1, ok) = obj1._<int32>(ᐧ);
            if (!ok) {
                int32obj1 = obj1Value.Convert(int32Type).Interface()._<int32>();
            }
            (var int32obj2, ok) = obj2._<int32>(ᐧ);
            if (!ok) {
                int32obj2 = obj2Value.Convert(int32Type).Interface()._<int32>();
            }
            if (int32obj1 > int32obj2) {
                return (compareGreater, true);
            }
            if (int32obj1 == int32obj2) {
                return (compareEqual, true);
            }
            if (int32obj1 < int32obj2) {
                return (compareLess, true);
            }
        }
        break;
    }
    case var ᴛ when ᴛ == reflect.Int64: {
        {
            var (int64obj1, ok) = obj1._<int64>(ᐧ);
            if (!ok) {
                int64obj1 = obj1Value.Convert(int64Type).Interface()._<int64>();
            }
            (var int64obj2, ok) = obj2._<int64>(ᐧ);
            if (!ok) {
                int64obj2 = obj2Value.Convert(int64Type).Interface()._<int64>();
            }
            if (int64obj1 > int64obj2) {
                return (compareGreater, true);
            }
            if (int64obj1 == int64obj2) {
                return (compareEqual, true);
            }
            if (int64obj1 < int64obj2) {
                return (compareLess, true);
            }
        }
        break;
    }
    case var ᴛ when ᴛ == reflect.Uint: {
        {
            var (uintobj1, ok) = obj1._<nuint>(ᐧ);
            if (!ok) {
                uintobj1 = obj1Value.Convert(uintType).Interface()._<nuint>();
            }
            (var uintobj2, ok) = obj2._<nuint>(ᐧ);
            if (!ok) {
                uintobj2 = obj2Value.Convert(uintType).Interface()._<nuint>();
            }
            if (uintobj1 > uintobj2) {
                return (compareGreater, true);
            }
            if (uintobj1 == uintobj2) {
                return (compareEqual, true);
            }
            if (uintobj1 < uintobj2) {
                return (compareLess, true);
            }
        }
        break;
    }
    case var ᴛ when ᴛ == reflect.Uint8: {
        {
            var (uint8obj1, ok) = obj1._<uint8>(ᐧ);
            if (!ok) {
                uint8obj1 = obj1Value.Convert(uint8Type).Interface()._<uint8>();
            }
            (var uint8obj2, ok) = obj2._<uint8>(ᐧ);
            if (!ok) {
                uint8obj2 = obj2Value.Convert(uint8Type).Interface()._<uint8>();
            }
            if (uint8obj1 > uint8obj2) {
                return (compareGreater, true);
            }
            if (uint8obj1 == uint8obj2) {
                return (compareEqual, true);
            }
            if (uint8obj1 < uint8obj2) {
                return (compareLess, true);
            }
        }
        break;
    }
    case var ᴛ when ᴛ == reflect.Uint16: {
        {
            var (uint16obj1, ok) = obj1._<uint16>(ᐧ);
            if (!ok) {
                uint16obj1 = obj1Value.Convert(uint16Type).Interface()._<uint16>();
            }
            (var uint16obj2, ok) = obj2._<uint16>(ᐧ);
            if (!ok) {
                uint16obj2 = obj2Value.Convert(uint16Type).Interface()._<uint16>();
            }
            if (uint16obj1 > uint16obj2) {
                return (compareGreater, true);
            }
            if (uint16obj1 == uint16obj2) {
                return (compareEqual, true);
            }
            if (uint16obj1 < uint16obj2) {
                return (compareLess, true);
            }
        }
        break;
    }
    case var ᴛ when ᴛ == reflect.Uint32: {
        {
            var (uint32obj1, ok) = obj1._<uint32>(ᐧ);
            if (!ok) {
                uint32obj1 = obj1Value.Convert(uint32Type).Interface()._<uint32>();
            }
            (var uint32obj2, ok) = obj2._<uint32>(ᐧ);
            if (!ok) {
                uint32obj2 = obj2Value.Convert(uint32Type).Interface()._<uint32>();
            }
            if (uint32obj1 > uint32obj2) {
                return (compareGreater, true);
            }
            if (uint32obj1 == uint32obj2) {
                return (compareEqual, true);
            }
            if (uint32obj1 < uint32obj2) {
                return (compareLess, true);
            }
        }
        break;
    }
    case var ᴛ when ᴛ == reflect.Uint64: {
        {
            var (uint64obj1, ok) = obj1._<uint64>(ᐧ);
            if (!ok) {
                uint64obj1 = obj1Value.Convert(uint64Type).Interface()._<uint64>();
            }
            (var uint64obj2, ok) = obj2._<uint64>(ᐧ);
            if (!ok) {
                uint64obj2 = obj2Value.Convert(uint64Type).Interface()._<uint64>();
            }
            if (uint64obj1 > uint64obj2) {
                return (compareGreater, true);
            }
            if (uint64obj1 == uint64obj2) {
                return (compareEqual, true);
            }
            if (uint64obj1 < uint64obj2) {
                return (compareLess, true);
            }
        }
        break;
    }
    case var ᴛ when ᴛ == reflect.Float32: {
        {
            var (float32obj1, ok) = obj1._<float32>(ᐧ);
            if (!ok) {
                float32obj1 = obj1Value.Convert(float32Type).Interface()._<float32>();
            }
            (var float32obj2, ok) = obj2._<float32>(ᐧ);
            if (!ok) {
                float32obj2 = obj2Value.Convert(float32Type).Interface()._<float32>();
            }
            if (float32obj1 > float32obj2) {
                return (compareGreater, true);
            }
            if (float32obj1 == float32obj2) {
                return (compareEqual, true);
            }
            if (float32obj1 < float32obj2) {
                return (compareLess, true);
            }
        }
        break;
    }
    case var ᴛ when ᴛ == reflect.Float64: {
        {
            var (float64obj1, ok) = obj1._<float64>(ᐧ);
            if (!ok) {
                float64obj1 = obj1Value.Convert(float64Type).Interface()._<float64>();
            }
            (var float64obj2, ok) = obj2._<float64>(ᐧ);
            if (!ok) {
                float64obj2 = obj2Value.Convert(float64Type).Interface()._<float64>();
            }
            if (float64obj1 > float64obj2) {
                return (compareGreater, true);
            }
            if (float64obj1 == float64obj2) {
                return (compareEqual, true);
            }
            if (float64obj1 < float64obj2) {
                return (compareLess, true);
            }
        }
        break;
    }
    case var ᴛ when ᴛ == reflect.String: {
        {
            var (stringobj1, ok) = obj1._<@string>(ᐧ);
            if (!ok) {
                stringobj1 = obj1Value.Convert(stringType).Interface()._<@string>();
            }
            (var stringobj2, ok) = obj2._<@string>(ᐧ);
            if (!ok) {
                stringobj2 = obj2Value.Convert(stringType).Interface()._<@string>();
            }
            if (stringobj1 > stringobj2) {
                return (compareGreater, true);
            }
            if (stringobj1 == stringobj2) {
                return (compareEqual, true);
            }
            if (stringobj1 < stringobj2) {
                return (compareLess, true);
            }
        }
        break;
    }
    case var ᴛ when ᴛ == reflect.Struct: {
        {
            if (!obj1Value.CanConvert(timeType)) {
                break;
            }

            var (timeObj1, ok) = obj1._<time.Time>(ᐧ);
            if (!ok) {
                timeObj1 = obj1Value.Convert(timeType).Interface()._<time.Time>();
            }

            (var timeObj2, ok) = obj2._<time.Time>(ᐧ);
            if (!ok) {
                timeObj2 = obj2Value.Convert(timeType).Interface()._<time.Time>();
            }

            if (timeObj1.Before(timeObj2)) {
                return (compareLess, true);
            }
            if (timeObj1.Equal(timeObj2)) {
                return (compareEqual, true);
            }
            return (compareGreater, true);
        }
        break;
    }
    case var ᴛ when ᴛ == reflect.Slice: {
        {
            if (!obj1Value.CanConvert(bytesType)) {
                break;
            }

            var (bytesObj1, ok) = obj1._<slice<byte>>(ᐧ);
            if (!ok) {
                bytesObj1 = obj1Value.Convert(bytesType).Interface()._<slice<byte>>();
            }
            (var bytesObj2, ok) = obj2._<slice<byte>>(ᐧ);
            if (!ok) {
                bytesObj2 = obj2Value.Convert(bytesType).Interface()._<slice<byte>>();
            }

            return ((compareResult)bytes.Compare(bytesObj1, bytesObj2), true);
        }
        break;
    }
    case var ᴛ when ᴛ == reflect.Uintptr: {
        {
            var (uintptrObj1, ok) = obj1._<uintptr>(ᐧ);
            if (!ok) {
                uintptrObj1 = obj1Value.Convert(uintptrType).Interface()._<uintptr>();
            }
            (var uintptrObj2, ok) = obj2._<uintptr>(ᐧ);
            if (!ok) {
                uintptrObj2 = obj2Value.Convert(uintptrType).Interface()._<uintptr>();
            }
            if (uintptrObj1 > uintptrObj2) {
                return (compareGreater, true);
            }
            if (uintptrObj1 == uintptrObj2) {
                return (compareEqual, true);
            }
            if (uintptrObj1 < uintptrObj2) {
                return (compareLess, true);
            }
        }
        break;
    }}

    return (compareEqual, false);
}

public static partial bool Greater(TestingT t, any e1, any e2, params ꓸꓸꓸany msgAndArgsʗp) {
    var msgAndArgs = msgAndArgsʗp;

    var (h, ok) = t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    @string failMessage = fmt.Sprintf("\"%v\" is not greater than \"%v\""u8, e1, e2);
    return compareTwoValues(t, e1, e2, slice<compareResult>([compareGreater]), failMessage, msgAndArgs.ꓸꓸꓸ);
}

public static partial bool GreaterOrEqual(TestingT t, any e1, any e2, params ꓸꓸꓸany msgAndArgsʗp) {
    var msgAndArgs = msgAndArgsʗp;

    var (h, ok) = t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    @string failMessage = fmt.Sprintf("\"%v\" is not greater than or equal to \"%v\""u8, e1, e2);
    return compareTwoValues(t, e1, e2, slice<compareResult>([compareGreater, compareEqual]), failMessage, msgAndArgs.ꓸꓸꓸ);
}

public static partial bool Less(TestingT t, any e1, any e2, params ꓸꓸꓸany msgAndArgsʗp) {
    var msgAndArgs = msgAndArgsʗp;

    var (h, ok) = t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    @string failMessage = fmt.Sprintf("\"%v\" is not less than \"%v\""u8, e1, e2);
    return compareTwoValues(t, e1, e2, slice<compareResult>([compareLess]), failMessage, msgAndArgs.ꓸꓸꓸ);
}

public static partial bool LessOrEqual(TestingT t, any e1, any e2, params ꓸꓸꓸany msgAndArgsʗp) {
    var msgAndArgs = msgAndArgsʗp;

    var (h, ok) = t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    @string failMessage = fmt.Sprintf("\"%v\" is not less than or equal to \"%v\""u8, e1, e2);
    return compareTwoValues(t, e1, e2, slice<compareResult>([compareLess, compareEqual]), failMessage, msgAndArgs.ꓸꓸꓸ);
}

public static partial bool Positive(TestingT t, any e, params ꓸꓸꓸany msgAndArgsʗp) {
    var msgAndArgs = msgAndArgsʗp;

    var (h, ok) = t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    var zero = reflect.Zero(reflect.TypeOf(e));
    @string failMessage = fmt.Sprintf("\"%v\" is not positive"u8, e);
    return compareTwoValues(t, e, zero.Interface(), slice<compareResult>([compareGreater]), failMessage, msgAndArgs.ꓸꓸꓸ);
}

public static partial bool Negative(TestingT t, any e, params ꓸꓸꓸany msgAndArgsʗp) {
    var msgAndArgs = msgAndArgsʗp;

    var (h, ok) = t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    var zero = reflect.Zero(reflect.TypeOf(e));
    @string failMessage = fmt.Sprintf("\"%v\" is not negative"u8, e);
    return compareTwoValues(t, e, zero.Interface(), slice<compareResult>([compareLess]), failMessage, msgAndArgs.ꓸꓸꓸ);
}

internal static partial bool compareTwoValues(TestingT t, any e1, any e2, slice<compareResult> allowedComparesResults, @string failMessage, params ꓸꓸꓸany msgAndArgsʗp) {
    var msgAndArgs = msgAndArgsʗp.slice();

    var (h, ok) = t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }

    reflect.Kind e1Kind = reflect.ValueOf(e1).Kind();
    reflect.Kind e2Kind = reflect.ValueOf(e2).Kind();
    if (e1Kind != e2Kind) {
        return Fail(t, "Elements should be the same type"u8, msgAndArgs.ꓸꓸꓸ);
    }

    var (compareResult, isComparable) = compare(e1, e2, e1Kind);
    if (!isComparable) {
        return Fail(t, fmt.Sprintf(@"Can not compare type ""%T"""u8, e1), msgAndArgs.ꓸꓸꓸ);
    }

    if (!containsValue(allowedComparesResults, compareResult)) {
        return Fail(t, failMessage, msgAndArgs.ꓸꓸꓸ);
    }

    return true;
}

internal static bool containsValue(slice<compareResult> values, compareResult value) {
    foreach (var (_, v) in range(values)) {
        if (v == value) {
            return true;
        }
    }

    return false;
}

} // end assert_package
