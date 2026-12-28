namespace go.github.com.BurntSushi.toml.@internal.toml_test;

using bytes = bytes_package;
using context = context_package;
using embed = embed_package;
using json = encoding.json_package;
using errors = errors_package;
using fmt = fmt_package;
using fs = io.fs_package;
using exec = os.exec_package;
using path = path_package;
using filepath = go.path.filepath_package;
using sort = sort_package;
using strings = strings_package;
using sync = sync_package;
using time = time_package;
using toml = go.github.com.BurntSushi.toml_package;
using encoding;
using go.github.com.BurntSushi;
using go.path;
using io;
using io = io_package;
using os;
using ꓸꓸꓸany = variadic<any>;

partial class tomltest_package {

public partial struct testType /*num:uint8*/;

public static testType TypeValid => /* iota */ 0;
public static testType TypeInvalid => 1;

internal static embed.FS embeddedTests = go.embed_package.ΔEmbedFS(typeof(tomltest_package).Assembly, "go.embed/github.com/BurntSushi/toml/internal/toml-test/", ["tests/", "tests/.gitattributes", "tests/invalid/", "tests/valid/", "tests/version.toml", "tests/invalid/array/", "tests/invalid/bool/", "tests/invalid/control/", "tests/invalid/datetime/", "tests/invalid/encoding/", "tests/invalid/float/", "tests/invalid/inline-table/", "tests/invalid/integer/", "tests/invalid/key/", "tests/invalid/local-date/", "tests/invalid/local-datetime/", "tests/invalid/local-time/", "tests/invalid/spec-1.0.0/", "tests/invalid/spec-1.1.0/", "tests/invalid/string/", "tests/invalid/table/", "tests/invalid/array/array.multi", "tests/invalid/array/double-comma-01.toml", "tests/invalid/array/double-comma-02.toml", "tests/invalid/array/extend-defined-aot.toml", "tests/invalid/array/extending-table.toml", "tests/invalid/array/missing-separator-01.toml", "tests/invalid/array/missing-separator-02.toml", "tests/invalid/array/no-close-01.toml", "tests/invalid/array/no-close-02.toml", "tests/invalid/array/no-close-03.toml", "tests/invalid/array/no-close-04.toml", "tests/invalid/array/no-close-05.toml", "tests/invalid/array/no-close-06.toml", "tests/invalid/array/no-close-07.toml", "tests/invalid/array/no-close-08.toml", "tests/invalid/array/no-close-table-01.toml", "tests/invalid/array/no-close-table-02.toml", "tests/invalid/array/no-comma-01.toml", "tests/invalid/array/no-comma-02.toml", "tests/invalid/array/no-comma-03.toml", "tests/invalid/array/only-comma-01.toml", "tests/invalid/array/only-comma-02.toml", "tests/invalid/array/tables-01.toml", "tests/invalid/array/tables-02.toml", "tests/invalid/array/text-after-array-entries.toml", "tests/invalid/array/text-before-array-separator.toml", "tests/invalid/array/text-in-array.toml", "tests/invalid/bool/almost-false-with-extra.toml", "tests/invalid/bool/almost-false.toml", "tests/invalid/bool/almost-true-with-extra.toml", "tests/invalid/bool/almost-true.toml", "tests/invalid/bool/bool.multi", "tests/invalid/bool/capitalized-false.toml", "tests/invalid/bool/capitalized-true.toml", "tests/invalid/bool/just-f.toml", "tests/invalid/bool/just-t.toml", "tests/invalid/bool/mixed-case-false.toml", "tests/invalid/bool/mixed-case-true.toml", "tests/invalid/bool/mixed-case.toml", "tests/invalid/bool/starting-same-false.toml", "tests/invalid/bool/starting-same-true.toml", "tests/invalid/bool/wrong-case-false.toml", "tests/invalid/bool/wrong-case-true.toml", "tests/invalid/control/bare-cr.toml", "tests/invalid/control/bare-formfeed.toml", "tests/invalid/control/bare-null.toml", "tests/invalid/control/bare-vertical-tab.toml", "tests/invalid/control/comment-cr.toml", "tests/invalid/control/comment-del.toml", "tests/invalid/control/comment-ff.toml", "tests/invalid/control/comment-lf.toml", "tests/invalid/control/comment-null.toml", "tests/invalid/control/comment-us.toml", "tests/invalid/control/control.multi", "tests/invalid/control/multi-cr.toml", "tests/invalid/control/multi-del.toml", "tests/invalid/control/multi-lf.toml", "tests/invalid/control/multi-null.toml", "tests/invalid/control/multi-us.toml", "tests/invalid/control/only-ff.toml", "tests/invalid/control/only-null.toml", "tests/invalid/control/only-vt.toml", "tests/invalid/control/rawmulti-cr.toml", "tests/invalid/control/rawmulti-del.toml", "tests/invalid/control/rawmulti-lf.toml", "tests/invalid/control/rawmulti-null.toml", "tests/invalid/control/rawmulti-us.toml", "tests/invalid/control/rawstring-cr.toml", "tests/invalid/control/rawstring-del.toml", "tests/invalid/control/rawstring-lf.toml", "tests/invalid/control/rawstring-null.toml", "tests/invalid/control/rawstring-us.toml", "tests/invalid/control/string-bs.toml", "tests/invalid/control/string-cr.toml", "tests/invalid/control/string-del.toml", "tests/invalid/control/string-lf.toml", "tests/invalid/control/string-null.toml", "tests/invalid/control/string-us.toml", "tests/invalid/datetime/day-zero.toml", "tests/invalid/datetime/feb-29.toml", "tests/invalid/datetime/feb-30.toml", "tests/invalid/datetime/hour-over.toml", "tests/invalid/datetime/mday-over.toml", "tests/invalid/datetime/mday-under.toml", "tests/invalid/datetime/minute-over.toml", "tests/invalid/datetime/month-over.toml", "tests/invalid/datetime/month-under.toml", "tests/invalid/datetime/no-date-time-sep.toml", "tests/invalid/datetime/no-leads-month.toml", "tests/invalid/datetime/no-leads-with-milli.toml", "tests/invalid/datetime/no-leads.toml", "tests/invalid/datetime/no-secs.toml", "tests/invalid/datetime/no-t.toml", "tests/invalid/datetime/no-year-month-sep.toml", "tests/invalid/datetime/offset-minus-minute-1digit.toml", "tests/invalid/datetime/offset-minus-no-hour-minute-sep.toml", "tests/invalid/datetime/offset-minus-no-hour-minute.toml", "tests/invalid/datetime/offset-minus-no-minute.toml", "tests/invalid/datetime/offset-overflow-hour.toml", "tests/invalid/datetime/offset-overflow-minute.toml", "tests/invalid/datetime/offset-plus-minute-1digit.toml", "tests/invalid/datetime/offset-plus-no-hour-minute-sep.toml", "tests/invalid/datetime/offset-plus-no-hour-minute.toml", "tests/invalid/datetime/offset-plus-no-minute.toml", "tests/invalid/datetime/only-T.toml", "tests/invalid/datetime/only-TZ.toml", "tests/invalid/datetime/only-Tdot.toml", "tests/invalid/datetime/second-over.toml", "tests/invalid/datetime/second-trailing-dot.toml", "tests/invalid/datetime/second-trailing-dotz.toml", "tests/invalid/datetime/time-no-leads.toml", "tests/invalid/datetime/trailing-x.toml", "tests/invalid/datetime/y10k.toml", "tests/invalid/encoding/bad-codepoint.toml", "tests/invalid/encoding/bad-utf8-at-end.toml", "tests/invalid/encoding/bad-utf8-in-array.toml", "tests/invalid/encoding/bad-utf8-in-comment.toml", "tests/invalid/encoding/bad-utf8-in-multiline-literal.toml", "tests/invalid/encoding/bad-utf8-in-multiline.toml", "tests/invalid/encoding/bad-utf8-in-string-literal.toml", "tests/invalid/encoding/bad-utf8-in-string.toml", "tests/invalid/encoding/bom-not-at-start-01.toml", "tests/invalid/encoding/bom-not-at-start-02.toml", "tests/invalid/encoding/ideographic-space.toml", "tests/invalid/encoding/utf16-bom.toml", "tests/invalid/encoding/utf16-comment.toml", "tests/invalid/encoding/utf16-key.toml", "tests/invalid/float/double-dot-01.toml", "tests/invalid/float/double-dot-02.toml", "tests/invalid/float/exp-dot-01.toml", "tests/invalid/float/exp-dot-02.toml", "tests/invalid/float/exp-dot-03.toml", "tests/invalid/float/exp-double-e-01.toml", "tests/invalid/float/exp-double-e-02.toml", "tests/invalid/float/exp-double-us.toml", "tests/invalid/float/exp-leading-us.toml", "tests/invalid/float/exp-trailing-us-01.toml", "tests/invalid/float/exp-trailing-us-02.toml", "tests/invalid/float/exp-trailing-us.toml", "tests/invalid/float/float.multi", "tests/invalid/float/inf-capital.toml", "tests/invalid/float/inf-incomplete-01.toml", "tests/invalid/float/inf-incomplete-02.toml", "tests/invalid/float/inf-incomplete-03.toml", "tests/invalid/float/inf_underscore.toml", "tests/invalid/float/leading-dot-neg.toml", "tests/invalid/float/leading-dot-plus.toml", "tests/invalid/float/leading-dot.toml", "tests/invalid/float/leading-us.toml", "tests/invalid/float/leading-zero-neg.toml", "tests/invalid/float/leading-zero-plus.toml", "tests/invalid/float/leading-zero.toml", "tests/invalid/float/nan-capital.toml", "tests/invalid/float/nan-incomplete-01.toml", "tests/invalid/float/nan-incomplete-02.toml", "tests/invalid/float/nan-incomplete-03.toml", "tests/invalid/float/nan_underscore.toml", "tests/invalid/float/trailing-dot-01.toml", "tests/invalid/float/trailing-dot-02.toml", "tests/invalid/float/trailing-dot-min.toml", "tests/invalid/float/trailing-dot-plus.toml", "tests/invalid/float/trailing-dot.toml", "tests/invalid/float/trailing-exp-dot.toml", "tests/invalid/float/trailing-exp-minus.toml", "tests/invalid/float/trailing-exp-plus.toml", "tests/invalid/float/trailing-exp.toml", "tests/invalid/float/trailing-us-exp-01.toml", "tests/invalid/float/trailing-us-exp-02.toml", "tests/invalid/float/trailing-us.toml", "tests/invalid/float/us-after-dot.toml", "tests/invalid/float/us-before-dot.toml", "tests/invalid/inline-table/bad-key-syntax.toml", "tests/invalid/inline-table/double-comma.toml", "tests/invalid/inline-table/duplicate-key-01.toml", "tests/invalid/inline-table/duplicate-key-02.toml", "tests/invalid/inline-table/duplicate-key-03.toml", "tests/invalid/inline-table/duplicate-key-04.toml", "tests/invalid/inline-table/empty-01.toml", "tests/invalid/inline-table/empty-02.toml", "tests/invalid/inline-table/empty-03.toml", "tests/invalid/inline-table/linebreak-01.toml", "tests/invalid/inline-table/linebreak-02.toml", "tests/invalid/inline-table/linebreak-03.toml", "tests/invalid/inline-table/linebreak-04.toml", "tests/invalid/inline-table/no-close-01.toml", "tests/invalid/inline-table/no-close-02.toml", "tests/invalid/inline-table/no-comma-01.toml", "tests/invalid/inline-table/no-comma-02.toml", "tests/invalid/inline-table/overwrite-01.toml", "tests/invalid/inline-table/overwrite-02.toml", "tests/invalid/inline-table/overwrite-03.toml", "tests/invalid/inline-table/overwrite-04.toml", "tests/invalid/inline-table/overwrite-05.toml", "tests/invalid/inline-table/overwrite-06.toml", "tests/invalid/inline-table/overwrite-07.toml", "tests/invalid/inline-table/overwrite-08.toml", "tests/invalid/inline-table/overwrite-09.toml", "tests/invalid/inline-table/overwrite-10.toml", "tests/invalid/inline-table/trailing-comma.toml", "tests/invalid/integer/capital-bin.toml", "tests/invalid/integer/capital-hex.toml", "tests/invalid/integer/capital-oct.toml", "tests/invalid/integer/double-sign-nex.toml", "tests/invalid/integer/double-sign-plus.toml", "tests/invalid/integer/double-us.toml", "tests/invalid/integer/incomplete-bin.toml", "tests/invalid/integer/incomplete-hex.toml", "tests/invalid/integer/incomplete-oct.toml", "tests/invalid/integer/integer.multi", "tests/invalid/integer/invalid-bin.toml", "tests/invalid/integer/invalid-hex-01.toml", "tests/invalid/integer/invalid-hex-02.toml", "tests/invalid/integer/invalid-hex-03.toml", "tests/invalid/integer/invalid-oct.toml", "tests/invalid/integer/leading-us-bin.toml", "tests/invalid/integer/leading-us-hex.toml", "tests/invalid/integer/leading-us-oct.toml", "tests/invalid/integer/leading-us.toml", "tests/invalid/integer/leading-zero-01.toml", "tests/invalid/integer/leading-zero-02.toml", "tests/invalid/integer/leading-zero-03.toml", "tests/invalid/integer/leading-zero-sign-01.toml", "tests/invalid/integer/leading-zero-sign-02.toml", "tests/invalid/integer/leading-zero-sign-03.toml", "tests/invalid/integer/negative-bin.toml", "tests/invalid/integer/negative-hex.toml", "tests/invalid/integer/negative-oct.toml", "tests/invalid/integer/positive-bin.toml", "tests/invalid/integer/positive-hex.toml", "tests/invalid/integer/positive-oct.toml", "tests/invalid/integer/text-after-integer.toml", "tests/invalid/integer/trailing-us-bin.toml", "tests/invalid/integer/trailing-us-hex.toml", "tests/invalid/integer/trailing-us-oct.toml", "tests/invalid/integer/trailing-us.toml", "tests/invalid/integer/us-after-bin.toml", "tests/invalid/integer/us-after-hex.toml", "tests/invalid/integer/us-after-oct.toml", "tests/invalid/key/after-array.toml", "tests/invalid/key/after-table.toml", "tests/invalid/key/after-value.toml", "tests/invalid/key/bare-invalid-character-01.toml", "tests/invalid/key/bare-invalid-character-02.toml", "tests/invalid/key/dot.toml", "tests/invalid/key/dotdot.toml", "tests/invalid/key/dotted-redefine-table-01.toml", "tests/invalid/key/dotted-redefine-table-02.toml", "tests/invalid/key/duplicate-keys-01.toml", "tests/invalid/key/duplicate-keys-02.toml", "tests/invalid/key/duplicate-keys-03.toml", "tests/invalid/key/duplicate-keys-04.toml", "tests/invalid/key/duplicate-keys-05.toml", "tests/invalid/key/duplicate-keys-06.toml", "tests/invalid/key/duplicate-keys-07.toml", "tests/invalid/key/duplicate-keys-08.toml", "tests/invalid/key/duplicate-keys-09.toml", "tests/invalid/key/empty.toml", "tests/invalid/key/end-in-escape.toml", "tests/invalid/key/escape.toml", "tests/invalid/key/hash.toml", "tests/invalid/key/multiline-key-01.toml", "tests/invalid/key/multiline-key-02.toml", "tests/invalid/key/multiline-key-03.toml", "tests/invalid/key/multiline-key-04.toml", "tests/invalid/key/newline-01.toml", "tests/invalid/key/newline-02.toml", "tests/invalid/key/newline-03.toml", "tests/invalid/key/newline-04.toml", "tests/invalid/key/newline-05.toml", "tests/invalid/key/newline-06.toml", "tests/invalid/key/no-eol-01.toml", "tests/invalid/key/no-eol-02.toml", "tests/invalid/key/no-eol-03.toml", "tests/invalid/key/no-eol-04.toml", "tests/invalid/key/no-eol-05.toml", "tests/invalid/key/no-eol-06.toml", "tests/invalid/key/no-eol-07.toml", "tests/invalid/key/only-float.toml", "tests/invalid/key/only-int.toml", "tests/invalid/key/only-str.toml", "tests/invalid/key/open-bracket.toml", "tests/invalid/key/partial-quoted.toml", "tests/invalid/key/quoted-unclosed-01.toml", "tests/invalid/key/quoted-unclosed-02.toml", "tests/invalid/key/single-open-bracket.toml", "tests/invalid/key/space.toml", "tests/invalid/key/special-character.toml", "tests/invalid/key/start-bracket.toml", "tests/invalid/key/start-dot.toml", "tests/invalid/key/two-equals-01.toml", "tests/invalid/key/two-equals-02.toml", "tests/invalid/key/two-equals-03.toml", "tests/invalid/key/without-value-01.toml", "tests/invalid/key/without-value-02.toml", "tests/invalid/key/without-value-03.toml", "tests/invalid/key/without-value-04.toml", "tests/invalid/key/without-value-05.toml", "tests/invalid/key/without-value-06.toml", "tests/invalid/key/without-value-07.toml", "tests/invalid/local-date/day-1digit.toml", "tests/invalid/local-date/feb-29.toml", "tests/invalid/local-date/feb-30.toml", "tests/invalid/local-date/mday-over.toml", "tests/invalid/local-date/mday-under.toml", "tests/invalid/local-date/month-over.toml", "tests/invalid/local-date/month-under.toml", "tests/invalid/local-date/no-leads-with-milli.toml", "tests/invalid/local-date/no-leads.toml", "tests/invalid/local-date/trailing-t.toml", "tests/invalid/local-date/y10k.toml", "tests/invalid/local-date/year-3digits.toml", "tests/invalid/local-datetime/feb-29.toml", "tests/invalid/local-datetime/feb-30.toml", "tests/invalid/local-datetime/hour-over.toml", "tests/invalid/local-datetime/mday-over.toml", "tests/invalid/local-datetime/mday-under.toml", "tests/invalid/local-datetime/minute-over.toml", "tests/invalid/local-datetime/month-over.toml", "tests/invalid/local-datetime/month-under.toml", "tests/invalid/local-datetime/no-leads-with-milli.toml", "tests/invalid/local-datetime/no-leads.toml", "tests/invalid/local-datetime/no-secs.toml", "tests/invalid/local-datetime/no-t.toml", "tests/invalid/local-datetime/second-over.toml", "tests/invalid/local-datetime/time-no-leads.toml", "tests/invalid/local-datetime/y10k.toml", "tests/invalid/local-time/hour-over.toml", "tests/invalid/local-time/minute-over.toml", "tests/invalid/local-time/no-secs.toml", "tests/invalid/local-time/second-over.toml", "tests/invalid/local-time/time-no-leads-01.toml", "tests/invalid/local-time/time-no-leads-02.toml", "tests/invalid/local-time/trailing-dot.toml", "tests/invalid/local-time/trailing-dotdot.toml", "tests/invalid/spec-1.0.0/inline-table-2-0.toml", "tests/invalid/spec-1.0.0/inline-table-3-0.toml", "tests/invalid/spec-1.0.0/key-value-pair-1.toml", "tests/invalid/spec-1.0.0/keys-2.toml", "tests/invalid/spec-1.0.0/string-4-0.toml", "tests/invalid/spec-1.0.0/string-7-0.toml", "tests/invalid/spec-1.0.0/table-9-0.toml", "tests/invalid/spec-1.0.0/table-9-1.toml", "tests/invalid/spec-1.1.0/common-16-0.toml", "tests/invalid/spec-1.1.0/common-19-0.toml", "tests/invalid/spec-1.1.0/common-2.toml", "tests/invalid/spec-1.1.0/common-46-0.toml", "tests/invalid/spec-1.1.0/common-46-1.toml", "tests/invalid/spec-1.1.0/common-49-0.toml", "tests/invalid/spec-1.1.0/common-5.toml", "tests/invalid/spec-1.1.0/common-50-0.toml", "tests/invalid/string/bad-byte-escape.toml", "tests/invalid/string/bad-concat.toml", "tests/invalid/string/bad-escape-01.toml", "tests/invalid/string/bad-escape-02.toml", "tests/invalid/string/bad-escape-03.toml", "tests/invalid/string/bad-escape-04.toml", "tests/invalid/string/bad-escape-05.toml", "tests/invalid/string/bad-hex-esc-01.toml", "tests/invalid/string/bad-hex-esc-02.toml", "tests/invalid/string/bad-hex-esc-03.toml", "tests/invalid/string/bad-hex-esc-04.toml", "tests/invalid/string/bad-hex-esc-05.toml", "tests/invalid/string/bad-multiline.toml", "tests/invalid/string/bad-slash-escape.toml", "tests/invalid/string/bad-uni-esc-01.toml", "tests/invalid/string/bad-uni-esc-02.toml", "tests/invalid/string/bad-uni-esc-03.toml", "tests/invalid/string/bad-uni-esc-04.toml", "tests/invalid/string/bad-uni-esc-05.toml", "tests/invalid/string/bad-uni-esc-06.toml", "tests/invalid/string/bad-uni-esc-07.toml", "tests/invalid/string/bad-uni-esc-ml-01.toml", "tests/invalid/string/bad-uni-esc-ml-02.toml", "tests/invalid/string/bad-uni-esc-ml-03.toml", "tests/invalid/string/bad-uni-esc-ml-04.toml", "tests/invalid/string/bad-uni-esc-ml-05.toml", "tests/invalid/string/bad-uni-esc-ml-06.toml", "tests/invalid/string/bad-uni-esc-ml-07.toml", "tests/invalid/string/basic-byte-escapes.toml", "tests/invalid/string/basic-multiline-out-of-range-unicode-escape-01.toml", "tests/invalid/string/basic-multiline-out-of-range-unicode-escape-02.toml", "tests/invalid/string/basic-multiline-quotes.toml", "tests/invalid/string/basic-multiline-unknown-escape.toml", "tests/invalid/string/basic-out-of-range-unicode-escape-01.toml", "tests/invalid/string/basic-out-of-range-unicode-escape-02.toml", "tests/invalid/string/basic-unknown-escape.toml", "tests/invalid/string/literal-multiline-quotes-01.toml", "tests/invalid/string/literal-multiline-quotes-02.toml", "tests/invalid/string/missing-quotes-array.toml", "tests/invalid/string/missing-quotes-inline-table.toml", "tests/invalid/string/missing-quotes.toml", "tests/invalid/string/multiline-bad-escape-01.toml", "tests/invalid/string/multiline-bad-escape-02.toml", "tests/invalid/string/multiline-bad-escape-03.toml", "tests/invalid/string/multiline-bad-escape-04.toml", "tests/invalid/string/multiline-escape-space-01.toml", "tests/invalid/string/multiline-escape-space-02.toml", "tests/invalid/string/multiline-lit-no-close-01.toml", "tests/invalid/string/multiline-lit-no-close-02.toml", "tests/invalid/string/multiline-lit-no-close-03.toml", "tests/invalid/string/multiline-lit-no-close-04.toml", "tests/invalid/string/multiline-no-close-01.toml", "tests/invalid/string/multiline-no-close-02.toml", "tests/invalid/string/multiline-no-close-03.toml", "tests/invalid/string/multiline-no-close-04.toml", "tests/invalid/string/multiline-no-close-05.toml", "tests/invalid/string/multiline-quotes-01.toml", "tests/invalid/string/no-close-01.toml", "tests/invalid/string/no-close-02.toml", "tests/invalid/string/no-close-03.toml", "tests/invalid/string/no-close-04.toml", "tests/invalid/string/no-close-05.toml", "tests/invalid/string/no-close-06.toml", "tests/invalid/string/no-close-07.toml", "tests/invalid/string/no-close-08.toml", "tests/invalid/string/no-close-09.toml", "tests/invalid/string/no-close-10.toml", "tests/invalid/string/no-open-01.toml", "tests/invalid/string/no-open-02.toml", "tests/invalid/string/no-open-03.toml", "tests/invalid/string/no-open-04.toml", "tests/invalid/string/no-open-05.toml", "tests/invalid/string/no-open-06.toml", "tests/invalid/string/no-open-07.toml", "tests/invalid/string/no-open-08.toml", "tests/invalid/string/string.multi", "tests/invalid/string/text-after-string.toml", "tests/invalid/string/wrong-close.toml", "tests/invalid/table/append-with-dotted-keys-01.toml", "tests/invalid/table/append-with-dotted-keys-02.toml", "tests/invalid/table/append-with-dotted-keys-03.toml", "tests/invalid/table/append-with-dotted-keys-04.toml", "tests/invalid/table/append-with-dotted-keys-05.toml", "tests/invalid/table/append-with-dotted-keys-06.toml", "tests/invalid/table/append-with-dotted-keys-07.toml", "tests/invalid/table/array-empty.toml", "tests/invalid/table/array-implicit.toml", "tests/invalid/table/array-no-close-01.toml", "tests/invalid/table/array-no-close-02.toml", "tests/invalid/table/array-no-close-03.toml", "tests/invalid/table/array-no-close-04.toml", "tests/invalid/table/bare-invalid-character-01.toml", "tests/invalid/table/bare-invalid-character-02.toml", "tests/invalid/table/dot.toml", "tests/invalid/table/dotdot.toml", "tests/invalid/table/duplicate-key-01.toml", "tests/invalid/table/duplicate-key-02.toml", "tests/invalid/table/duplicate-key-03.toml", "tests/invalid/table/duplicate-key-04.toml", "tests/invalid/table/duplicate-key-05.toml", "tests/invalid/table/duplicate-key-06.toml", "tests/invalid/table/duplicate-key-07.toml", "tests/invalid/table/duplicate-key-08.toml", "tests/invalid/table/duplicate-key-09.toml", "tests/invalid/table/duplicate-key-10.toml", "tests/invalid/table/empty-implicit-table.toml", "tests/invalid/table/empty.toml", "tests/invalid/table/equals-sign.toml", "tests/invalid/table/llbrace.toml", "tests/invalid/table/multiline-key-01.toml", "tests/invalid/table/multiline-key-02.toml", "tests/invalid/table/nested-brackets-close.toml", "tests/invalid/table/nested-brackets-open.toml", "tests/invalid/table/newline-01.toml", "tests/invalid/table/newline-02.toml", "tests/invalid/table/newline-03.toml", "tests/invalid/table/newline-04.toml", "tests/invalid/table/newline-05.toml", "tests/invalid/table/no-close-01.toml", "tests/invalid/table/no-close-02.toml", "tests/invalid/table/no-close-03.toml", "tests/invalid/table/no-close-04.toml", "tests/invalid/table/no-close-05.toml", "tests/invalid/table/no-close-06.toml", "tests/invalid/table/no-close-07.toml", "tests/invalid/table/no-close-08.toml", "tests/invalid/table/no-close-09.toml", "tests/invalid/table/overwrite-array-in-parent.toml", "tests/invalid/table/overwrite-bool-with-array.toml", "tests/invalid/table/overwrite-with-deep-table.toml", "tests/invalid/table/redefine-01.toml", "tests/invalid/table/redefine-02.toml", "tests/invalid/table/redefine-03.toml", "tests/invalid/table/rrbrace.toml", "tests/invalid/table/super-twice.toml", "tests/invalid/table/text-after-table.toml", "tests/invalid/table/trailing-dot.toml", "tests/invalid/table/whitespace.toml", "tests/invalid/table/with-pound.toml", "tests/valid/array/", "tests/valid/bool/", "tests/valid/comment/", "tests/valid/datetime/", "tests/valid/empty-crlf.json", "tests/valid/empty-crlf.toml", "tests/valid/empty-lf.json", "tests/valid/empty-lf.toml", "tests/valid/empty-nothing.json", "tests/valid/empty-nothing.toml", "tests/valid/empty-space.json", "tests/valid/empty-space.toml", "tests/valid/empty-tab.json", "tests/valid/empty-tab.toml", "tests/valid/example.json", "tests/valid/example.toml", "tests/valid/float/", "tests/valid/implicit-and-explicit-after.json", "tests/valid/implicit-and-explicit-after.toml", "tests/valid/implicit-and-explicit-before.json", "tests/valid/implicit-and-explicit-before.toml", "tests/valid/implicit-groups.json", "tests/valid/implicit-groups.toml", "tests/valid/inline-table/", "tests/valid/integer/", "tests/valid/key/", "tests/valid/multibyte.json", "tests/valid/multibyte.toml", "tests/valid/newline-crlf.json", "tests/valid/newline-crlf.toml", "tests/valid/newline-lf.json", "tests/valid/newline-lf.toml", "tests/valid/spec-1.0.0/", "tests/valid/spec-1.1.0/", "tests/valid/spec-example-1-compact.json", "tests/valid/spec-example-1-compact.toml", "tests/valid/spec-example-1.json", "tests/valid/spec-example-1.toml", "tests/valid/string/", "tests/valid/table/", "tests/valid/array/array-subtables.json", "tests/valid/array/array-subtables.toml", "tests/valid/array/array.json", "tests/valid/array/array.toml", "tests/valid/array/bool.json", "tests/valid/array/bool.toml", "tests/valid/array/empty.json", "tests/valid/array/empty.toml", "tests/valid/array/hetergeneous.json", "tests/valid/array/hetergeneous.toml", "tests/valid/array/mixed-int-array.json", "tests/valid/array/mixed-int-array.toml", "tests/valid/array/mixed-int-float.json", "tests/valid/array/mixed-int-float.toml", "tests/valid/array/mixed-int-string.json", "tests/valid/array/mixed-int-string.toml", "tests/valid/array/mixed-string-table.json", "tests/valid/array/mixed-string-table.toml", "tests/valid/array/nested-double.json", "tests/valid/array/nested-double.toml", "tests/valid/array/nested-inline-table.json", "tests/valid/array/nested-inline-table.toml", "tests/valid/array/nested.json", "tests/valid/array/nested.toml", "tests/valid/array/nospaces.json", "tests/valid/array/nospaces.toml", "tests/valid/array/open-parent-table.json", "tests/valid/array/open-parent-table.toml", "tests/valid/array/string-quote-comma-01.json", "tests/valid/array/string-quote-comma-01.toml", "tests/valid/array/string-quote-comma-02.json", "tests/valid/array/string-quote-comma-02.toml", "tests/valid/array/string-with-comma-01.json", "tests/valid/array/string-with-comma-01.toml", "tests/valid/array/string-with-comma-02.json", "tests/valid/array/string-with-comma-02.toml", "tests/valid/array/strings.json", "tests/valid/array/strings.toml", "tests/valid/array/table-array-string-backslash.json", "tests/valid/array/table-array-string-backslash.toml", "tests/valid/array/trailing-comma.json", "tests/valid/array/trailing-comma.toml", "tests/valid/bool/bool.json", "tests/valid/bool/bool.toml", "tests/valid/comment/after-literal-no-ws.json", "tests/valid/comment/after-literal-no-ws.toml", "tests/valid/comment/at-eof.json", "tests/valid/comment/at-eof.toml", "tests/valid/comment/at-eof2.json", "tests/valid/comment/at-eof2.toml", "tests/valid/comment/everywhere.json", "tests/valid/comment/everywhere.toml", "tests/valid/comment/noeol.json", "tests/valid/comment/noeol.toml", "tests/valid/comment/nonascii.json", "tests/valid/comment/nonascii.toml", "tests/valid/comment/tricky.json", "tests/valid/comment/tricky.toml", "tests/valid/datetime/datetime.json", "tests/valid/datetime/datetime.toml", "tests/valid/datetime/edge.json", "tests/valid/datetime/edge.toml", "tests/valid/datetime/invalid-date-in-string.json", "tests/valid/datetime/invalid-date-in-string.toml", "tests/valid/datetime/leap-year.json", "tests/valid/datetime/leap-year.toml", "tests/valid/datetime/local-date.json", "tests/valid/datetime/local-date.toml", "tests/valid/datetime/local-time.json", "tests/valid/datetime/local-time.toml", "tests/valid/datetime/local.json", "tests/valid/datetime/local.toml", "tests/valid/datetime/milliseconds.json", "tests/valid/datetime/milliseconds.toml", "tests/valid/datetime/no-seconds.json", "tests/valid/datetime/no-seconds.toml", "tests/valid/datetime/timezone.json", "tests/valid/datetime/timezone.toml", "tests/valid/float/exponent.json", "tests/valid/float/exponent.toml", "tests/valid/float/float.json", "tests/valid/float/float.toml", "tests/valid/float/inf-and-nan.json", "tests/valid/float/inf-and-nan.toml", "tests/valid/float/long.json", "tests/valid/float/long.toml", "tests/valid/float/max-int.json", "tests/valid/float/max-int.toml", "tests/valid/float/underscore.json", "tests/valid/float/underscore.toml", "tests/valid/float/zero.json", "tests/valid/float/zero.toml", "tests/valid/inline-table/array-01.json", "tests/valid/inline-table/array-01.toml", "tests/valid/inline-table/array-02.json", "tests/valid/inline-table/array-02.toml", "tests/valid/inline-table/array-03.json", "tests/valid/inline-table/array-03.toml", "tests/valid/inline-table/bool.json", "tests/valid/inline-table/bool.toml", "tests/valid/inline-table/empty.json", "tests/valid/inline-table/empty.toml", "tests/valid/inline-table/end-in-bool.json", "tests/valid/inline-table/end-in-bool.toml", "tests/valid/inline-table/inline-table.json", "tests/valid/inline-table/inline-table.toml", "tests/valid/inline-table/key-dotted-01.json", "tests/valid/inline-table/key-dotted-01.toml", "tests/valid/inline-table/key-dotted-02.json", "tests/valid/inline-table/key-dotted-02.toml", "tests/valid/inline-table/key-dotted-03.json", "tests/valid/inline-table/key-dotted-03.toml", "tests/valid/inline-table/key-dotted-04.json", "tests/valid/inline-table/key-dotted-04.toml", "tests/valid/inline-table/key-dotted-05.json", "tests/valid/inline-table/key-dotted-05.toml", "tests/valid/inline-table/key-dotted-06.json", "tests/valid/inline-table/key-dotted-06.toml", "tests/valid/inline-table/key-dotted-07.json", "tests/valid/inline-table/key-dotted-07.toml", "tests/valid/inline-table/multiline.json", "tests/valid/inline-table/multiline.toml", "tests/valid/inline-table/nest.json", "tests/valid/inline-table/nest.toml", "tests/valid/inline-table/newline-comment.json", "tests/valid/inline-table/newline-comment.toml", "tests/valid/inline-table/newline.json", "tests/valid/inline-table/newline.toml", "tests/valid/inline-table/spaces.json", "tests/valid/inline-table/spaces.toml", "tests/valid/integer/float64-max.json", "tests/valid/integer/float64-max.toml", "tests/valid/integer/integer.json", "tests/valid/integer/integer.toml", "tests/valid/integer/literals.json", "tests/valid/integer/literals.toml", "tests/valid/integer/long.json", "tests/valid/integer/long.toml", "tests/valid/integer/underscore.json", "tests/valid/integer/underscore.toml", "tests/valid/integer/zero.json", "tests/valid/integer/zero.toml", "tests/valid/key/alphanum.json", "tests/valid/key/alphanum.toml", "tests/valid/key/case-sensitive.json", "tests/valid/key/case-sensitive.toml", "tests/valid/key/dotted-01.json", "tests/valid/key/dotted-01.toml", "tests/valid/key/dotted-02.json", "tests/valid/key/dotted-02.toml", "tests/valid/key/dotted-03.json", "tests/valid/key/dotted-03.toml", "tests/valid/key/dotted-04.json", "tests/valid/key/dotted-04.toml", "tests/valid/key/dotted-empty.json", "tests/valid/key/dotted-empty.toml", "tests/valid/key/empty-01.json", "tests/valid/key/empty-01.toml", "tests/valid/key/empty-02.json", "tests/valid/key/empty-02.toml", "tests/valid/key/empty-03.json", "tests/valid/key/empty-03.toml", "tests/valid/key/equals-nospace.json", "tests/valid/key/equals-nospace.toml", "tests/valid/key/escapes.json", "tests/valid/key/escapes.toml", "tests/valid/key/like-date.json", "tests/valid/key/like-date.toml", "tests/valid/key/numeric-01.json", "tests/valid/key/numeric-01.toml", "tests/valid/key/numeric-02.json", "tests/valid/key/numeric-02.toml", "tests/valid/key/numeric-03.json", "tests/valid/key/numeric-03.toml", "tests/valid/key/numeric-04.json", "tests/valid/key/numeric-04.toml", "tests/valid/key/numeric-05.json", "tests/valid/key/numeric-05.toml", "tests/valid/key/numeric-06.json", "tests/valid/key/numeric-06.toml", "tests/valid/key/numeric-07.json", "tests/valid/key/numeric-07.toml", "tests/valid/key/numeric-08.json", "tests/valid/key/numeric-08.toml", "tests/valid/key/numeric.multi", "tests/valid/key/quoted-dots.json", "tests/valid/key/quoted-dots.toml", "tests/valid/key/quoted-unicode.json", "tests/valid/key/quoted-unicode.toml", "tests/valid/key/space.json", "tests/valid/key/space.toml", "tests/valid/key/special-chars.json", "tests/valid/key/special-chars.toml", "tests/valid/key/special-word.json", "tests/valid/key/special-word.toml", "tests/valid/key/start.json", "tests/valid/key/start.toml", "tests/valid/key/zero.json", "tests/valid/key/zero.toml", "tests/valid/spec-1.0.0/array-0.json", "tests/valid/spec-1.0.0/array-0.toml", "tests/valid/spec-1.0.0/array-1.json", "tests/valid/spec-1.0.0/array-1.toml", "tests/valid/spec-1.0.0/array-of-tables-0.json", "tests/valid/spec-1.0.0/array-of-tables-0.toml", "tests/valid/spec-1.0.0/array-of-tables-1.json", "tests/valid/spec-1.0.0/array-of-tables-1.toml", "tests/valid/spec-1.0.0/array-of-tables-2.json", "tests/valid/spec-1.0.0/array-of-tables-2.toml", "tests/valid/spec-1.0.0/boolean-0.json", "tests/valid/spec-1.0.0/boolean-0.toml", "tests/valid/spec-1.0.0/comment-0.json", "tests/valid/spec-1.0.0/comment-0.toml", "tests/valid/spec-1.0.0/float-0.json", "tests/valid/spec-1.0.0/float-0.toml", "tests/valid/spec-1.0.0/float-1.json", "tests/valid/spec-1.0.0/float-1.toml", "tests/valid/spec-1.0.0/float-2.json", "tests/valid/spec-1.0.0/float-2.toml", "tests/valid/spec-1.0.0/inline-table-0.json", "tests/valid/spec-1.0.0/inline-table-0.toml", "tests/valid/spec-1.0.0/inline-table-1.json", "tests/valid/spec-1.0.0/inline-table-1.toml", "tests/valid/spec-1.0.0/inline-table-2.json", "tests/valid/spec-1.0.0/inline-table-2.toml", "tests/valid/spec-1.0.0/inline-table-3.json", "tests/valid/spec-1.0.0/inline-table-3.toml", "tests/valid/spec-1.0.0/integer-0.json", "tests/valid/spec-1.0.0/integer-0.toml", "tests/valid/spec-1.0.0/integer-1.json", "tests/valid/spec-1.0.0/integer-1.toml", "tests/valid/spec-1.0.0/integer-2.json", "tests/valid/spec-1.0.0/integer-2.toml", "tests/valid/spec-1.0.0/key-value-pair-0.json", "tests/valid/spec-1.0.0/key-value-pair-0.toml", "tests/valid/spec-1.0.0/keys-0.json", "tests/valid/spec-1.0.0/keys-0.toml", "tests/valid/spec-1.0.0/keys-1.json", "tests/valid/spec-1.0.0/keys-1.toml", "tests/valid/spec-1.0.0/keys-3.json", "tests/valid/spec-1.0.0/keys-3.toml", "tests/valid/spec-1.0.0/keys-4.json", "tests/valid/spec-1.0.0/keys-4.toml", "tests/valid/spec-1.0.0/keys-5.json", "tests/valid/spec-1.0.0/keys-5.toml", "tests/valid/spec-1.0.0/keys-6.json", "tests/valid/spec-1.0.0/keys-6.toml", "tests/valid/spec-1.0.0/keys-7.json", "tests/valid/spec-1.0.0/keys-7.toml", "tests/valid/spec-1.0.0/local-date-0.json", "tests/valid/spec-1.0.0/local-date-0.toml", "tests/valid/spec-1.0.0/local-date-time-0.json", "tests/valid/spec-1.0.0/local-date-time-0.toml", "tests/valid/spec-1.0.0/local-time-0.json", "tests/valid/spec-1.0.0/local-time-0.toml", "tests/valid/spec-1.0.0/offset-date-time-0.json", "tests/valid/spec-1.0.0/offset-date-time-0.toml", "tests/valid/spec-1.0.0/offset-date-time-1.json", "tests/valid/spec-1.0.0/offset-date-time-1.toml", "tests/valid/spec-1.0.0/string-0.json", "tests/valid/spec-1.0.0/string-0.toml", "tests/valid/spec-1.0.0/string-1.json", "tests/valid/spec-1.0.0/string-1.toml", "tests/valid/spec-1.0.0/string-2.json", "tests/valid/spec-1.0.0/string-2.toml", "tests/valid/spec-1.0.0/string-3.json", "tests/valid/spec-1.0.0/string-3.toml", "tests/valid/spec-1.0.0/string-4.json", "tests/valid/spec-1.0.0/string-4.toml", "tests/valid/spec-1.0.0/string-5.json", "tests/valid/spec-1.0.0/string-5.toml", "tests/valid/spec-1.0.0/string-6.json", "tests/valid/spec-1.0.0/string-6.toml", "tests/valid/spec-1.0.0/string-7.json", "tests/valid/spec-1.0.0/string-7.toml", "tests/valid/spec-1.0.0/table-0.json", "tests/valid/spec-1.0.0/table-0.toml", "tests/valid/spec-1.0.0/table-1.json", "tests/valid/spec-1.0.0/table-1.toml", "tests/valid/spec-1.0.0/table-2.json", "tests/valid/spec-1.0.0/table-2.toml", "tests/valid/spec-1.0.0/table-3.json", "tests/valid/spec-1.0.0/table-3.toml", "tests/valid/spec-1.0.0/table-4.json", "tests/valid/spec-1.0.0/table-4.toml", "tests/valid/spec-1.0.0/table-5.json", "tests/valid/spec-1.0.0/table-5.toml", "tests/valid/spec-1.0.0/table-6.json", "tests/valid/spec-1.0.0/table-6.toml", "tests/valid/spec-1.0.0/table-7.json", "tests/valid/spec-1.0.0/table-7.toml", "tests/valid/spec-1.0.0/table-8.json", "tests/valid/spec-1.0.0/table-8.toml", "tests/valid/spec-1.0.0/table-9.json", "tests/valid/spec-1.0.0/table-9.toml", "tests/valid/spec-1.1.0/common-0.json", "tests/valid/spec-1.1.0/common-0.toml", "tests/valid/spec-1.1.0/common-1.json", "tests/valid/spec-1.1.0/common-1.toml", "tests/valid/spec-1.1.0/common-10.json", "tests/valid/spec-1.1.0/common-10.toml", "tests/valid/spec-1.1.0/common-11.json", "tests/valid/spec-1.1.0/common-11.toml", "tests/valid/spec-1.1.0/common-12.json", "tests/valid/spec-1.1.0/common-12.toml", "tests/valid/spec-1.1.0/common-13.json", "tests/valid/spec-1.1.0/common-13.toml", "tests/valid/spec-1.1.0/common-14.json", "tests/valid/spec-1.1.0/common-14.toml", "tests/valid/spec-1.1.0/common-15.json", "tests/valid/spec-1.1.0/common-15.toml", "tests/valid/spec-1.1.0/common-16.json", "tests/valid/spec-1.1.0/common-16.toml", "tests/valid/spec-1.1.0/common-17.json", "tests/valid/spec-1.1.0/common-17.toml", "tests/valid/spec-1.1.0/common-18.json", "tests/valid/spec-1.1.0/common-18.toml", "tests/valid/spec-1.1.0/common-19.json", "tests/valid/spec-1.1.0/common-19.toml", "tests/valid/spec-1.1.0/common-20.json", "tests/valid/spec-1.1.0/common-20.toml", "tests/valid/spec-1.1.0/common-21.json", "tests/valid/spec-1.1.0/common-21.toml", "tests/valid/spec-1.1.0/common-22.json", "tests/valid/spec-1.1.0/common-22.toml", "tests/valid/spec-1.1.0/common-23.json", "tests/valid/spec-1.1.0/common-23.toml", "tests/valid/spec-1.1.0/common-24.json", "tests/valid/spec-1.1.0/common-24.toml", "tests/valid/spec-1.1.0/common-25.json", "tests/valid/spec-1.1.0/common-25.toml", "tests/valid/spec-1.1.0/common-26.json", "tests/valid/spec-1.1.0/common-26.toml", "tests/valid/spec-1.1.0/common-27.json", "tests/valid/spec-1.1.0/common-27.toml", "tests/valid/spec-1.1.0/common-28.json", "tests/valid/spec-1.1.0/common-28.toml", "tests/valid/spec-1.1.0/common-29.json", "tests/valid/spec-1.1.0/common-29.toml", "tests/valid/spec-1.1.0/common-3.json", "tests/valid/spec-1.1.0/common-3.toml", "tests/valid/spec-1.1.0/common-30.json", "tests/valid/spec-1.1.0/common-30.toml", "tests/valid/spec-1.1.0/common-31.json", "tests/valid/spec-1.1.0/common-31.toml", "tests/valid/spec-1.1.0/common-32.json", "tests/valid/spec-1.1.0/common-32.toml", "tests/valid/spec-1.1.0/common-33.json", "tests/valid/spec-1.1.0/common-33.toml", "tests/valid/spec-1.1.0/common-34.json", "tests/valid/spec-1.1.0/common-34.toml", "tests/valid/spec-1.1.0/common-35.json", "tests/valid/spec-1.1.0/common-35.toml", "tests/valid/spec-1.1.0/common-36.json", "tests/valid/spec-1.1.0/common-36.toml", "tests/valid/spec-1.1.0/common-37.json", "tests/valid/spec-1.1.0/common-37.toml", "tests/valid/spec-1.1.0/common-38.json", "tests/valid/spec-1.1.0/common-38.toml", "tests/valid/spec-1.1.0/common-39.json", "tests/valid/spec-1.1.0/common-39.toml", "tests/valid/spec-1.1.0/common-4.json", "tests/valid/spec-1.1.0/common-4.toml", "tests/valid/spec-1.1.0/common-40.json", "tests/valid/spec-1.1.0/common-40.toml", "tests/valid/spec-1.1.0/common-41.json", "tests/valid/spec-1.1.0/common-41.toml", "tests/valid/spec-1.1.0/common-42.json", "tests/valid/spec-1.1.0/common-42.toml", "tests/valid/spec-1.1.0/common-43.json", "tests/valid/spec-1.1.0/common-43.toml", "tests/valid/spec-1.1.0/common-44.json", "tests/valid/spec-1.1.0/common-44.toml", "tests/valid/spec-1.1.0/common-45.json", "tests/valid/spec-1.1.0/common-45.toml", "tests/valid/spec-1.1.0/common-46.json", "tests/valid/spec-1.1.0/common-46.toml", "tests/valid/spec-1.1.0/common-47.json", "tests/valid/spec-1.1.0/common-47.toml", "tests/valid/spec-1.1.0/common-48.json", "tests/valid/spec-1.1.0/common-48.toml", "tests/valid/spec-1.1.0/common-49.json", "tests/valid/spec-1.1.0/common-49.toml", "tests/valid/spec-1.1.0/common-50.json", "tests/valid/spec-1.1.0/common-50.toml", "tests/valid/spec-1.1.0/common-51.json", "tests/valid/spec-1.1.0/common-51.toml", "tests/valid/spec-1.1.0/common-52.json", "tests/valid/spec-1.1.0/common-52.toml", "tests/valid/spec-1.1.0/common-53.json", "tests/valid/spec-1.1.0/common-53.toml", "tests/valid/spec-1.1.0/common-6.json", "tests/valid/spec-1.1.0/common-6.toml", "tests/valid/spec-1.1.0/common-7.json", "tests/valid/spec-1.1.0/common-7.toml", "tests/valid/spec-1.1.0/common-8.json", "tests/valid/spec-1.1.0/common-8.toml", "tests/valid/spec-1.1.0/common-9.json", "tests/valid/spec-1.1.0/common-9.toml", "tests/valid/string/basic-escape-01.json", "tests/valid/string/basic-escape-01.toml", "tests/valid/string/basic-escape-02.json", "tests/valid/string/basic-escape-02.toml", "tests/valid/string/basic-escape-03.json", "tests/valid/string/basic-escape-03.toml", "tests/valid/string/empty.json", "tests/valid/string/empty.toml", "tests/valid/string/ends-in-whitespace-escape.json", "tests/valid/string/ends-in-whitespace-escape.toml", "tests/valid/string/escape-esc.json", "tests/valid/string/escape-esc.toml", "tests/valid/string/escape-tricky.json", "tests/valid/string/escape-tricky.toml", "tests/valid/string/escaped-escape.json", "tests/valid/string/escaped-escape.toml", "tests/valid/string/escapes.json", "tests/valid/string/escapes.toml", "tests/valid/string/hex-escape.json", "tests/valid/string/hex-escape.toml", "tests/valid/string/multibyte-escape.json", "tests/valid/string/multibyte-escape.toml", "tests/valid/string/multibyte.json", "tests/valid/string/multibyte.toml", "tests/valid/string/multiline-empty.json", "tests/valid/string/multiline-empty.toml", "tests/valid/string/multiline-escaped-crlf.json", "tests/valid/string/multiline-escaped-crlf.toml", "tests/valid/string/multiline-quotes.json", "tests/valid/string/multiline-quotes.toml", "tests/valid/string/multiline.json", "tests/valid/string/multiline.toml", "tests/valid/string/nl.json", "tests/valid/string/nl.toml", "tests/valid/string/quoted-unicode.json", "tests/valid/string/quoted-unicode.toml", "tests/valid/string/raw-empty.json", "tests/valid/string/raw-empty.toml", "tests/valid/string/raw-multiline.json", "tests/valid/string/raw-multiline.toml", "tests/valid/string/raw.json", "tests/valid/string/raw.toml", "tests/valid/string/simple.json", "tests/valid/string/simple.toml", "tests/valid/string/start-mb.json", "tests/valid/string/start-mb.toml", "tests/valid/string/unicode-escape.json", "tests/valid/string/unicode-escape.toml", "tests/valid/string/with-pound.json", "tests/valid/string/with-pound.toml", "tests/valid/table/array-empty-name.json", "tests/valid/table/array-empty-name.toml", "tests/valid/table/array-empty.json", "tests/valid/table/array-empty.toml", "tests/valid/table/array-implicit-and-explicit-after.json", "tests/valid/table/array-implicit-and-explicit-after.toml", "tests/valid/table/array-implicit.json", "tests/valid/table/array-implicit.toml", "tests/valid/table/array-many.json", "tests/valid/table/array-many.toml", "tests/valid/table/array-nest.json", "tests/valid/table/array-nest.toml", "tests/valid/table/array-one.json", "tests/valid/table/array-one.toml", "tests/valid/table/array-table-array.json", "tests/valid/table/array-table-array.toml", "tests/valid/table/array-within-dotted.json", "tests/valid/table/array-within-dotted.toml", "tests/valid/table/empty-name.json", "tests/valid/table/empty-name.toml", "tests/valid/table/empty.json", "tests/valid/table/empty.toml", "tests/valid/table/keyword-with-values.json", "tests/valid/table/keyword-with-values.toml", "tests/valid/table/keyword.json", "tests/valid/table/keyword.toml", "tests/valid/table/names-with-values.json", "tests/valid/table/names-with-values.toml", "tests/valid/table/names.json", "tests/valid/table/names.toml", "tests/valid/table/no-eol.json", "tests/valid/table/no-eol.toml", "tests/valid/table/sub-empty.json", "tests/valid/table/sub-empty.toml", "tests/valid/table/sub.json", "tests/valid/table/sub.toml", "tests/valid/table/whitespace.json", "tests/valid/table/whitespace.toml", "tests/valid/table/with-literal-string.json", "tests/valid/table/with-literal-string.toml", "tests/valid/table/with-pound.json", "tests/valid/table/with-pound.toml", "tests/valid/table/with-single-quotes.json", "tests/valid/table/with-single-quotes.toml", "tests/valid/table/without-super-with-values.json", "tests/valid/table/without-super-with-values.toml", "tests/valid/table/without-super.json", "tests/valid/table/without-super.toml"]);

public static fs.FS EmbeddedTests() {
    var (f, err) = fs.Sub(new embed_FSᴠFS(embeddedTests), "tests");
    if (err != nil) {
        throw panic(err);
    }
    return f;
}

partial struct Runner {
    public fs.FS Files;
    public bool Encoder;
    public slice<@string> RunTests;
    public slice<@string> SkipTests;
    public Parser Parser;
    public @string Version;
    public nint Parallel;
    public time.Duration Timeout;
    public bool IntAsFloat;
    public map<@string, @string> Errors;
}

partial interface Parser {
    (@string output, bool outputIsError, error err) Encode(context.Context ctx, @string jsonInput);
    (@string output, bool outputIsError, error err) Decode(context.Context ctx, @string tomlInput);
}

partial struct CommandParser {
    internal fs.FS fsys;
    internal slice<@string> cmd;
}

partial struct Tests {
    public slice<Test> ΔTests;
    public nint Skipped;
    public nint PassedValid, FailedValid;
    public nint PassedInvalid, FailedInvalid;
}

partial struct Test {
    public @string Path;
    public bool Skipped;
    public @string Failure;
    public @string Key;
    public bool Encoder;
    public @string Input;
    public @string Output;
    public @string Want;
    public bool OutputFromStderr;
    public time.Duration Timeout;
    public bool IntAsFloat;
}

partial struct timeoutError {
    internal time.Duration d;
}

internal static @string Error⁔(/*this*/ timeoutError err) {
    return fmt.Sprintf("command timed out after %s; increase -timeout if this isn't an infinite loop or pathological behaviour"u8, err.d);
}

internal static (slice<@string>, error) List⁔(/*this*/ Runner r) {
    var vΔ1ᴷ = new stackAppend<@string>();

    if (r.Version == ""u8) {
        r.Version = "1.0.0";
    }
    var (_, ok) = versions[r.Version, ꟷ]; if (!ok) {
        var vΔ1 = new slice<@string>(0, len(versions));
        foreach (var (k, _) in versions) {
            vΔ1 = append(vΔ1ᴷ, vΔ1, k);
        }
        sort.Strings(vΔ1);
        return (default, fmt.Errorf("tomltest.Runner.Run: unknown version: %q (supported: \"%s\")"u8,
            r.Version, strings.Join(vΔ1, @""", """)));
    }

    versionSpec v = versions[r.Version];
    slice<@string> exclude = new slice<@string>(0, 8);
    for (;;) {
        exclude = appendꓸꓸꓸ(exclude, v.exclude);
        if (v.inherit == ""u8) {
            break;
        }
        v = versions[v.inherit];
    }

    ref var ls = ref heap<slice<@string>>(new slice<@string>(0, 256), out var Ꮡls);
    {
        var err = r.findTOML("valid", Ꮡls, exclude); if (err != nil) {
            return (default, fmt.Errorf("reading 'valid/' dir: %w"u8, err));
        }
    }

    @string d = "invalid" + new map<bool, @string>{[true] = "-encoder", [false] = ""}[r.Encoder];
    {
        var err = r.findTOML(d, Ꮡls, exclude); if (err != nil) {
            return (default, fmt.Errorf("reading %q dir: %w"u8, d, err));
        }
    }

    return (ls, default);
}

internal static partial (Tests, error) Run⁔(/*this*/ Runner rʗp) {
    ref var r = ref heap(rʗp, out var Ꮡr);

    var (skipped, err) = Ꮡr.findTests();
    if (err != nil) {
        return (new Tests(), fmt.Errorf("tomltest.Runner.Run: %w"u8, err));
    }
    if (r.Parallel == 0) {
        r.Parallel = 1;
    }
    if (r.Timeout == 0) {
        r.Timeout = 1 * time.Second;
    }
    if (r.Errors == nil) {
        r.Errors = new map<@string, @string>();
    }
    var nerr = new map<@string, @string>();
    foreach (var (kᴛ1, v) in r.Errors) {
        var k = kᴛ1;

        if (!strings.HasPrefix(k, "invalid/")) {
            k = path.Join("invalid", k);
        }
        nerr[strings.TrimSuffix(k, ".toml")] = v;
    }
    r.Errors = nerr;

    ref var tests = ref heap(new Tests(), out var Ꮡtests);

    tests = new Tests(
        ΔTests: new slice<Test>(0, len(r.RunTests)),
        Skipped: skipped
    );
    channel<EmptyStruct> limit = new channel<EmptyStruct>(r.Parallel);
    ref var wg = ref heap(new sync.WaitGroup(), out var Ꮡwg);
    ref var mu = ref heap(new sync.Mutex(), out var Ꮡmu);
    foreach (var (_, p) in range(r.RunTests)) {
        var invalid = strings.Contains(p, "invalid/");
        ref var t = ref heap<Test>(new Test(
            Path: p,
            Encoder: r.Encoder,
            Timeout: r.Timeout,
            IntAsFloat: r.IntAsFloat
        ), out var Ꮡt);
        if (r.hasSkip(p)) {
            tests.Skipped++;
            Ꮡmu.Lock();
            t.Skipped = true;
            tests.ΔTests = append(tests.ΔTests, t);
            Ꮡmu.Unlock();
            continue;
        }

        limit.ᐸꟷ(new EmptyStruct());
        Ꮡwg.Add(1);
        var limitʗ1 = limit;
        goǃ([GoFunc("Runner.Run.func1")] (@string pΔ1) => { GoFrame ᒐ = default; try {
            var limitʗ2 = limitʗ1;
            defer([GoFunc("Runner.Run.func1.1")] () => {
                ᐸꟷ(limitʗ2);
                Ꮡwg.Done();
            }, ref ᒐ);

            Ꮡt.Value = Ꮡt.Value.Run(Ꮡr.Value.Parser, Ꮡr.Value.Files);

            Ꮡmu.Lock();
            var (e, ok) = Ꮡr.Value.Errors[pΔ1, ꟷ]; if (invalid && ok && !Ꮡt.Value.Failed() && !strings.Contains(Ꮡt.Value.Output, e)) {
                Ꮡt.Value.Failure = fmt.Sprintf("%q does not contain %q"u8, Ꮡt.Value.Output, e);
            }
            delete(Ꮡr.Value.Errors, pΔ1);

            Ꮡtests.Value.ΔTests = append(Ꮡtests.Value.ΔTests, Ꮡt.Value);
            if (Ꮡt.Value.Failed()) {
                if (invalid) {
                    Ꮡtests.Value.FailedInvalid++;
                } else {
                    Ꮡtests.Value.FailedValid++;
                }
            } else {
                if (invalid) {
                    Ꮡtests.Value.PassedInvalid++;
                } else {
                    Ꮡtests.Value.PassedValid++;
                }
            }
            Ꮡmu.Unlock();
        } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }, p);
    }
    Ꮡwg.Wait();

    sort.Slice(tests.ΔTests, [GoFunc("Runner.Run.func2")] (nint i, nint j) => strings.Replace(Ꮡtests.Value.ΔTests[i].Path, "invalid/", "zinvalid", 1) < strings.Replace(Ꮡtests.Value.ΔTests[j].Path, "invalid/", "zinvalid", 1));

    if (len(r.Errors) > 0) {
        var keys = new slice<@string>(0, len(r.Errors));
        foreach (var (k, _) in r.Errors) {
            keys = append(keys, k);
        }
        var evalᴛ1 = fmt.Errorf("errors didn't match anything: %q"u8, keys);
        return (tests, evalᴛ1);
    }
    return (tests, default);
}

internal static error findTOML⁔(/*this*/ Runner r, @string path, ж<slice<@string>> appendTo, slice<@string> exclude) {
    {
        var (_, err) = fs.Stat(r.Files, path); if (errors.Is(err, fs.ErrNotExist)) {
            return default;
        }
    }

    var excludeʗ1 = exclude;
    return fs.WalkDir(r.Files, path, [GoFunc("Runner.findTOML.func1")] error (@string pathΔ1, fs.DirEntry d, error err) => {
        if (err != nil) {
            return err;
        }
        if (d.IsDir() || !strings.HasSuffix(pathΔ1, ".toml")) {
            return default;
        }

        pathΔ1 = strings.TrimSuffix(pathΔ1, ".toml");
        foreach (var (_, e) in range(excludeʗ1)) {
            var (ok, _) = filepath.Match(e, pathΔ1); if (ok) {
                return default;
            }
        }

        appendTo.ValueSlot = append(appendTo.ValueSlot, pathΔ1);
        return default;
    });
}

internal static (nint, error) findTests⁔(/*this*/ ж<Runner> Ꮡr) {
    ref var r = ref Ꮡr.DerefOrNull();

    var (ls, err) = Ꮡr.List();
    if (err != nil) {
        return (0, err);
    }

    nint skip = default;
    if (len(r.RunTests) == 0) {
        r.RunTests = ls;
    } else {
        var run = new slice<@string>(0, len(r.RunTests));
        foreach (var (_, l) in range(ls)) {
            foreach (var (_, rΔ1) in range(r.RunTests)) {
                var (m, _) = filepath.Match(rΔ1, l); if (m) {
                    run = append(run, l);
                    break;
                }
            }
        }
        (r.RunTests, skip) = (run, len(ls) - len(run));
    }

    var expanded = new slice<@string>(0, len(r.RunTests));
    foreach (var (_, path) in range(r.RunTests)) {
        if (!strings.HasSuffix(path, ".multi")) {
            expanded = append(expanded, path);
            continue;
        }

        var (d, errΔ1) = fs.ReadFile(r.Files, path + ".toml"u8);
        if (errΔ1 != nil) {
            return (0, errΔ1);
        }

        fmt.Println((@string)d);
    }
    r.RunTests = expanded;

    return (skip, default);
}

internal static bool hasSkip⁔(/*this*/ Runner r, @string path) {
    foreach (var (_, s) in range(r.SkipTests)) {
        var (m, _) = filepath.Match(s, path); if (m) {
            return true;
        }
    }
    return false;
}

internal static (@string output, bool outputIsError, error err) Encode⁔(/*this*/ CommandParser c, context.Context ctx, @string input) {
    error err = default;

    var (stdout, stderr) = (@new<bytes.Buffer>(), @new<bytes.Buffer>());
    var cmd = exec.CommandContext(ctx, c.cmd[0]);
    cmd.Args = c.cmd;
    (cmd.Stdin, cmd.Stdout, cmd.Stderr) = (new strings_ReaderжReader(strings.NewReader(input)), new bytes_BufferжWriter(stdout), new bytes_BufferжWriter(stderr));

    err = cmd.Run();
    if (err != nil) {
        ref var eErr = ref heap<ж<exec.ExitError>>(Ꮡ(new exec.ExitError()), out var ᏑeErr);
        if (errors.As(err, ᏑeErr) && eErr.Value.ProcessState.ExitCode() == 1) {
            fmt.Fprintf(new bytes_BufferжWriter(stderr), "\nExit %d\n"u8, eErr.ProcessState.ExitCode());
            err = default;
        }
    }

    if (stderr.Len() > 0) {
        return (strings.TrimSpace(stderr.String()) + "\n", true, err);
    }
    return (strings.TrimSpace(stdout.String()) + "\n", false, err);
}
public static CommandParser NewCommandParser(fs.FS fsys, slice<@string> cmd) { return new CommandParser(fsys, cmd); }
internal static (@string, bool, error) Decode⁔(/*this*/ CommandParser c, context.Context ctx, @string input) {
    return c.Encode(ctx, input);
}

internal static Test Run⁔(/*this*/ Test t, Parser p, fs.FS fsys) {
    if (t.Type() == TypeInvalid) {
        return t.runInvalid(p, fsys);
    }
    return t.runValid(p, fsys);
}

internal static Test runInvalid⁔(/*this*/ Test t, Parser p, fs.FS fsys) { GoFrame ᒐ = default; try {
    error err = default;
    (_, t.Input, err) = t.ReadInput(fsys);
    if (err != nil) {
        return t.bug(err.Error());
    }

    var (ctx, cancel) = context.WithTimeout(context.Background(), t.Timeout);
    var cancelʗ1 = cancel;
    defer(() => cancelʗ1(), ref ᒐ);

    if (t.Encoder) {
        (t.Output, t.OutputFromStderr, err) = p.Encode(ctx, t.Input);
    } else {
        (t.Output, t.OutputFromStderr, err) = p.Decode(ctx, t.Input);
    }
    if (ctx.Err() != nil) {
        err = new timeoutError(t.Timeout);
    }
    if (err != nil) {
        return t.fail(err.Error());
    }
    if (!t.OutputFromStderr) {
        return t.fail("Expected an error, but no error was reported.");
    }
    return t;
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); return default; } finally { ᒐ.Run(); } }

internal static Test runValid⁔(/*this*/ Test tʗp, Parser p, fs.FS fsys) { GoFrame ᒐ = default; try {
    ref var t = ref heap(tʗp, out var Ꮡt);

    error err = default;
    (_, t.Input, err) = t.ReadInput(fsys);
    if (err != nil) {
        var evalᴛ1 = err.Error();
        return t.bug(evalᴛ1);
    }

    var (ctx, cancel) = context.WithTimeout(context.Background(), t.Timeout);
    var cancelʗ1 = cancel;
    defer(() => cancelʗ1(), ref ᒐ);

    if (t.Encoder) {
        (t.Output, t.OutputFromStderr, err) = p.Encode(ctx, t.Input);
    } else {
        (t.Output, t.OutputFromStderr, err) = p.Decode(ctx, t.Input);
    }
    if (ctx.Err() != nil) {
        err = new timeoutError(t.Timeout);
    }
    if (err != nil) {
        var evalᴛ2 = err.Error();
        return t.fail(evalᴛ2);
    }
    if (t.OutputFromStderr) {
        return t.fail(t.Output);
    }
    if (t.Output == ""u8) {
        if (t.Path != "valid/empty-file"u8) {
            return t.fail("stdout is empty");
        }
    }

    if (t.Encoder) {
        var (wantΔ1, errΔ1) = Ꮡt.ReadWantTOML(fsys);
        if (errΔ1 != nil) {
            var evalᴛ3 = errΔ1.Error();
            return t.bug(evalᴛ3);
        }
        ref var haveΔ1 = ref heap<any>(out var ᏑhaveΔ1);
        var (_, errΔ2) = toml.Decode(t.Output, ᏑhaveΔ1); if (errΔ2 != nil) {
            return t.fail("decode TOML from encoder:\n  %s", errΔ2);
        }
        return t.CompareTOML(wantΔ1, haveΔ1);
    }

    (var want, err) = Ꮡt.ReadWantJSON(fsys);
    if (err != nil) {
        var evalᴛ4 = err.Error();
        return t.fail(evalᴛ4);
    }

    ref var have = ref heap<any>(out var Ꮡhave);
    var errΔ3 = json.Unmarshal(slice<byte>(t.Output), Ꮡhave); if (errΔ3 != nil) {
        return t.fail("decode JSON output from parser:\n  %s", errΔ3);
    }

    return t.CompareJSON(want, have);
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); return default; } finally { ᒐ.Run(); } }

internal static (@string path, @string data, error err) ReadInput⁔(/*this*/ Test t, fs.FS fsys) {
    @string path = default;
    error err = default;

    path = t.Path + new map<bool, @string>{[true] = ".json", [false] = ".toml"}[t.Encoder];
    (var d, err) = fs.ReadFile(fsys, path);
    if (err != nil) {
        return (path, "", err);
    }
    return (path, (@string)d, default);
}

internal static (@string path, @string data, error err) ReadWant⁔(/*this*/ Test t, fs.FS fsys) {
    @string path = default;
    error err = default;

    if (t.Type() == TypeInvalid) {
        throw panic("testoml.Test.ReadWant: invalid tests do not have a 'correct' version");
    }

    path = t.Path + new map<bool, @string>{[true] = ".toml", [false] = ".json"}[t.Encoder];
    (var d, err) = fs.ReadFile(fsys, path);
    if (err != nil) {
        return (path, "", err);
    }
    return (path, (@string)d, default);
}

internal static (any v, error err) ReadWantJSON⁔(/*this*/ ж<Test> Ꮡt, fs.FS fsys) {
    ref var v = ref heap<any>(out var Ꮡv);
    error err = default;
    ref var t = ref Ꮡt.DerefOrNull();

    @string path = default;
    (path, t.Want, err) = Ꮡt.ReadWant(fsys);
    if (err != nil) {
        (v, error ᴛ1) = (default, err); return (v, ᴛ1);
    }

    var errΔ1 = json.Unmarshal(slice<byte>(t.Want), Ꮡv); if (errΔ1 != nil) {
        (v, error ᴛ2) = (default, fmt.Errorf("decode JSON file %q:\n  %s"u8, path, errΔ1)); return (v, ᴛ2);
    }
    return (v, default);
}
internal static (any v, error err) ReadWantTOML⁔(/*this*/ ж<Test> Ꮡt, fs.FS fsys) {
    ref var v = ref heap<any>(out var Ꮡv);
    error err = default;
    ref var t = ref Ꮡt.DerefOrNull();

    @string path = default;
    (path, t.Want, err) = Ꮡt.ReadWant(fsys);
    if (err != nil) {
        (v, error ᴛ3) = (default, err); return (v, ᴛ3);
    }
    (_, err) = toml.Decode(t.Want, Ꮡv);
    if (err != nil) {
        (v, error ᴛ4) = (default, fmt.Errorf("could not decode TOML file %q:\n  %s"u8, path, err)); return (v, ᴛ4);
    }
    return (v, default);
}

internal static testType Type⁔(/*this*/ Test t) {
    if (strings.HasPrefix(t.Path, "invalid")) {
        return TypeInvalid;
    }
    return TypeValid;
}

internal static Test fail⁔(/*this*/ Test t, @string format, params ꓸꓸꓸany vʗp) {
    var v = vʗp;

    t.Failure = fmt.Sprintf(format, v.ꓸꓸꓸ);
    return t;
}
internal static Test bug⁔(/*this*/ Test t, @string format, params ꓸꓸꓸany vʗp) {
    var v = vʗp;

    return t.fail("BUG IN TEST CASE: "u8 + format, v.ꓸꓸꓸ);
}

internal static bool Failed⁔(/*this*/ Test t) { return t.Failure != ""u8; }

} // end tomltest_package
