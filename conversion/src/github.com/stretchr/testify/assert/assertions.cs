global using ComparisonAssertionFunc = go.Funcꓸꓸꓸ<go.github.com.stretchr.testify.assert_package.TestingT, object, object, object, bool>;
global using ValueAssertionFunc = go.Funcꓸꓸꓸ<go.github.com.stretchr.testify.assert_package.TestingT, object, object, bool>;
global using BoolAssertionFunc = go.Funcꓸꓸꓸ<go.github.com.stretchr.testify.assert_package.TestingT, bool, object, bool>;
global using ErrorAssertionFunc = go.Funcꓸꓸꓸ<go.github.com.stretchr.testify.assert_package.TestingT, go.error, object, bool>;
global using PanicAssertionFunc = go.Funcꓸꓸꓸ<go.github.com.stretchr.testify.assert_package.TestingT, go.github.com.stretchr.testify.assert_package.PanicTestFunc, object, bool>;
global using tHelper = go.github.com.stretchr.testify.assert_package.tHelperᴛ1;

namespace go.github.com.stretchr.testify;

using bufio = bufio_package;
using bytes = bytes_package;
using json = encoding.json_package;
using errors = errors_package;
using fmt = fmt_package;
using math = math_package;
using os = os_package;
using reflect = reflect_package;
using regexp = regexp_package;
using runtime = runtime_package;
using debug = global::go.runtime.debug_package;
using strings = strings_package;
using time = time_package;
using unicode = unicode_package;
using utf8 = global::go.unicode.utf8_package;
using yaml = global::go.github.com.stretchr.testify.assert.yaml_package;
using difflib = global::go.github.com.stretchr.testify.@internal.difflib_package;
using spew = global::go.github.com.stretchr.testify.@internal.spew_package;
using System.Runtime.CompilerServices;
using encoding;
using fs = io.fs_package;
using global::go.github.com.stretchr.testify.@internal;
using global::go.github.com.stretchr.testify.assert;
using global::go.runtime;
using global::go.unicode;
using io;
using io = io_package;
using ꓸꓸꓸany = variadic<any>;
using ꓸꓸꓸlabeledContent = variadic<assert_package.labeledContent>;

partial class assert_package {

partial interface TestingT {
    void Errorf(@string format, params ꓸꓸꓸany argsʗp);
}

public delegate bool /*success*/ Comparison();

public static bool ObjectsAreEqual(any expected, any actual) {
    if (expected == nil || actual == nil) {
        return AreEqual(expected, actual);
    }

    var (exp, ok) = expected._<slice<byte>>(ᐧ);
    if (!ok) {
        return reflect.DeepEqual(expected, actual);
    }

    (var act, ok) = actual._<slice<byte>>(ᐧ);
    if (!ok) {
        return false;
    }
    if (exp == nil || act == nil) {
        return exp == nil && act == nil;
    }
    return bytes.Equal(exp, act);
}

internal static any copyExportedFields(any expected) {
    if (isNil(expected)) {
        return expected;
    }

    var expectedType = reflect.TypeOf(expected);
    reflect.Kind expectedKind = expectedType.Kind();
    var expectedValue = reflect.ValueOf(expected);

    switch (expectedKind) {
    case var ᴛ when ᴛ == reflect.Struct: {
        var result = reflect.New(expectedType).Elem();
        for (nint i = 0; i < expectedType.NumField(); i++) {
            var field = expectedType.Field(i);
            var isExported = field.IsExported();
            if (isExported) {
                var fieldValue = expectedValue.Field(i);
                if (isNil(fieldValue) || isNil(fieldValue.Interface())) {
                    continue;
                }
                var newValue = copyExportedFields(fieldValue.Interface());
                result.Field(i).Set(reflect.ValueOf(newValue));
            }
        }
        return result.Interface();
    }
    case var ᴛ when ᴛ == reflect.Ptr: {
        var result = reflect.New(expectedType.Elem());
        var unexportedRemoved = copyExportedFields(expectedValue.Elem().Interface());
        result.Elem().Set(reflect.ValueOf(unexportedRemoved));
        return result.Interface();
    }
    case var ᴛ when ᴛ == reflect.Array || ᴛ == reflect.Slice: {
        reflect.Value result = new(nil);
        if (expectedKind == reflect.Array) {
            result = reflect.New(reflect.ArrayOf(expectedValue.Len(), expectedType.Elem())).Elem();
        } else {
            result = reflect.MakeSlice(expectedType, expectedValue.Len(), expectedValue.Len());
        }
        for (nint i = 0; i < expectedValue.Len(); i++) {
            var index = expectedValue.Index(i);
            if (isNil(index)) {
                continue;
            }
            var unexportedRemoved = copyExportedFields(index.Interface());
            result.Index(i).Set(reflect.ValueOf(unexportedRemoved));
        }
        return result.Interface();
    }
    case var ᴛ when ᴛ == reflect.Map: {
        var result = reflect.MakeMap(expectedType);
        foreach (var (_, k) in range(expectedValue.MapKeys())) {
            var index = expectedValue.MapIndex(k);
            var unexportedRemoved = copyExportedFields(index.Interface());
            result.SetMapIndex(k, reflect.ValueOf(unexportedRemoved));
        }
        return result.Interface();
    }
    default: {
        return expected;
    }}

}

public static bool ObjectsExportedFieldsAreEqual(any expected, any actual) {
    var expectedCleaned = copyExportedFields(expected);
    var actualCleaned = copyExportedFields(actual);
    return ObjectsAreEqualValues(expectedCleaned, actualCleaned);
}

public static partial bool ObjectsAreEqualValues(any expected, any actual) {
    if (ObjectsAreEqual(expected, actual)) {
        return true;
    }

    var expectedValue = reflect.ValueOf(expected);
    var actualValue = reflect.ValueOf(actual);
    if (!expectedValue.IsValid() || !actualValue.IsValid()) {
        return false;
    }

    var expectedType = expectedValue.Type();
    var actualType = actualValue.Type();
    if (!expectedType.ConvertibleTo(actualType)) {
        return false;
    }

    if (!isNumericType(expectedType) || !isNumericType(actualType)) {
        return reflect.DeepEqual(
            expectedValue.Convert(actualType).Interface(), actual);
    }

    if (expectedType.Size() >= actualType.Size()) {
        return AreEqual(actualValue.Convert(expectedType).Interface(), expected);
    }

    return AreEqual(expectedValue.Convert(actualType).Interface(), actual);
}

internal static partial bool isNumericType(reflect.Type t) {
    return t.Kind() >= reflect.Int && t.Kind() <= reflect.Complex128;
}

public static partial slice<@string> CallerInfo() {
    var callersᴷ = new stackAppend<@string>(moves: true);

    uintptr pc = default;
    @string @file = default;
    nint line = default;
    @string name = default;

    const nint stackFrameBufferSize = 10;
    var pcs = new slice<uintptr>(stackFrameBufferSize);

    var callers = slice<@string>([]);
    nint offset = 1;

    for (;;) {
        nint n = runtime.Callers(offset, pcs);

        if (n == 0) {
            break;
        }

        var frames = runtime.CallersFrames(pcs.slice(0, n));

        for (;;) {
            var (frame, more) = frames.Next();
            pc = frame.PC;
            @file = frame.File;
            line = frame.Line;

            if (@file == "<autogenerated>"u8) {
                break;
            }

            var f = runtime.FuncForPC(pc);
            if (f == nil) {
                break;
            }
            name = f.Name();

            if (name == "testing.tRunner"u8) {
                break;
            }

            var parts = strings.Split(@file, "/");
            if (len(parts) > 1) {
                @string filename = parts[len(parts) - 1];
                @string dir = parts[len(parts) - 2];
                if ((dir != "assert"u8 && dir != "mock"u8 && dir != "require"u8) || filename == "mock_test.go"u8) {
                    callers = append(callersᴷ, callers, fmt.Sprintf("%s:%d"u8, @file, line));
                }
            }

            nint dotPos = strings.LastIndexByte(name, (byte)'.');
            name = name.slice(dotPos + 1);
            if (isTest(name, "Test") || isTest(name, "Benchmark") || isTest(name, "Example")) {
                break;
            }

            if (!more) {
                break;
            }
        }

        offset += cap(pcs);
    }

    callers = builtin.move2heap(callersᴷ, callers);
    return callers;
}

internal static bool isTest(@string name, @string prefix) {
    if (!strings.HasPrefix(name, prefix)) {
        return false;
    }
    if (len(name) == len(prefix)) {
        return true;
    }
    var (r, _) = utf8.DecodeRuneInString(name.slice(len(prefix)));
    return !unicode.IsLower(r);
}

internal static @string messageFromMsgAndArgs(params ꓸꓸꓸany msgAndArgsʗp) {
    var msgAndArgs = msgAndArgsʗp.slice();

    if (len(msgAndArgs) == 0 || msgAndArgs == nil) {
        return "";
    }
    if (len(msgAndArgs) == 1) {
        var msg = msgAndArgs[0];
        var (msgAsStr, ok) = msg._<@string>(ᐧ); if (ok) {
            return msgAsStr;
        }
        return fmt.Sprintf("%+v"u8, msg);
    }
    if (len(msgAndArgs) > 1) {
        return fmt.Sprintf(msgAndArgs[0]._<@string>(), msgAndArgs[1..].ꓸꓸꓸ);
    }
    return "";
}

internal static @string indentMessageLines(@string message, nint longestLabelLen) {
    var outBuf = @new<bytes.Buffer>();

    var scanner = bufio.NewScanner(new strings_ReaderжReader(strings.NewReader(message)));
    for (var firstLine = true; scanner.Scan(); firstLine = false) {
        if (!firstLine) {
            fmt.Fprint(new bytes_BufferжWriter(outBuf), "\n\t" + strings.Repeat(" ", longestLabelLen + 1) + "\t");
        }
        fmt.Fprint(new bytes_BufferжWriter(outBuf), scanner.Text());
    }
    var err = scanner.Err(); if (err != nil) {
        return fmt.Sprintf("cannot display message: %s"u8, err);
    }

    return outBuf.String();
}

partial interface failNower {
    void FailNow();
}

public static partial bool FailNow(TestingT t, @string failureMessage, params ꓸꓸꓸany msgAndArgsʗp) {
    var msgAndArgs = msgAndArgsʗp;

    if (t._<tHelper>(out var h)) {
        h.Helper();
    }
    Fail(t, failureMessage, msgAndArgs.ꓸꓸꓸ);

    if (t._<failNower>(out var tΔ1)) {
        tΔ1.FailNow();
    } else {
        throw panic("test failed and t is missing `FailNow()`");
    }
    return false;
}

internal partial interface Fail_type /*dyn*/ {
    @string Name();
}

public static partial bool Fail(TestingT t, @string failureMessage, params ꓸꓸꓸany msgAndArgsʗp) {
    var msgAndArgs = msgAndArgsʗp;
    var contentᴷ = new stackAppend<labeledContent>();

    if (t._<tHelper>(out var h)) {
        h.Helper();
    }
    var content = slice<labeledContent>([
        new("Error Trace", strings.Join(CallerInfo(), "\n\t\t\t")),
        new("Error", failureMessage)
    ]);

    if (t._<Fail_type>(out var n)) {
        content = append(contentᴷ, content, new labeledContent("Test", n.Name()));
    }

    @string message = messageFromMsgAndArgs(msgAndArgs.ꓸꓸꓸ);
    if (len(message) > 0) {
        content = append(content, new labeledContent("Messages", message));
    }

    t.Errorf("\n%s", "" + labeledOutput(content.ꓸꓸꓸ));

    return false;
}

partial struct labeledContent {
    internal @string label;
    internal @string content;
}

internal static @string labeledOutput(params ꓸꓸꓸlabeledContent contentʗp) {
    var content = contentʗp.sslice();

    nint longestLabel = 0;
    foreach (var (_, v) in range(content)) {
        if (len(v.label) > longestLabel) {
            longestLabel = len(v.label);
        }
    }
    @string output = default;
    foreach (var (_, v) in range(content)) {
        output += "\t"u8 + v.label + ":"u8 + strings.Repeat(" ", longestLabel - len(v.label)) + "\t"u8 + indentMessageLines(v.content, longestLabel) + "\n"u8;
    }
    return output;
}

public static partial bool Implements(TestingT t, any interfaceObject, any @object, params ꓸꓸꓸany msgAndArgsʗp) {
    var msgAndArgs = msgAndArgsʗp.slice();

    var (h, ok) = t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    var interfaceType = reflect.TypeOf(interfaceObject).Elem();

    if (@object == nil) {
        return Fail(t, fmt.Sprintf("Cannot check if nil implements %v"u8, interfaceType), msgAndArgs.ꓸꓸꓸ);
    }
    if (!reflect.TypeOf(@object).Implements(interfaceType)) {
        return Fail(t, fmt.Sprintf("%T must implement %v"u8, @object, interfaceType), msgAndArgs.ꓸꓸꓸ);
    }

    return true;
}

public static partial bool NotImplements(TestingT t, any interfaceObject, any @object, params ꓸꓸꓸany msgAndArgsʗp) {
    var msgAndArgs = msgAndArgsʗp.slice();

    var (h, ok) = t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    var interfaceType = reflect.TypeOf(interfaceObject).Elem();

    if (@object == nil) {
        return Fail(t, fmt.Sprintf("Cannot check if nil does not implement %v"u8, interfaceType), msgAndArgs.ꓸꓸꓸ);
    }
    if (reflect.TypeOf(@object).Implements(interfaceType)) {
        return Fail(t, fmt.Sprintf("%T implements %v"u8, @object, interfaceType), msgAndArgs.ꓸꓸꓸ);
    }

    return true;
}

internal static bool isType(any expectedType, any @object) {
    return ObjectsAreEqual(reflect.TypeOf(@object), reflect.TypeOf(expectedType));
}

public static partial bool IsType(TestingT t, any expectedType, any @object, params ꓸꓸꓸany msgAndArgsʗp) {
    var msgAndArgs = msgAndArgsʗp;

    if (isType(expectedType, @object)) {
        return true;
    }
    var (h, ok) = t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    return Fail(t, fmt.Sprintf("Object expected to be of type %T, but was %T"u8, expectedType, @object), msgAndArgs.ꓸꓸꓸ);
}

public static partial bool IsNotType(TestingT t, any theType, any @object, params ꓸꓸꓸany msgAndArgsʗp) {
    var msgAndArgs = msgAndArgsʗp;

    if (!isType(theType, @object)) {
        return true;
    }
    var (h, ok) = t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    return Fail(t, fmt.Sprintf("Object type expected to be different than %T"u8, theType), msgAndArgs.ꓸꓸꓸ);
}

public static partial bool Equal(TestingT t, any expected, any actual, params ꓸꓸꓸany msgAndArgsʗp) {
    var msgAndArgs = msgAndArgsʗp.slice();

    var (h, ok) = t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    var err = validateEqualArgs(expected, actual); if (err != nil) {
        return Fail(t, fmt.Sprintf("Invalid operation: %#v == %#v (%s)"u8,
            expected, actual, err), msgAndArgs.ꓸꓸꓸ);
    }

    if (!ObjectsAreEqual(expected, actual)) {
        @string diffΔ1 = diff(expected, actual);
        (expected, actual) = formatUnequalValues(expected, actual);
        return Fail(t, fmt.Sprintf("Not equal: \n"u8 + "expected: %s\n"u8 + "actual  : %s%s"u8, expected, actual, diffΔ1), msgAndArgs.ꓸꓸꓸ);
    }

    return true;
}

internal static error validateEqualArgs(any expected, any actual) {
    if (expected == nil && actual == nil) {
        return default;
    }

    if (isFunction(expected) || isFunction(actual)) {
        return errors.New("cannot take func type as argument");
    }
    return default;
}

public static partial bool Same(TestingT t, any expected, any actual, params ꓸꓸꓸany msgAndArgsʗp) {
    var msgAndArgs = msgAndArgsʗp.slice();

    var (h, okΔ1) = t._<tHelper>(ᐧ); if (okΔ1) {
        h.Helper();
    }

    var (same, ok) = samePointers(expected, actual);
    if (!ok) {
        return Fail(t, "Both arguments must be pointers"u8, msgAndArgs.ꓸꓸꓸ);
    }

    if (!same) {
        return Fail(t, fmt.Sprintf("Not same: \n"u8 + "expected: %[2]s (%[1]T)(%[1]p)\n"u8 + "actual  : %[4]s (%[3]T)(%[3]p)"u8, expected, truncatingFormat("%#v", expected), actual, truncatingFormat("%#v", actual)), msgAndArgs.ꓸꓸꓸ);
    }

    return true;
}

public static partial bool NotSame(TestingT t, any expected, any actual, params ꓸꓸꓸany msgAndArgsʗp) {
    var msgAndArgs = msgAndArgsʗp.slice();

    var (h, okΔ1) = t._<tHelper>(ᐧ); if (okΔ1) {
        h.Helper();
    }

    var (same, ok) = samePointers(expected, actual);
    if (!ok) {
        return !(Fail(t, "Both arguments must be pointers"u8, msgAndArgs.ꓸꓸꓸ));
    }

    if (same) {
        return Fail(t, fmt.Sprintf(
            "Expected and actual point to the same object: %p %s"u8,
            expected, truncatingFormat("%#v", expected)), msgAndArgs.ꓸꓸꓸ);
    }
    return true;
}

internal static (bool same, bool ok) samePointers(any first, any second) {
    var (firstPtr, secondPtr) = (reflect.ValueOf(first), reflect.ValueOf(second));
    if (firstPtr.Kind() != reflect.Ptr || secondPtr.Kind() != reflect.Ptr) {
        return (false, false);
    }

    var (firstType, secondType) = (reflect.TypeOf(first), reflect.TypeOf(second));
    if (!AreEqual(firstType, secondType)) {
        return (false, true);
    }

    return (AreEqual(first, second), true);
}

internal static (@string e, @string a) formatUnequalValues(any expected, any actual) {
    if (!AreEqual(reflect.TypeOf(expected), reflect.TypeOf(actual))) {
        return (fmt.Sprintf("%T(%s)"u8, expected, truncatingFormat("%#v", expected)), fmt.Sprintf("%T(%s)"u8, actual, truncatingFormat("%#v", actual)));
    }
    switch (expected.type()) {
    case time.Duration: {
        return (fmt.Sprintf("%v"u8, expected), fmt.Sprintf("%v"u8, actual));
    }}

    return (truncatingFormat("%#v", expected), truncatingFormat("%#v", actual));
}

internal static @string truncatingFormat(@string format, any data) {
    @string value = fmt.Sprintf(format, data);
    nint maxMessageSize = bufio.MaxScanTokenSize / 2 - 100;
    if (len(value) > maxMessageSize) {
        value = value.slice(0, maxMessageSize) + "<... truncated>";
    }
    return value;
}

public static partial bool EqualValues(TestingT t, any expected, any actual, params ꓸꓸꓸany msgAndArgsʗp) {
    var msgAndArgs = msgAndArgsʗp;

    var (h, ok) = t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }

    if (!ObjectsAreEqualValues(expected, actual)) {
        @string diffΔ1 = diff(expected, actual);
        (expected, actual) = formatUnequalValues(expected, actual);
        return Fail(t, fmt.Sprintf("Not equal: \n"u8 + "expected: %s\n"u8 + "actual  : %s%s"u8, expected, actual, diffΔ1), msgAndArgs.ꓸꓸꓸ);
    }

    return true;
}

public static partial bool EqualExportedValues(TestingT t, any expected, any actual, params ꓸꓸꓸany msgAndArgsʗp) {
    var msgAndArgs = msgAndArgsʗp.slice();

    var (h, ok) = t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }

    var aType = reflect.TypeOf(expected);
    var bType = reflect.TypeOf(actual);

    if (!AreEqual(aType, bType)) {
        return Fail(t, fmt.Sprintf("Types expected to match exactly\n\t%v != %v"u8, aType, bType), msgAndArgs.ꓸꓸꓸ);
    }

    expected = copyExportedFields(expected);
    actual = copyExportedFields(actual);

    if (!ObjectsAreEqualValues(expected, actual)) {
        @string diffΔ1 = diff(expected, actual);
        (expected, actual) = formatUnequalValues(expected, actual);
        return Fail(t, fmt.Sprintf("Not equal (comparing only exported fields): \n"u8 + "expected: %s\n"u8 + "actual  : %s%s"u8, expected, actual, diffΔ1), msgAndArgs.ꓸꓸꓸ);
    }

    return true;
}

public static partial bool Exactly(TestingT t, any expected, any actual, params ꓸꓸꓸany msgAndArgsʗp) {
    var msgAndArgs = msgAndArgsʗp.slice();

    var (h, ok) = t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }

    var aType = reflect.TypeOf(expected);
    var bType = reflect.TypeOf(actual);

    if (!AreEqual(aType, bType)) {
        return Fail(t, fmt.Sprintf("Types expected to match exactly\n\t%v != %v"u8, aType, bType), msgAndArgs.ꓸꓸꓸ);
    }

    return Equal(t, expected, actual, msgAndArgs.ꓸꓸꓸ);
}

public static partial bool NotNil(TestingT t, any @object, params ꓸꓸꓸany msgAndArgsʗp) {
    var msgAndArgs = msgAndArgsʗp;

    if (!isNil(@object)) {
        return true;
    }
    var (h, ok) = t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    return Fail(t, "Expected value not to be nil."u8, msgAndArgs.ꓸꓸꓸ);
}

internal static bool isNil(any @object) {
    if (@object == nil) {
        return true;
    }

    var value = reflect.ValueOf(@object);
    switch (value.Kind()) {
    case var ᴛ when ᴛ == reflect.Chan || ᴛ == reflect.Func || ᴛ == reflect.Interface || ᴛ == reflect.Map || ᴛ == reflect.Ptr || ᴛ == reflect.Slice || ᴛ == reflect.UnsafePointer: {
        return value.IsNil();
    }}

    return false;
}

public static partial bool Nil(TestingT t, any @object, params ꓸꓸꓸany msgAndArgsʗp) {
    var msgAndArgs = msgAndArgsʗp;

    if (isNil(@object)) {
        return true;
    }
    var (h, ok) = t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    return Fail(t, fmt.Sprintf("Expected nil, but got: %s"u8, truncatingFormat("%#v", @object)), msgAndArgs.ꓸꓸꓸ);
}

internal static bool isEmpty(any @object) {
    if (@object == nil) {
        return true;
    }

    return isEmptyValue(reflect.ValueOf(@object));
}

internal static bool isEmptyValue(reflect.Value objValue) {
    if (objValue.IsZero()) {
        return true;
    }
    switch (objValue.Kind()) {
    case var ᴛ when ᴛ == reflect.Chan || ᴛ == reflect.Map || ᴛ == reflect.Slice: {
        return objValue.Len() == 0;
    }
    case var ᴛ when ᴛ == reflect.Ptr: {
        return isEmptyValue(objValue.Elem());
    }}

    return false;
}

public static partial bool Empty(TestingT t, any @object, params ꓸꓸꓸany msgAndArgsʗp) {
    var msgAndArgs = msgAndArgsʗp;

    var pass = isEmpty(@object);
    if (!pass) {
        var (h, ok) = t._<tHelper>(ᐧ); if (ok) {
            h.Helper();
        }
        Fail(t, fmt.Sprintf("Should be empty, but was %s"u8, truncatingFormat("%v", @object)), msgAndArgs.ꓸꓸꓸ);
    }

    return pass;
}

public static partial bool NotEmpty(TestingT t, any @object, params ꓸꓸꓸany msgAndArgsʗp) {
    var msgAndArgs = msgAndArgsʗp;

    var pass = !isEmpty(@object);
    if (!pass) {
        var (h, ok) = t._<tHelper>(ᐧ); if (ok) {
            h.Helper();
        }
        Fail(t, fmt.Sprintf("Should NOT be empty, but was %v"u8, @object), msgAndArgs.ꓸꓸꓸ);
    }

    return pass;
}

internal static (nint length, bool ok) getLen(any x) { nint length = default; bool ok = default; GoFrame ᒐ = default; try {
    var v = reflect.ValueOf(x);
    defer([GoFunc("getLen.func1")] () => {
        ok = recover() == nil;
    }, ref ᒐ);
    (length, ok) = (v.Len(), true);
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } return (length, ok); }

public static partial bool Len(TestingT t, any @object, nint length, params ꓸꓸꓸany msgAndArgsʗp) {
    var msgAndArgs = msgAndArgsʗp.slice();

    var (h, okΔ1) = t._<tHelper>(ᐧ); if (okΔ1) {
        h.Helper();
    }
    var (l, ok) = getLen(@object);
    if (!ok) {
        return Fail(t, fmt.Sprintf("%q could not be applied builtin len()"u8, truncatingFormat("%v", @object)), msgAndArgs.ꓸꓸꓸ);
    }

    if (l != length) {
        return Fail(t, fmt.Sprintf("%q should have %d item(s), but has %d"u8, truncatingFormat("%v", @object), length, l), msgAndArgs.ꓸꓸꓸ);
    }
    return true;
}

public static partial bool True(TestingT t, bool value, params ꓸꓸꓸany msgAndArgsʗp) {
    var msgAndArgs = msgAndArgsʗp;

    if (!value) {
        var (h, ok) = t._<tHelper>(ᐧ); if (ok) {
            h.Helper();
        }
        return Fail(t, "Should be true"u8, msgAndArgs.ꓸꓸꓸ);
    }

    return true;
}

public static partial bool False(TestingT t, bool value, params ꓸꓸꓸany msgAndArgsʗp) {
    var msgAndArgs = msgAndArgsʗp;

    if (value) {
        var (h, ok) = t._<tHelper>(ᐧ); if (ok) {
            h.Helper();
        }
        return Fail(t, "Should be false"u8, msgAndArgs.ꓸꓸꓸ);
    }

    return true;
}

public static partial bool NotEqual(TestingT t, any expected, any actual, params ꓸꓸꓸany msgAndArgsʗp) {
    var msgAndArgs = msgAndArgsʗp.slice();

    var (h, ok) = t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    var err = validateEqualArgs(expected, actual); if (err != nil) {
        return Fail(t, fmt.Sprintf("Invalid operation: %#v != %#v (%s)"u8,
            expected, actual, err), msgAndArgs.ꓸꓸꓸ);
    }

    if (ObjectsAreEqual(expected, actual)) {
        return Fail(t, fmt.Sprintf("Should not be: %s\n"u8, truncatingFormat("%#v", actual)), msgAndArgs.ꓸꓸꓸ);
    }

    return true;
}

public static partial bool NotEqualValues(TestingT t, any expected, any actual, params ꓸꓸꓸany msgAndArgsʗp) {
    var msgAndArgs = msgAndArgsʗp;

    var (h, ok) = t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }

    if (ObjectsAreEqualValues(expected, actual)) {
        return Fail(t, fmt.Sprintf("Should not be: %s\n"u8, truncatingFormat("%#v", actual)), msgAndArgs.ꓸꓸꓸ);
    }

    return true;
}

internal static (bool ok, bool found) containsElement(any list, any element) { bool ok = default; bool found = default; GoFrame ᒐ = default; try {
    var listValue = reflect.ValueOf(list);
    var listType = reflect.TypeOf(list);
    if (listType == nil) {
        (ok, found) = (false, false); goto ᒐdone;
    }
    reflect.Kind listKind = listType.Kind();
    defer([GoFunc("containsElement.func1")] () => {
        var e = recover(); if (e != nil) {
            ok = false;
            found = false;
        }
    }, ref ᒐ);

    if (listKind == reflect.String) {
        var elementValue = reflect.ValueOf(element);
        (ok, found) = (true, strings.Contains(listValue.String(), elementValue.String())); goto ᒐdone;
    }

    if (listKind == reflect.Map) {
        var mapKeys = listValue.MapKeys();
        for (nint i = 0; i < len(mapKeys); i++) {
            if (ObjectsAreEqual(mapKeys[i].Interface(), element)) {
                (ok, found) = (true, true); goto ᒐdone;
            }
        }
        (ok, found) = (true, false); goto ᒐdone;
    }

    for (nint i = 0; i < listValue.Len(); i++) {
        if (ObjectsAreEqual(listValue.Index(i).Interface(), element)) {
            (ok, found) = (true, true); goto ᒐdone;
        }
    }
    (ok, found) = (true, false);
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } ᒐdone: return (ok, found); }

public static partial bool Contains(TestingT t, any s, any contains, params ꓸꓸꓸany msgAndArgsʗp) {
    var msgAndArgs = msgAndArgsʗp.slice();

    var (h, okΔ1) = t._<tHelper>(ᐧ); if (okΔ1) {
        h.Helper();
    }

    var (ok, found) = containsElement(s, contains);
    if (!ok) {
        return Fail(t, fmt.Sprintf("%s could not be applied builtin len()"u8, truncatingFormat("%#v", s)), msgAndArgs.ꓸꓸꓸ);
    }
    if (!found) {
        return Fail(t, fmt.Sprintf("%s does not contain %#v"u8, truncatingFormat("%#v", s), contains), msgAndArgs.ꓸꓸꓸ);
    }

    return true;
}

public static partial bool NotContains(TestingT t, any s, any contains, params ꓸꓸꓸany msgAndArgsʗp) {
    var msgAndArgs = msgAndArgsʗp.slice();

    var (h, okΔ1) = t._<tHelper>(ᐧ); if (okΔ1) {
        h.Helper();
    }

    var (ok, found) = containsElement(s, contains);
    if (!ok) {
        return Fail(t, fmt.Sprintf("%s could not be applied builtin len()"u8, truncatingFormat("%#v", s)), msgAndArgs.ꓸꓸꓸ);
    }
    if (found) {
        return Fail(t, fmt.Sprintf("%s should not contain %#v"u8, truncatingFormat("%#v", s), contains), msgAndArgs.ꓸꓸꓸ);
    }

    return true;
}

public static bool /*ok*/ Subset(TestingT t, any list, any subset, params ꓸꓸꓸany msgAndArgsʗp) {
    var msgAndArgs = msgAndArgsʗp.slice();

    var (h, okΔ1) = t._<tHelper>(ᐧ); if (okΔ1) {
        h.Helper();
    }
    if (subset == nil) {
        return true;
    }

    reflect.Kind listKind = reflect.TypeOf(list).Kind();
    if (listKind != reflect.Array && listKind != reflect.Slice && listKind != reflect.Map) {
        return Fail(t, fmt.Sprintf("%q has an unsupported type %s"u8, list, listKind), msgAndArgs.ꓸꓸꓸ);
    }

    reflect.Kind subsetKind = reflect.TypeOf(subset).Kind();
    if (subsetKind != reflect.Array && subsetKind != reflect.Slice && subsetKind != reflect.Map) {
        return Fail(t, fmt.Sprintf("%q has an unsupported type %s"u8, subset, subsetKind), msgAndArgs.ꓸꓸꓸ);
    }

    if (subsetKind == reflect.Map && listKind == reflect.Map) {
        var subsetMap = reflect.ValueOf(subset);
        var actualMap = reflect.ValueOf(list);

        foreach (var (_, k) in range(subsetMap.MapKeys())) {
            var ev = subsetMap.MapIndex(k);
            var av = actualMap.MapIndex(k);

            if (!av.IsValid()) {
                return Fail(t, fmt.Sprintf("%s does not contain %s"u8, truncatingFormat("%#v", list), truncatingFormat("%#v", subset)), msgAndArgs.ꓸꓸꓸ);
            }
            if (!ObjectsAreEqual(ev.Interface(), av.Interface())) {
                return Fail(t, fmt.Sprintf("%s does not contain %s"u8, truncatingFormat("%#v", list), truncatingFormat("%#v", subset)), msgAndArgs.ꓸꓸꓸ);
            }
        }

        return true;
    }

    var subsetList = reflect.ValueOf(subset);
    if (subsetKind == reflect.Map) {
        var keys = new slice<any>(subsetList.Len());
        foreach (var (idx, key) in range(subsetList.MapKeys())) {
            keys[idx] = key.Interface();
        }
        subsetList = reflect.ValueOf(keys);
    }
    for (nint i = 0; i < subsetList.Len(); i++) {
        var element = subsetList.Index(i).Interface();
        var (okΔ2, found) = containsElement(list, element);
        if (!okΔ2) {
            return Fail(t, fmt.Sprintf("%#v could not be applied builtin len()"u8, list), msgAndArgs.ꓸꓸꓸ);
        }
        if (!found) {
            return Fail(t, fmt.Sprintf("%s does not contain %#v"u8, truncatingFormat("%#v", list), element), msgAndArgs.ꓸꓸꓸ);
        }
    }

    return true;
}

public static bool /*ok*/ NotSubset(TestingT t, any list, any subset, params ꓸꓸꓸany msgAndArgsʗp) {
    var msgAndArgs = msgAndArgsʗp.slice();

    var (h, okΔ1) = t._<tHelper>(ᐧ); if (okΔ1) {
        h.Helper();
    }
    if (subset == nil) {
        return Fail(t, "nil is the empty set which is a subset of every set"u8, msgAndArgs.ꓸꓸꓸ);
    }

    reflect.Kind listKind = reflect.TypeOf(list).Kind();
    if (listKind != reflect.Array && listKind != reflect.Slice && listKind != reflect.Map) {
        return Fail(t, fmt.Sprintf("%#v has an unsupported type %s"u8, list, listKind), msgAndArgs.ꓸꓸꓸ);
    }

    reflect.Kind subsetKind = reflect.TypeOf(subset).Kind();
    if (subsetKind != reflect.Array && subsetKind != reflect.Slice && subsetKind != reflect.Map) {
        return Fail(t, fmt.Sprintf("%#v has an unsupported type %s"u8, subset, subsetKind), msgAndArgs.ꓸꓸꓸ);
    }

    if (subsetKind == reflect.Map && listKind == reflect.Map) {
        var subsetMap = reflect.ValueOf(subset);
        var actualMap = reflect.ValueOf(list);

        foreach (var (_, k) in range(subsetMap.MapKeys())) {
            var ev = subsetMap.MapIndex(k);
            var av = actualMap.MapIndex(k);

            if (!av.IsValid()) {
                return true;
            }
            if (!ObjectsAreEqual(ev.Interface(), av.Interface())) {
                return true;
            }
        }

        return Fail(t, fmt.Sprintf("%s is a subset of %s"u8, truncatingFormat("%#v", subset), truncatingFormat("%#v", list)), msgAndArgs.ꓸꓸꓸ);
    }

    var subsetList = reflect.ValueOf(subset);
    if (subsetKind == reflect.Map) {
        var keys = new slice<any>(subsetList.Len());
        foreach (var (idx, key) in range(subsetList.MapKeys())) {
            keys[idx] = key.Interface();
        }
        subsetList = reflect.ValueOf(keys);
    }
    for (nint i = 0; i < subsetList.Len(); i++) {
        var element = subsetList.Index(i).Interface();
        var (okΔ2, found) = containsElement(list, element);
        if (!okΔ2) {
            return Fail(t, fmt.Sprintf("%#v could not be applied builtin len()"u8, list), msgAndArgs.ꓸꓸꓸ);
        }
        if (!found) {
            return true;
        }
    }

    return Fail(t, fmt.Sprintf("%s is a subset of %s"u8, truncatingFormat("%#v", subset), truncatingFormat("%#v", list)), msgAndArgs.ꓸꓸꓸ);
}

public static partial bool /*ok*/ ElementsMatch(TestingT t, any listA, any listB, params ꓸꓸꓸany msgAndArgsʗp) {
    var msgAndArgs = msgAndArgsʗp.slice();

    var (h, okΔ1) = t._<tHelper>(ᐧ); if (okΔ1) {
        h.Helper();
    }
    if (isEmpty(listA) && isEmpty(listB)) {
        return true;
    }

    if (!isList(t, listA, msgAndArgs.ꓸꓸꓸ) || !isList(t, listB, msgAndArgs.ꓸꓸꓸ)) {
        return false;
    }

    var (extraA, extraB) = diffLists(listA, listB);

    if (len(extraA) == 0 && len(extraB) == 0) {
        return true;
    }

    return Fail(t, formatListDiff(listA, listB, extraA, extraB), msgAndArgs.ꓸꓸꓸ);
}

internal static partial bool /*ok*/ isList(TestingT t, any list, params ꓸꓸꓸany msgAndArgsʗp) {
    var msgAndArgs = msgAndArgsʗp;

    reflect.Kind kind = reflect.TypeOf(list).Kind();
    if (kind != reflect.Array && kind != reflect.Slice) {
        return Fail(t, fmt.Sprintf("%q has an unsupported type %s, expecting array or slice"u8, list, kind),
            msgAndArgs.ꓸꓸꓸ);
    }
    return true;
}

internal static (slice<any> extraA, slice<any> extraB) diffLists(any listA, any listB) {
    slice<any> extraA = default;
    slice<any> extraB = default;
    var extraAᴷ = new stackAppend<any>(moves: true);
    var extraBᴷ = new stackAppend<any>(moves: true);

    var aValue = reflect.ValueOf(listA);
    var bValue = reflect.ValueOf(listB);

    nint aLen = aValue.Len();
    nint bLen = bValue.Len();

    var visited = new slice<bool>(bLen);
    for (nint i = 0; i < aLen; i++) {
        var element = aValue.Index(i).Interface();
        var found = false;
        for (nint j = 0; j < bLen; j++) {
            if (visited[j]) {
                continue;
            }
            if (ObjectsAreEqual(bValue.Index(j).Interface(), element)) {
                visited[j] = true;
                found = true;
                break;
            }
        }
        if (!found) {
            extraA = append(extraAᴷ, extraA, element);
        }
    }

    for (nint j = 0; j < bLen; j++) {
        if (visited[j]) {
            continue;
        }
        extraB = append(extraBᴷ, extraB, bValue.Index(j).Interface());
    }

    extraA = builtin.move2heap(extraAᴷ, extraA);
    extraB = builtin.move2heap(extraBᴷ, extraB);
    return (extraA, extraB);
}

internal static @string formatListDiff(any listA, any listB, slice<any> extraA, slice<any> extraB) {
    ref var msg = ref heap(new bytes.Buffer(), out var Ꮡmsg);

    msg.WriteString("elements differ");
    if (len(extraA) > 0) {
        msg.WriteString("\n\nextra elements in list A:\n");
        msg.WriteString(ᏑspewConfig.Sdump((any)(extraA)));
    }
    if (len(extraB) > 0) {
        msg.WriteString("\n\nextra elements in list B:\n");
        msg.WriteString(ᏑspewConfig.Sdump((any)(extraB)));
    }
    msg.WriteString("\n\nlistA:\n");
    msg.WriteString(ᏑspewConfig.Sdump(listA));
    msg.WriteString("\n\nlistB:\n");
    msg.WriteString(ᏑspewConfig.Sdump(listB));

    return Ꮡmsg.String();
}

public static partial bool /*ok*/ NotElementsMatch(TestingT t, any listA, any listB, params ꓸꓸꓸany msgAndArgsʗp) {
    var msgAndArgs = msgAndArgsʗp.slice();

    var (h, okΔ1) = t._<tHelper>(ᐧ); if (okΔ1) {
        h.Helper();
    }
    if (isEmpty(listA) && isEmpty(listB)) {
        return Fail(t, "listA and listB contain the same elements", (any)(msgAndArgs));
    }

    if (!isList(t, listA, msgAndArgs.ꓸꓸꓸ)) {
        return Fail(t, "listA is not a list type"u8, msgAndArgs.ꓸꓸꓸ);
    }
    if (!isList(t, listB, msgAndArgs.ꓸꓸꓸ)) {
        return Fail(t, "listB is not a list type"u8, msgAndArgs.ꓸꓸꓸ);
    }

    var (extraA, extraB) = diffLists(listA, listB);
    if (len(extraA) == 0 && len(extraB) == 0) {
        return Fail(t, "listA and listB contain the same elements", (any)(msgAndArgs));
    }

    return true;
}

public static partial bool Condition(TestingT t, Comparison comp, params ꓸꓸꓸany msgAndArgsʗp) {
    var msgAndArgs = msgAndArgsʗp;

    var (h, ok) = t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    var result = comp();
    if (!result) {
        Fail(t, "Condition failed!"u8, msgAndArgs.ꓸꓸꓸ);
    }
    return result;
}

public delegate void PanicTestFunc();

internal static (bool didPanic, any message, @string stack) didPanic(PanicTestFunc f) { bool didPanic = default; any message = default; @string stack = default; GoFrame ᒐ = default; try {
    didPanic = true;

    defer([MethodImpl(MethodImplOptions.NoInlining), GoFunc("didPanic.func1")] () => {
        message = recover();
        if (didPanic) {
            stack = (@string)debug.Stack();
        }
    }, ref ᒐ);

    f();
    didPanic = false;
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } return (didPanic, message, stack); }

public static partial bool Panics(TestingT t, PanicTestFunc f, params ꓸꓸꓸany msgAndArgsʗp) {
    var msgAndArgs = msgAndArgsʗp;

    var (h, ok) = t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }

    var (funcDidPanic, panicValue, _) = didPanic(f); if (!funcDidPanic) {
        return Fail(t, fmt.Sprintf("func %#v should panic\n\tPanic value:\t%#v"u8, (f).OrTypedNilFunc(), panicValue), msgAndArgs.ꓸꓸꓸ);
    }

    return true;
}

public static partial bool PanicsWithValue(TestingT t, any expected, PanicTestFunc f, params ꓸꓸꓸany msgAndArgsʗp) {
    var msgAndArgs = msgAndArgsʗp.slice();

    var (h, ok) = t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }

    var (funcDidPanic, panicValue, panickedStack) = didPanic(f);
    if (!funcDidPanic) {
        return Fail(t, fmt.Sprintf("func %#v should panic\n\tPanic value:\t%#v"u8, (f).OrTypedNilFunc(), panicValue), msgAndArgs.ꓸꓸꓸ);
    }
    if (!AreEqual(panicValue, expected)) {
        return Fail(t, fmt.Sprintf("func %#v should panic with value:\t%#v\n\tPanic value:\t%#v\n\tPanic stack:\t%s"u8, (f).OrTypedNilFunc(), expected, panicValue, panickedStack), msgAndArgs.ꓸꓸꓸ);
    }

    return true;
}

public static partial bool PanicsWithError(TestingT t, @string errString, PanicTestFunc f, params ꓸꓸꓸany msgAndArgsʗp) {
    var msgAndArgs = msgAndArgsʗp.slice();

    var (h, ok) = t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }

    var (funcDidPanic, panicValue, panickedStack) = didPanic(f);
    if (!funcDidPanic) {
        return Fail(t, fmt.Sprintf("func %#v should panic\n\tPanic value:\t%#v"u8, (f).OrTypedNilFunc(), panicValue), msgAndArgs.ꓸꓸꓸ);
    }
    var (panicErr, isError) = panicValue._<error>(ᐧ);
    if (!isError || panicErr.Error() != errString) {
        @string msg = fmt.Sprintf("func %#v should panic with error message:\t%#v\n"u8, (f).OrTypedNilFunc(), errString);
        if (isError) {
            msg += fmt.Sprintf("\tError message:\t%#v\n"u8, panicErr.Error());
        }
        msg += fmt.Sprintf("\tPanic value:\t%#v\n"u8, panicValue);
        msg += fmt.Sprintf("\tPanic stack:\t%s\n"u8, panickedStack);
        return Fail(t, msg, msgAndArgs.ꓸꓸꓸ);
    }

    return true;
}

public static partial bool NotPanics(TestingT t, PanicTestFunc f, params ꓸꓸꓸany msgAndArgsʗp) {
    var msgAndArgs = msgAndArgsʗp;

    var (h, ok) = t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }

    var (funcDidPanic, panicValue, panickedStack) = didPanic(f); if (funcDidPanic) {
        return Fail(t, fmt.Sprintf("func %#v should not panic\n\tPanic value:\t%v\n\tPanic stack:\t%s"u8, (f).OrTypedNilFunc(), panicValue, panickedStack), msgAndArgs.ꓸꓸꓸ);
    }

    return true;
}

public static partial bool WithinDuration(TestingT t, time.Time expected, time.Time actual, time.Duration delta, params ꓸꓸꓸany msgAndArgsʗp) {
    var msgAndArgs = msgAndArgsʗp;

    var (h, ok) = t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }

    var dt = expected.Sub(actual);
    if (dt < -delta || dt > delta) {
        return Fail(t, fmt.Sprintf("Max difference between %v and %v allowed is %v, but difference was %v"u8, expected, actual, delta, dt), msgAndArgs.ꓸꓸꓸ);
    }

    return true;
}

public static partial bool WithinRange(TestingT t, time.Time actual, time.Time start, time.Time end, params ꓸꓸꓸany msgAndArgsʗp) {
    var msgAndArgs = msgAndArgsʗp.slice();

    var (h, ok) = t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }

    if (end.Before(start)) {
        return Fail(t, "Start should be before end"u8, msgAndArgs.ꓸꓸꓸ);
    }

    if (actual.Before(start)) {
        return Fail(t, fmt.Sprintf("Time %v expected to be in time range %v to %v, but is before the range"u8, actual, start, end), msgAndArgs.ꓸꓸꓸ);
    } else if (actual.After(end)) {
        return Fail(t, fmt.Sprintf("Time %v expected to be in time range %v to %v, but is after the range"u8, actual, start, end), msgAndArgs.ꓸꓸꓸ);
    }

    return true;
}

internal static (float64, bool) toFloat(any x) {
    float64 xf = default;
    var xok = true;

    switch (x.type()) {
    case nuint xn: {
        xf = (float64)xn;
        break;
    }
    case uint8 xn: {
        xf = (float64)xn;
        break;
    }
    case uint16 xn: {
        xf = (float64)xn;
        break;
    }
    case uint32 xn: {
        xf = (float64)xn;
        break;
    }
    case uint64 xn: {
        xf = (float64)xn;
        break;
    }
    case nint xn: {
        xf = (float64)xn;
        break;
    }
    case int8 xn: {
        xf = (float64)xn;
        break;
    }
    case int16 xn: {
        xf = (float64)xn;
        break;
    }
    case int32 xn: {
        xf = (float64)xn;
        break;
    }
    case int64 xn: {
        xf = (float64)xn;
        break;
    }
    case float32 xn: {
        xf = (float64)xn;
        break;
    }
    case float64 xn: {
        xf = xn;
        break;
    }
    case time.Duration xn: {
        xf = (float64)xn;
        break;
    }
    default: {
        var xn = x;
        xok = false;
        break;
    }}

    return (xf, xok);
}

public static partial bool InDelta(TestingT t, any expected, any actual, float64 delta, params ꓸꓸꓸany msgAndArgsʗp) {
    var msgAndArgs = msgAndArgsʗp.slice();

    var (h, ok) = t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }

    var (af, aok) = toFloat(expected);
    var (bf, bok) = toFloat(actual);

    if (!aok || !bok) {
        return Fail(t, "Parameters must be numerical"u8, msgAndArgs.ꓸꓸꓸ);
    }

    if (math.IsNaN(af) && math.IsNaN(bf)) {
        return true;
    }

    if (math.IsNaN(af)) {
        return Fail(t, "Expected must not be NaN"u8, msgAndArgs.ꓸꓸꓸ);
    }

    if (math.IsNaN(bf)) {
        return Fail(t, fmt.Sprintf("Expected %v with delta %v, but was NaN"u8, expected, delta), msgAndArgs.ꓸꓸꓸ);
    }

    var dt = af - bf;
    if (dt < -delta || dt > delta) {
        return Fail(t, fmt.Sprintf("Max difference between %v and %v allowed is %v, but difference was %v"u8, expected, actual, delta, dt), msgAndArgs.ꓸꓸꓸ);
    }

    return true;
}

public static bool InDeltaSlice(TestingT t, any expected, any actual, float64 delta, params ꓸꓸꓸany msgAndArgsʗp) {
    var msgAndArgs = msgAndArgsʗp.slice();

    var (h, ok) = t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    if (expected == nil || actual == nil || reflect.TypeOf(actual).Kind() != reflect.Slice || reflect.TypeOf(expected).Kind() != reflect.Slice) {
        return Fail(t, "Parameters must be slice"u8, msgAndArgs.ꓸꓸꓸ);
    }

    var actualSlice = reflect.ValueOf(actual);
    var expectedSlice = reflect.ValueOf(expected);

    for (nint i = 0; i < actualSlice.Len(); i++) {
        var result = InDelta(t, actualSlice.Index(i).Interface(), expectedSlice.Index(i).Interface(), delta, msgAndArgs.ꓸꓸꓸ);
        if (!result) {
            return result;
        }
    }

    return true;
}

public static bool InDeltaMapValues(TestingT t, any expected, any actual, float64 delta, params ꓸꓸꓸany msgAndArgsʗp) {
    var msgAndArgs = msgAndArgsʗp.slice();

    var (h, ok) = t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    if (expected == nil || actual == nil || reflect.TypeOf(actual).Kind() != reflect.Map || reflect.TypeOf(expected).Kind() != reflect.Map) {
        return Fail(t, "Arguments must be maps"u8, msgAndArgs.ꓸꓸꓸ);
    }

    var expectedMap = reflect.ValueOf(expected);
    var actualMap = reflect.ValueOf(actual);

    if (expectedMap.Len() != actualMap.Len()) {
        return Fail(t, "Arguments must have the same number of keys"u8, msgAndArgs.ꓸꓸꓸ);
    }

    foreach (var (_, k) in range(expectedMap.MapKeys())) {
        var ev = expectedMap.MapIndex(k);
        var av = actualMap.MapIndex(k);

        if (!ev.IsValid()) {
            return Fail(t, fmt.Sprintf("missing key %q in expected map"u8, k), msgAndArgs.ꓸꓸꓸ);
        }

        if (!av.IsValid()) {
            return Fail(t, fmt.Sprintf("missing key %q in actual map"u8, k), msgAndArgs.ꓸꓸꓸ);
        }

        if (!InDelta(
            t,
            ev.Interface(),
            av.Interface(),
            delta,
            msgAndArgs.ꓸꓸꓸ)) {
            return false;
        }
    }

    return true;
}

internal static (float64, error) calcRelativeError(any expected, any actual) {
    var (af, aok) = toFloat(expected);
    var (bf, bok) = toFloat(actual);
    if (!aok || !bok) {
        return (0D, fmt.Errorf("Parameters must be numerical"u8));
    }
    if (math.IsNaN(af) && math.IsNaN(bf)) {
        return (0D, default);
    }
    if (math.IsNaN(af)) {
        return (0D, errors.New("expected value must not be NaN"));
    }
    if (af == 0D) {
        return (0D, fmt.Errorf("expected value must have a value other than zero to calculate the relative error"u8));
    }
    if (math.IsNaN(bf)) {
        return (0D, errors.New("actual value must not be NaN"));
    }

    return (math.Abs(af - bf) / math.Abs(af), default);
}

public static partial bool InEpsilon(TestingT t, any expected, any actual, float64 epsilon, params ꓸꓸꓸany msgAndArgsʗp) {
    var msgAndArgs = msgAndArgsʗp.slice();

    var (h, ok) = t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    if (math.IsNaN(epsilon)) {
        return Fail(t, "epsilon must not be NaN"u8, msgAndArgs.ꓸꓸꓸ);
    }
    var (actualEpsilon, err) = calcRelativeError(expected, actual);
    if (err != nil) {
        return Fail(t, err.Error(), msgAndArgs.ꓸꓸꓸ);
    }
    if (math.IsNaN(actualEpsilon)) {
        return Fail(t, "relative error is NaN"u8, msgAndArgs.ꓸꓸꓸ);
    }
    if (actualEpsilon > epsilon) {
        return Fail(t, fmt.Sprintf("Relative error is too high: %#v (expected)\n"u8 + "        < %#v (actual)"u8, epsilon, actualEpsilon), msgAndArgs.ꓸꓸꓸ);
    }

    return true;
}

public static bool InEpsilonSlice(TestingT t, any expected, any actual, float64 epsilon, params ꓸꓸꓸany msgAndArgsʗp) {
    var msgAndArgs = msgAndArgsʗp.slice();

    var (h, ok) = t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }

    if (expected == nil || actual == nil) {
        return Fail(t, "Parameters must be slice"u8, msgAndArgs.ꓸꓸꓸ);
    }

    var expectedSlice = reflect.ValueOf(expected);
    var actualSlice = reflect.ValueOf(actual);

    if (expectedSlice.Type().Kind() != reflect.Slice) {
        return Fail(t, "Expected value must be slice"u8, msgAndArgs.ꓸꓸꓸ);
    }

    nint expectedLen = expectedSlice.Len();
    if (!IsType(t, expected, actual) || !Len(t, actual, expectedLen)) {
        return false;
    }

    for (nint i = 0; i < expectedLen; i++) {
        if (!InEpsilon(t, expectedSlice.Index(i).Interface(), actualSlice.Index(i).Interface(), epsilon, "at index %d", i)) {
            return false;
        }
    }

    return true;
}

public static partial bool NoError(TestingT t, error err, params ꓸꓸꓸany msgAndArgsʗp) {
    var msgAndArgs = msgAndArgsʗp;

    if (err != nil) {
        var (h, ok) = t._<tHelper>(ᐧ); if (ok) {
            h.Helper();
        }
        return Fail(t, fmt.Sprintf("Received unexpected error:\n%s"u8, truncatingFormat("%+v", err)), msgAndArgs.ꓸꓸꓸ);
    }

    return true;
}

public static partial bool Error(TestingT t, error err, params ꓸꓸꓸany msgAndArgsʗp) {
    var msgAndArgs = msgAndArgsʗp;

    if (err == nil) {
        var (h, ok) = t._<tHelper>(ᐧ); if (ok) {
            h.Helper();
        }
        return Fail(t, "An error is expected but got nil."u8, msgAndArgs.ꓸꓸꓸ);
    }

    return true;
}

public static partial bool EqualError(TestingT t, error theError, @string errString, params ꓸꓸꓸany msgAndArgsʗp) {
    var msgAndArgs = msgAndArgsʗp.slice();

    var (h, ok) = t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    if (!Error(t, theError, msgAndArgs.ꓸꓸꓸ)) {
        return false;
    }
    @string expected = errString;
    @string actual = theError.Error();
    if (expected != actual) {
        return Fail(t, fmt.Sprintf("Error message not equal:\n"u8 + "expected: %q\n"u8 + "actual  : %s"u8, expected, truncatingFormat("%q", actual)), msgAndArgs.ꓸꓸꓸ);
    }
    return true;
}

public static partial bool ErrorContains(TestingT t, error theError, @string contains, params ꓸꓸꓸany msgAndArgsʗp) {
    var msgAndArgs = msgAndArgsʗp.slice();

    var (h, ok) = t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    if (!Error(t, theError, msgAndArgs.ꓸꓸꓸ)) {
        return false;
    }

    @string actual = theError.Error();
    if (!strings.Contains(actual, contains)) {
        return Fail(t, fmt.Sprintf("Error %s does not contain %#v"u8, truncatingFormat("%#v", actual), contains), msgAndArgs.ꓸꓸꓸ);
    }

    return true;
}

internal static bool matchRegexp(any rx, any str) {
    ж<regexp.Regexp> r = default;
    var (rr, ok) = rx._<ж<regexp.Regexp>>(ᐧ); if (ok) {
        r = rr;
    } else {
        r = regexp.MustCompile(fmt.Sprint(rx));
    }

    switch (str.type()) {
    case slice<byte> v: {
        return r.Match(v);
    }
    case @string v: {
        return r.MatchString(v);
    }
    default: {
        var v = str;
        return r.MatchString(fmt.Sprint(v));
    }}
}

public static partial bool Regexp(TestingT t, any rx, any str, params ꓸꓸꓸany msgAndArgsʗp) {
    var msgAndArgs = msgAndArgsʗp;

    var (h, ok) = t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }

    var match = matchRegexp(rx, str);

    if (!match) {
        Fail(t, fmt.Sprintf("Expect \"%v\" to match \"%v\""u8, str, rx), msgAndArgs.ꓸꓸꓸ);
    }

    return match;
}

public static partial bool NotRegexp(TestingT t, any rx, any str, params ꓸꓸꓸany msgAndArgsʗp) {
    var msgAndArgs = msgAndArgsʗp;

    var (h, ok) = t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    var match = matchRegexp(rx, str);

    if (match) {
        Fail(t, fmt.Sprintf("Expect \"%v\" to NOT match \"%v\""u8, str, rx), msgAndArgs.ꓸꓸꓸ);
    }

    return !match;
}

public static partial bool Zero(TestingT t, any i, params ꓸꓸꓸany msgAndArgsʗp) {
    var msgAndArgs = msgAndArgsʗp;

    var (h, ok) = t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    if (i != nil && !reflect.DeepEqual(i, reflect.Zero(reflect.TypeOf(i)).Interface())) {
        return Fail(t, fmt.Sprintf("Should be zero, but was %s"u8, truncatingFormat("%v", i)), msgAndArgs.ꓸꓸꓸ);
    }
    return true;
}

public static partial bool NotZero(TestingT t, any i, params ꓸꓸꓸany msgAndArgsʗp) {
    var msgAndArgs = msgAndArgsʗp;

    var (h, ok) = t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    if (i == nil || reflect.DeepEqual(i, reflect.Zero(reflect.TypeOf(i)).Interface())) {
        return Fail(t, fmt.Sprintf("Should not be zero, but was %v"u8, i), msgAndArgs.ꓸꓸꓸ);
    }
    return true;
}

public static partial bool FileExists(TestingT t, @string path, params ꓸꓸꓸany msgAndArgsʗp) {
    var msgAndArgs = msgAndArgsʗp.slice();

    var (h, ok) = t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    var (info, err) = os.Lstat(path);
    if (err != nil) {
        if (os.IsNotExist(err)) {
            return Fail(t, fmt.Sprintf("unable to find file %q"u8, path), msgAndArgs.ꓸꓸꓸ);
        }
        return Fail(t, fmt.Sprintf("error when running os.Lstat(%q): %s"u8, path, err), msgAndArgs.ꓸꓸꓸ);
    }
    if (info.IsDir()) {
        return Fail(t, fmt.Sprintf("%q is a directory"u8, path), msgAndArgs.ꓸꓸꓸ);
    }
    return true;
}

public static partial bool NoFileExists(TestingT t, @string path, params ꓸꓸꓸany msgAndArgsʗp) {
    var msgAndArgs = msgAndArgsʗp;

    var (h, ok) = t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    var (info, err) = os.Lstat(path);
    if (err != nil) {
        return true;
    }
    if (info.IsDir()) {
        return true;
    }
    return Fail(t, fmt.Sprintf("file %q exists"u8, path), msgAndArgs.ꓸꓸꓸ);
}

public static partial bool DirExists(TestingT t, @string path, params ꓸꓸꓸany msgAndArgsʗp) {
    var msgAndArgs = msgAndArgsʗp.slice();

    var (h, ok) = t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    var (info, err) = os.Lstat(path);
    if (err != nil) {
        if (os.IsNotExist(err)) {
            return Fail(t, fmt.Sprintf("unable to find file %q"u8, path), msgAndArgs.ꓸꓸꓸ);
        }
        return Fail(t, fmt.Sprintf("error when running os.Lstat(%q): %s"u8, path, err), msgAndArgs.ꓸꓸꓸ);
    }
    if (!info.IsDir()) {
        return Fail(t, fmt.Sprintf("%q is a file"u8, path), msgAndArgs.ꓸꓸꓸ);
    }
    return true;
}

public static partial bool NoDirExists(TestingT t, @string path, params ꓸꓸꓸany msgAndArgsʗp) {
    var msgAndArgs = msgAndArgsʗp;

    var (h, ok) = t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    var (info, err) = os.Lstat(path);
    if (err != nil) {
        if (os.IsNotExist(err)) {
            return true;
        }
        return true;
    }
    if (!info.IsDir()) {
        return true;
    }
    return Fail(t, fmt.Sprintf("directory %q exists"u8, path), msgAndArgs.ꓸꓸꓸ);
}

public static partial bool JSONEq(TestingT t, @string expected, @string actual, params ꓸꓸꓸany msgAndArgsʗp) {
    var msgAndArgs = msgAndArgsʗp.slice();

    var (h, ok) = t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    ref var expectedJSONAsInterface = ref heap<any>(out var ᏑexpectedJSONAsInterface);
    ref var actualJSONAsInterface = ref heap<any>(out var ᏑactualJSONAsInterface);

    {
        var err = json.Unmarshal(slice<byte>(expected), ᏑexpectedJSONAsInterface); if (err != nil) {
            return Fail(t, fmt.Sprintf("Expected value ('%s') is not valid json.\nJSON parsing error: '%s'"u8, expected, err.Error()), msgAndArgs.ꓸꓸꓸ);
        }
    }

    if (actual == expected) {
        return true;
    }

    {
        var err = json.Unmarshal(slice<byte>(actual), ᏑactualJSONAsInterface); if (err != nil) {
            return Fail(t, fmt.Sprintf("Input ('%s') needs to be valid json.\nJSON parsing error: '%s'"u8, actual, err.Error()), msgAndArgs.ꓸꓸꓸ);
        }
    }

    return Equal(t, expectedJSONAsInterface, actualJSONAsInterface, msgAndArgs.ꓸꓸꓸ);
}

public static partial bool YAMLEq(TestingT t, @string expected, @string actual, params ꓸꓸꓸany msgAndArgsʗp) {
    var msgAndArgs = msgAndArgsʗp.slice();

    var (h, ok) = t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    ref var expectedYAMLAsInterface = ref heap<any>(out var ᏑexpectedYAMLAsInterface);
    ref var actualYAMLAsInterface = ref heap<any>(out var ᏑactualYAMLAsInterface);

    {
        var err = yaml.Unmarshal(slice<byte>(expected), ᏑexpectedYAMLAsInterface); if (err != nil) {
            return Fail(t, fmt.Sprintf("Expected value ('%s') is not valid yaml.\nYAML parsing error: '%s'"u8, expected, err.Error()), msgAndArgs.ꓸꓸꓸ);
        }
    }

    if (actual == expected) {
        return true;
    }

    {
        var err = yaml.Unmarshal(slice<byte>(actual), ᏑactualYAMLAsInterface); if (err != nil) {
            return Fail(t, fmt.Sprintf("Input ('%s') needs to be valid yaml.\nYAML error: '%s'"u8, actual, err.Error()), msgAndArgs.ꓸꓸꓸ);
        }
    }

    return Equal(t, expectedYAMLAsInterface, actualYAMLAsInterface, msgAndArgs.ꓸꓸꓸ);
}

internal static partial (reflect.Type, reflect.Kind) typeAndKind(any v) {
    var t = reflect.TypeOf(v);
    reflect.Kind k = t.Kind();

    if (k == reflect.Ptr) {
        t = t.Elem();
        k = t.Kind();
    }
    return (t, k);
}

internal static @string diff(any expected, any actual) {
    if (expected == nil || actual == nil) {
        return "";
    }

    var (et, ek) = typeAndKind(expected);
    var (at, _) = typeAndKind(actual);

    if (!AreEqual(et, at)) {
        return "";
    }

    if (ek != reflect.Struct && ek != reflect.Map && ek != reflect.Slice && ek != reflect.Array && ek != reflect.String) {
        return "";
    }

    @string e = default, a = default;

    switch (et) {
    case var ᴛ when AreEqual(ᴛ, reflect.TypeOf("")): {
        e = reflect.ValueOf(expected).String();
        a = reflect.ValueOf(actual).String();
        break;
    }
    case var ᴛ when AreEqual(ᴛ, reflect.TypeOf(new time.Time())): {
        e = ᏑspewConfigStringerEnabled.Sdump(expected);
        a = ᏑspewConfigStringerEnabled.Sdump(actual);
        break;
    }
    default: {
        e = ᏑspewConfig.Sdump(expected);
        a = ᏑspewConfig.Sdump(actual);
        break;
    }}

    var (diff, _) = difflib.GetUnifiedDiffString(new difflib.UnifiedDiff(
        A: difflib.SplitLines(e),
        B: difflib.SplitLines(a),
        FromFile: "Expected",
        FromDate: "",
        ToFile: "Actual",
        ToDate: "",
        Context: 1
    ));

    return "\n\nDiff:\n"u8 + diff;
}

internal static partial bool isFunction(any arg) {
    if (arg == nil) {
        return false;
    }
    return reflect.TypeOf(arg).Kind() == reflect.Func;
}

[GoLazy] partial class lazyᴛspewConfig { internal static readonly ж<spew.ConfigState> ᏑspewConfig = new StaticBox<spew.ConfigState>(new spew.ConfigState(
    Indent: " ",
    DisablePointerAddresses: true,
    DisableCapacities: true,
    SortKeys: true,
    DisableMethods: true,
    MaxDepth: 10
)); }
internal static ref spew.ConfigState spewConfig => ref ((StaticBox<spew.ConfigState>)ᏑspewConfig).ValueSlot;

internal static readonly ж<spew.ConfigState> ᏑspewConfigStringerEnabled = new StaticBox<spew.ConfigState>(new spew.ConfigState(
    Indent: " ",
    DisablePointerAddresses: true,
    DisableCapacities: true,
    SortKeys: true,
    MaxDepth: 10
));
internal static ref spew.ConfigState spewConfigStringerEnabled => ref ((StaticBox<spew.ConfigState>)ᏑspewConfigStringerEnabled).ValueSlot;

partial interface tHelperᴛ1 /*dyn*/ {
    void Helper();
}

public static partial bool Eventually(TestingT t, Func<bool> condition, time.Duration waitFor, time.Duration tick, params ꓸꓸꓸany msgAndArgsʗp) { GoFrame ᒐ = default; try {
    var msgAndArgs = msgAndArgsʗp.slice();

    var (h, ok) = t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }

    var ch = new channel<bool>(1);
    var chʗ1 = ch;
    [GoFunc("Eventually.func1")] void checkCond() {
        chʗ1.ᐸꟷ(condition());
    }

    var timer = time.NewTimer(waitFor);
    var timerʗ1 = timer;
    defer(() => timerʗ1.Stop(), ref ᒐ);

    var ticker = time.NewTicker(tick);
    var tickerʗ1 = ticker;
    defer(tickerʗ1.Stop, ref ᒐ);

    /*<-*/channel<time.Time> tickC = /*<-*/channel<time.Time>.RecvOnly;

    var checkCondʗ1 = checkCond;
    goǃ(checkCondʗ1);

    for (;;) {
        var selᴛ1 = timer.C;
        var tickCᴛ1 = tickC;
        var chᴛ1 = ch;
        switch (select(ᐸꟷ(selᴛ1, ꓸꓸꓸ), ᐸꟷ(tickCᴛ1, ꓸꓸꓸ), ᐸꟷ(chᴛ1, ꓸꓸꓸ))) {
        case 0 when selᴛ1.ꟷᐳ(out _): {
            return Fail(t, "Condition never satisfied"u8, msgAndArgs.ꓸꓸꓸ);
        }
        case 1 when tickCᴛ1.ꟷᐳ(out _): {
            tickC = default;
            var checkCondʗ2 = checkCond;
            goǃ(checkCondʗ2);
            break;
        }
        case 2 when chᴛ1.ꟷᐳ(out var v): {
            if (v) {
                return true;
            }
            tickC = ticker.C;
            break;
        }}
    }
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); return default; } finally { ᒐ.Run(); } }

partial struct CollectT {
    internal slice<error> errors;
}

internal static void Helper⁔(/*this*/ CollectT _) { }

internal static void Errorf⁔(/*this*/ ref CollectT c, @string format, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp;

    var evalᴛ1 = fmt.Errorf(format, args.ꓸꓸꓸ);
    c.errors = append(c.errors, evalᴛ1);
}

internal static void FailNow⁔(/*this*/ ref CollectT c) {
    c.fail();
    runtime.Goexit();
}

internal static void Reset⁔(/*this*/ ref CollectT _) {
    throw panic("Reset() is deprecated");
}

internal static void Copy⁔(/*this*/ ref CollectT _Δp0, TestingT _Δp1) {
    throw panic("Copy() is deprecated");
}

internal static void fail⁔(/*this*/ ref CollectT c) {
    if (!c.failed()) {
        c.errors = [];
    }
}

internal static bool failed⁔(/*this*/ ref CollectT c) {
    return c.errors != nil;
}

public static partial bool EventuallyWithT(TestingT t, Action<ж<CollectT>> condition, time.Duration waitFor, time.Duration tick, params ꓸꓸꓸany msgAndArgsʗp) { GoFrame ᒐ = default; try {
    var msgAndArgs = msgAndArgsʗp.slice();

    var (h, ok) = t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }

    slice<error> lastFinishedTickErrs = default;
    var ch = new channel<ж<CollectT>>(1);

    var chʗ1 = ch;
    [GoFunc("EventuallyWithT.func1")] void checkCond() { GoFrame ᒐ = default; try {
        var collect = @new<CollectT>();
        var chʗ2 = chʗ1;
        var collectʗ1 = collect;
        defer([GoFunc("EventuallyWithT.func1.1")] () => {
            chʗ2.ᐸꟷ(collectʗ1);
        }, ref ᒐ);
        condition(collect);
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

    var timer = time.NewTimer(waitFor);
    var timerʗ1 = timer;
    defer(() => timerʗ1.Stop(), ref ᒐ);

    var ticker = time.NewTicker(tick);
    var tickerʗ1 = ticker;
    defer(tickerʗ1.Stop, ref ᒐ);

    /*<-*/channel<time.Time> tickC = /*<-*/channel<time.Time>.RecvOnly;

    var checkCondʗ1 = checkCond;
    goǃ(checkCondʗ1);

    for (;;) {
        var selᴛ4 = timer.C;
        var tickCᴛ1 = tickC;
        var chᴛ1 = ch;
        switch (select(ᐸꟷ(selᴛ4, ꓸꓸꓸ), ᐸꟷ(tickCᴛ1, ꓸꓸꓸ), ᐸꟷ(chᴛ1, ꓸꓸꓸ))) {
        case 0 when selᴛ4.ꟷᐳ(out _): {
            foreach (var (_, err) in range(lastFinishedTickErrs)) {
                t.Errorf("%v", err);
            }
            return Fail(t, "Condition never satisfied"u8, msgAndArgs.ꓸꓸꓸ);
        }
        case 1 when tickCᴛ1.ꟷᐳ(out _): {
            tickC = default;
            var checkCondʗ2 = checkCond;
            goǃ(checkCondʗ2);
            break;
        }
        case 2 when chᴛ1.ꟷᐳ(out var collect): {
            if (!collect.failed()) {
                return true;
            }
            lastFinishedTickErrs = collect.errors;
            tickC = ticker.C;
            break;
        }}
    }
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); return default; } finally { ᒐ.Run(); } }

public static partial bool Never(TestingT t, Func<bool> condition, time.Duration waitFor, time.Duration tick, params ꓸꓸꓸany msgAndArgsʗp) { GoFrame ᒐ = default; try {
    var msgAndArgs = msgAndArgsʗp.slice();

    var (h, ok) = t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }

    var ch = new channel<bool>(1);
    var chʗ1 = ch;
    [GoFunc("Never.func1")] void checkCond() {
        chʗ1.ᐸꟷ(condition());
    }

    var timer = time.NewTimer(waitFor);
    var timerʗ1 = timer;
    defer(() => timerʗ1.Stop(), ref ᒐ);

    var ticker = time.NewTicker(tick);
    var tickerʗ1 = ticker;
    defer(tickerʗ1.Stop, ref ᒐ);

    /*<-*/channel<time.Time> tickC = /*<-*/channel<time.Time>.RecvOnly;

    var checkCondʗ1 = checkCond;
    goǃ(checkCondʗ1);

    for (;;) {
        var selᴛ7 = timer.C;
        var tickCᴛ1 = tickC;
        var chᴛ1 = ch;
        switch (select(ᐸꟷ(selᴛ7, ꓸꓸꓸ), ᐸꟷ(tickCᴛ1, ꓸꓸꓸ), ᐸꟷ(chᴛ1, ꓸꓸꓸ))) {
        case 0 when selᴛ7.ꟷᐳ(out _): {
            return true;
        }
        case 1 when tickCᴛ1.ꟷᐳ(out _): {
            tickC = default;
            var checkCondʗ2 = checkCond;
            goǃ(checkCondʗ2);
            break;
        }
        case 2 when chᴛ1.ꟷᐳ(out var v): {
            if (v) {
                return Fail(t, "Condition satisfied"u8, msgAndArgs.ꓸꓸꓸ);
            }
            tickC = ticker.C;
            break;
        }}
    }
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); return default; } finally { ᒐ.Run(); } }

public static partial bool ErrorIs(TestingT t, error err, error target, params ꓸꓸꓸany msgAndArgsʗp) {
    var msgAndArgs = msgAndArgsʗp.slice();

    var (h, ok) = t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    if (errors.Is(err, target)) {
        return true;
    }

    @string expectedText = default;
    if (target != nil) {
        expectedText = target.Error();
        if (err == nil) {
            return Fail(t, fmt.Sprintf("Expected error with %q in chain but got nil."u8, expectedText), msgAndArgs.ꓸꓸꓸ);
        }
    }

    @string chain = buildErrorChainString(err, false);

    return Fail(t, fmt.Sprintf("Target error should be in err chain:\n"u8 + "expected: %s\n"u8 + "in chain: %s"u8, truncatingFormat("%q", expectedText), truncatingFormat("%s", chain)), msgAndArgs.ꓸꓸꓸ);
}

public static partial bool NotErrorIs(TestingT t, error err, error target, params ꓸꓸꓸany msgAndArgsʗp) {
    var msgAndArgs = msgAndArgsʗp;

    var (h, ok) = t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    if (!errors.Is(err, target)) {
        return true;
    }

    @string expectedText = default;
    if (target != nil) {
        expectedText = target.Error();
    }

    @string chain = buildErrorChainString(err, false);

    return Fail(t, fmt.Sprintf("Target error should not be in err chain:\n"u8 + "found: %s\n"u8 + "in chain: %s"u8, truncatingFormat("%q", expectedText), truncatingFormat("%s", chain)), msgAndArgs.ꓸꓸꓸ);
}

public static partial bool ErrorAs(TestingT t, error err, any target, params ꓸꓸꓸany msgAndArgsʗp) {
    var msgAndArgs = msgAndArgsʗp.slice();

    var (h, ok) = t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    if (errors.As(err, target)) {
        return true;
    }

    @string expectedType = reflect.TypeOf(target).Elem().String();
    if (err == nil) {
        return Fail(t, fmt.Sprintf("An error is expected but got nil.\n"u8 + "expected: %s"u8, expectedType), msgAndArgs.ꓸꓸꓸ);
    }

    @string chain = buildErrorChainString(err, true);

    return Fail(t, fmt.Sprintf("Should be in error chain:\n"u8 + "expected: %s\n"u8 + "in chain: %s"u8, expectedType, truncatingFormat("%s", chain)), msgAndArgs.ꓸꓸꓸ);
}

public static partial bool NotErrorAs(TestingT t, error err, any target, params ꓸꓸꓸany msgAndArgsʗp) {
    var msgAndArgs = msgAndArgsʗp;

    var (h, ok) = t._<tHelper>(ᐧ); if (ok) {
        h.Helper();
    }
    if (!errors.As(err, target)) {
        return true;
    }

    @string chain = buildErrorChainString(err, true);

    return Fail(t, fmt.Sprintf("Target error should not be in err chain:\n"u8 + "found: %s\n"u8 + "in chain: %s"u8, reflect.TypeOf(target).Elem().String(), truncatingFormat("%s", chain)), msgAndArgs.ꓸꓸꓸ);
}

internal partial interface unwrapAll_type /*dyn*/ {
    error Unwrap();
}

internal partial interface unwrapAll_typeᴛ1 /*dyn*/ {
    slice<error> Unwrap();
}

internal static slice<error> /*errs*/ unwrapAll(error err) {
    slice<error> errs = default;

    errs = append(errs, err);
    switch (err.type()) {
    case {} Δx when Δx._<unwrapAll_type>(out var x): {
        err = x.Unwrap();
        if (err == nil) {
            return errs;
        }
        errs = appendꓸꓸꓸ(errs, unwrapAll(err));
        break;
    }
    case {} Δx when Δx._<unwrapAll_typeᴛ1>(out var x): {
        foreach (var (_, errΔ1) in range(x.Unwrap())) {
            errs = appendꓸꓸꓸ(errs, unwrapAll(errΔ1));
        }
        break;
    }}
    return errs;
}

internal static @string buildErrorChainString(error err, bool withType) {
    if (err == nil) {
        return "";
    }

    @string chain = default;
    var errs = unwrapAll(err);
    foreach (var i in range(len(errs))) {
        if (i != 0) {
            chain += "\n\t"u8;
        }
        chain += fmt.Sprintf("%q"u8, errs[i].Error());
        if (withType) {
            chain += fmt.Sprintf(" (%T)"u8, errs[i]);
        }
    }
    return chain;
}

} // end assert_package
