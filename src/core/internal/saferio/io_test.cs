// Copyright 2022 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.
namespace go.@internal;

using bytes = bytes_package;
using io = io_package;
using testing = testing_package;
using static go.@internal.saferio_package;

partial class saferio_internal_test_package {

// Hoisted @string literals (single allocation; Go keeps these in RODATA)
internal static ref readonly @string smallˢ => ref smallˢᵇ;
private static readonly @string smallˢᵇ = "small"u8;
internal static ref readonly @string largeˢ => ref largeˢᵇ;
private static readonly @string largeˢᵇ = "large"u8;
internal static readonly object largeReadSucceededˢ = (@string)"large read succeeded unexpectedly"u8;
internal static ref readonly @string maxintˢ => ref maxintˢᵇ;
private static readonly @string maxintˢᵇ = "maxint"u8;
internal static ref readonly @string smallEofˢ => ref smallEofˢᵇ;
private static readonly @string smallEofˢᵇ = "small-EOF"u8;
internal static ref readonly @string largeEofˢ => ref largeEofˢᵇ;
private static readonly @string largeEofˢᵇ = "large-EOF"u8;
internal static ref readonly @string largeUnexpectedEOFˢ => ref largeUnexpectedEOFˢᵇ;
private static readonly @string largeUnexpectedEOFˢᵇ = "large-UnexpectedEOF"u8;

public static void TestReadData(ж<testing.T> t) {
    UntypedInt count = 100;
    var input = bytes.Repeat([(byte)'a'], count);

    var inputʗ1 = input;
    t.Run(smallˢ, [GoFunc("TestReadData.func1")] (ж<testing.T> tΔ1) => {
        var (got, err) = ReadData(new saferio_internal_test_package.bytes_ReaderжReader(bytes.NewReader(inputʗ1)), count);
        if (err != nil) {
            tΔ1.Fatal(err);
        }
        if (!bytes.Equal(got, inputʗ1)) {
            tΔ1.Errorf("got %v, want %v", got, inputʗ1);
        }
    });

    var inputʗ2 = input;
    t.Run(largeˢ, [GoFunc("TestReadData.func2")] (ж<testing.T> tΔ2) => {
        var (_, err) = ReadData(new saferio_internal_test_package.bytes_ReaderжReader(bytes.NewReader(inputʗ2)), (uint64)10 << 30);
        if (err == nil) {
            tΔ2.Error(largeReadSucceededˢ);
        }
    });

    var inputʗ3 = input;
    t.Run(maxintˢ, [GoFunc("TestReadData.func3")] (ж<testing.T> tΔ3) => {
        var (_, err) = ReadData(new saferio_internal_test_package.bytes_ReaderжReader(bytes.NewReader(inputʗ3)), (uint64)1 << 62);
        if (err == nil) {
            tΔ3.Error(largeReadSucceededˢ);
        }
    });

    t.Run(smallEofˢ, [GoFunc("TestReadData.func4")] (ж<testing.T> tΔ4) => {
        var (_, err) = ReadData(new saferio_internal_test_package.bytes_ReaderжReader(bytes.NewReader(default)), chunk - 1);
        if (!AreEqual(err, io.EOF)) {
            tΔ4.Errorf("ReadData = %v, want io.EOF", err);
        }
    });

    t.Run(largeEofˢ, [GoFunc("TestReadData.func5")] (ж<testing.T> tΔ5) => {
        var (_, err) = ReadData(new saferio_internal_test_package.bytes_ReaderжReader(bytes.NewReader(default)), chunk + 1);
        if (!AreEqual(err, io.EOF)) {
            tΔ5.Errorf("ReadData = %v, want io.EOF", err);
        }
    });

    t.Run(largeUnexpectedEOFˢ, [GoFunc("TestReadData.func6")] (ж<testing.T> tΔ6) => {
        var (_, err) = ReadData(new saferio_internal_test_package.bytes_ReaderжReader(bytes.NewReader(new slice<byte>(chunk))), chunk + 1);
        if (!AreEqual(err, io.ErrUnexpectedEOF)) {
            tΔ6.Errorf("ReadData = %v, want io.ErrUnexpectedEOF", err);
        }
    });
}

// Hoisted @string literals (single allocation; Go keeps these in RODATA)
internal static ref readonly @string sectionReaderˢ => ref sectionReaderˢᵇ;
private static readonly @string sectionReaderˢᵇ = "SectionReader"u8;

public static void TestReadDataAt(ж<testing.T> t) {
    UntypedInt count = 100;
    var input = bytes.Repeat([(byte)'a'], count);

    var inputʗ1 = input;
    t.Run(smallˢ, [GoFunc("TestReadDataAt.func1")] (ж<testing.T> tΔ1) => {
        var (got, err) = ReadDataAt(new saferio_internal_test_package.bytes_ReaderжReaderAt(bytes.NewReader(inputʗ1)), count, 0);
        if (err != nil) {
            tΔ1.Fatal(err);
        }
        if (!bytes.Equal(got, inputʗ1)) {
            tΔ1.Errorf("got %v, want %v", got, inputʗ1);
        }
    });

    var inputʗ2 = input;
    t.Run(largeˢ, [GoFunc("TestReadDataAt.func2")] (ж<testing.T> tΔ2) => {
        var (_, err) = ReadDataAt(new saferio_internal_test_package.bytes_ReaderжReaderAt(bytes.NewReader(inputʗ2)), (uint64)10 << 30, 0);
        if (err == nil) {
            tΔ2.Error(largeReadSucceededˢ);
        }
    });

    var inputʗ3 = input;
    t.Run(maxintˢ, [GoFunc("TestReadDataAt.func3")] (ж<testing.T> tΔ3) => {
        var (_, err) = ReadDataAt(new saferio_internal_test_package.bytes_ReaderжReaderAt(bytes.NewReader(inputʗ3)), (uint64)1 << 62, 0);
        if (err == nil) {
            tΔ3.Error(largeReadSucceededˢ);
        }
    });

    var inputʗ4 = input;
    t.Run(sectionReaderˢ, [GoFunc("TestReadDataAt.func4")] (ж<testing.T> tΔ4) => {
        // Reading 0 bytes from an io.SectionReader at the end
        // of the section will return EOF, but ReadDataAt
        // should succeed and return 0 bytes.
        var sr = io.NewSectionReader(new saferio_internal_test_package.bytes_ReaderжReaderAt(bytes.NewReader(inputʗ4)), 0, 0);
        var (got, err) = ReadDataAt(new io.SectionReaderжReaderAt(sr), 0, 0);
        if (err != nil) {
            tΔ4.Fatal(err);
        }
        if (len(got) > 0) {
            tΔ4.Errorf("got %d bytes, expected 0", len(got));
        }
    });
}

// Hoisted @string literals (single allocation; Go keeps these in RODATA)
internal static readonly object sliceCapFailedˢ = (@string)"SliceCap failed unexpectedly"u8;
internal static ref readonly @string overflowˢ => ref overflowˢᵇ;
private static readonly @string overflowˢᵇ = "overflow"u8;

public static void TestSliceCap(ж<testing.T> t) {
    t.Run(smallˢ, [GoFunc("TestSliceCap.func1")] (ж<testing.T> tΔ1) => {
        nint c = SliceCap<nint>(10);
        if (c != 10) {
            tΔ1.Errorf("got capacity %d, want %d", c, (nint)10);
        }
    });

    t.Run(largeˢ, [GoFunc("TestSliceCap.func2")] (ж<testing.T> tΔ2) => {
        nint c = SliceCap<byte>((uint64)1 << 30);
        if (c < 0) {
            tΔ2.Error(sliceCapFailedˢ);
        } else if (c == 1 << 30) {
            tΔ2.Errorf("got capacity %d which is too high", c);
        }
    });

    t.Run(maxintˢ, [GoFunc("TestSliceCap.func3")] (ж<testing.T> tΔ3) => {
        nint c = SliceCap<byte>((uint64)1 << 63);
        if (c >= 0) {
            tΔ3.Errorf("SliceCap returned %d, expected failure", c);
        }
    });

    t.Run(overflowˢ, [GoFunc("TestSliceCap.func4")] (ж<testing.T> tΔ4) => {
        nint c = SliceCap<int64>((uint64)1 << 62);
        if (c >= 0) {
            tΔ4.Errorf("SliceCap returned %d, expected failure", c);
        }
    });
}

} // end saferio_internal_test_package
