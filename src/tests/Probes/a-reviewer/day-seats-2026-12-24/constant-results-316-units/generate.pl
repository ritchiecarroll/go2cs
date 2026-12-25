# Generates cr1/main.go: one unit per (result type, constant return arm) of a func literal.
use strict; use warnings;
my @signed   = ('7', '1 + 2', '1 << 3', '6 / 2.0', "'a'", "'a' + 1", '-5', '2 * 1.5', 'k', 'k + 1', '7 % 4', '(3)', '10 - 3*2', '^1');
my @unsigned = ('7', '1 + 2', '1 << 3', '6 / 2.0', "'a'", "'a' + 1", '2 * 1.5', 'k', 'k + 1', '7 % 4', '(3)', '10 - 3*2');
my @floats   = ('7', '1 + 2', '1 << 3', '6 / 2.0', '1 / 2', '0.5', '1.5 + 1', "'a'", '-5', 'k', 'k + 1', 'kf', 'kf * 2', '1e3', '3 / 2', '-0.25');
my @complexs = ('7', '1 + 2', '1 + 2i', '2i', '1.5', 'k', 'kf * 2', '-5', '(1 + 2i) * 2', '1.5 + 1');
my @kinds = ( (map { [$_, \@signed] } qw(int int8 int16 int32 int64 MyInt MyI32 MyI8 Dur)), (map { [$_, \@unsigned] } qw(uint uint8 uint16 uint32 uint64 uintptr MyU8 MyU)),
              (map { [$_, \@floats] } qw(float32 float64 MyF MyF32)), (map { [$_, \@complexs] } qw(complex64 complex128 MyC)) );
print <<'HEAD';
// A func literal with a numeric result whose return is a constant without a type: what the result is to %T, to a type
// assertion, to a map with keys of type any and to a generic that infers from the literal. Generated.
package main

import "fmt"

type MyInt int
type MyI32 int32
type MyI8 int8
type Dur int64
type MyU8 uint8
type MyU uint
type MyF float64
type MyF32 float32
type MyC complex128

const k = 4
const kf = 2.5

func is[K any](v any) bool { _, ok := v.(K); return ok }

func infer[T any](f func() T) string { return fmt.Sprintf("%T", f()) }

func hit[K comparable](want K, got any) string {
	m := map[any]string{want: "hit"}
	if s, ok := m[got]; ok {
		return s
	}
	return "miss"
}

func show(n int, f func() string) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Printf("u%04d PANIC %v\n", n, r)
		}
	}()
	fmt.Printf("u%04d %s\n", n, f())
}

HEAD
my $n = 0; my @calls;
for my $kd (@kinds) { my ($kind, $arms) = @$kd;
  for my $arm (@$arms) { $n++; my $u = sprintf("u%04d", $n); push @calls, "\tshow($n, $u)\n";
    (my $shown = $arm) =~ s/%/%%/g;
    print "func $u() string {\n\tf := func() $kind { return $arm }\n\tg := func(c bool, x $kind) $kind {\n\t\tif c {\n\t\t\treturn x\n\t\t}\n\t\treturn $arm\n\t}\n";
    print "\treturn fmt.Sprintf(\"$kind|$shown|%T=%v|%v|%v|%v|%T|%T=%v\", f(), f(), is[$kind](f()), hit($kind($arm), f()), infer(func() $kind { return $arm }), f, g(false, 0), g(false, 0))\n}\n\n";
  } }
print "func main() {\n", @calls, "}\n";
