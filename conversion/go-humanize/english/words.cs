namespace go.github.com.dustin.go_humanize;

using fmt = fmt_package;
using strings = strings_package;
using humanize = go.github.com.dustin.go_humanize.humanize_package;

partial class english_package {

internal static map<@string, @string> specialPlurals = new map<@string, @string>{
    ["index"] = "indices",
    ["matrix"] = "matrices",
    ["vertex"] = "vertices"
};

internal static slice<@string> sibilantEndings = ["s", "sh", "tch", "x"];

[GoLazy] partial class lazyᴛisVowel { internal static map<byte, bool> isVowel = new map<byte, bool>{
    [(byte)'A'] = true, [(byte)'E'] = true, [(byte)'I'] = true, [(byte)'O'] = true, [(byte)'U'] = true,
    [(byte)'a'] = true, [(byte)'e'] = true, [(byte)'i'] = true, [(byte)'o'] = true, [(byte)'u'] = true
}; }

public static @string PluralWord(nint quantity, @string singular, @string plural) {
    if (quantity == 1) {
        return singular;
    }
    if (plural != ""u8) {
        return plural;
    }
    plural = specialPlurals[singular]; if (plural != ""u8) {
        return plural;
    }

    foreach (var (_, ending) in range(sibilantEndings)) {
        if (strings.HasSuffix(singular, ending)) {
            return singular + "es"u8;
        }
    }
    nint l = len(singular);
    if (l >= 2 && singular[l - 1] == 'o' && !isVowel[singular[l - 2]]) {
        return singular + "es"u8;
    }
    if (l >= 2 && singular[l - 1] == 'y' && !isVowel[singular[l - 2]]) {
        return singular.slice(0, l - 1) + "ies";
    }

    return singular + "s"u8;
}

public static @string Plural(nint quantity, @string singular, @string plural) {
    return fmt.Sprintf("%s %s"u8, humanize.Comma((int64)quantity), PluralWord(quantity, singular, plural));
}

public static @string WordSeries(slice<@string> words, @string conjunction) {
    switch (len(words)) {
    case 0: {
        return "";
    }
    case 1: {
        return words[0];
    }
    default: {
        return fmt.Sprintf("%s %s %s"u8, strings.Join(words.slice(0, len(words) - 1), ", "), conjunction, words[len(words) - 1]);
    }}

}

public static @string OxfordWordSeries(slice<@string> words, @string conjunction) {
    switch (len(words)) {
    case 0: {
        return "";
    }
    case 1: {
        return words[0];
    }
    case 2: {
        return strings.Join(words, fmt.Sprintf(" %s "u8, conjunction));
    }
    default: {
        return fmt.Sprintf("%s, %s %s"u8, strings.Join(words.slice(0, len(words) - 1), ", "), conjunction, words[len(words) - 1]);
    }}

}

} // end english_package
