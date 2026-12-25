package main

import "fmt"

type Meta struct{ N int }

var total = 100

func sum(xs ...int) int {
	t := 0
	for _, x := range xs {
		t += x
	}
	return t
}

func line(vs ...any) { fmt.Println(vs...) }

type W struct{ n int }

func (w W) add(add ...int) int { return w.n + sum(add...) }

func (w *W) grow(grow ...int) []int {
	grow = append(grow, w.n)
	w.n = len(grow)
	return grow
}

func rec(rec ...int) int {
	if len(rec) == 0 {
		return 0
	}
	return rec[0] + sum(rec[1:]...)
}

func metas(Meta ...Meta) int {
	t := 0
	for _, m := range Meta {
		t += m.N
	}
	return t
}

func blank(_ ...int) int { return 1 }

func shadow(xs ...int) int {
	t := 0
	for _, xs := range xs {
		t += xs
	}
	if xs := len(xs); xs > 1 {
		t += xs
	}
	return t
}

func gen[T any](t T, T2 ...T) (T, int) { return t, len(T2) }

func r_abstract(abstract ...int) int {
	t := 0
	for _, x := range abstract {
		t += x
	}
	if len(abstract) > 1 {
		t += abstract[1]
	}
	return t
}

func f_abstract(abstract ...int) int { return sum(abstract...) }

func a_abstract(abstract ...int) []int {
	abstract = append(abstract, 7)
	g := func() { abstract[0]++ }
	g()
	p := &abstract[0]
	*p += 10
	return abstract
}

func r_as(as ...int) int {
	t := 0
	for _, x := range as {
		t += x
	}
	if len(as) > 1 {
		t += as[1]
	}
	return t
}

func f_as(as ...int) int { return sum(as...) }

func a_as(as ...int) []int {
	as = append(as, 7)
	g := func() { as[0]++ }
	g()
	p := &as[0]
	*p += 10
	return as
}

func r_base(base ...int) int {
	t := 0
	for _, x := range base {
		t += x
	}
	if len(base) > 1 {
		t += base[1]
	}
	return t
}

func f_base(base ...int) int { return sum(base...) }

func a_base(base ...int) []int {
	base = append(base, 7)
	g := func() { base[0]++ }
	g()
	p := &base[0]
	*p += 10
	return base
}

func r_bool(bool ...int) int {
	t := 0
	for _, x := range bool {
		t += x
	}
	if len(bool) > 1 {
		t += bool[1]
	}
	return t
}

func f_bool(bool ...int) int { return sum(bool...) }

func a_bool(bool ...int) []int {
	bool = append(bool, 7)
	g := func() { bool[0]++ }
	g()
	p := &bool[0]
	*p += 10
	return bool
}

func r_byte(byte ...int) int {
	t := 0
	for _, x := range byte {
		t += x
	}
	if len(byte) > 1 {
		t += byte[1]
	}
	return t
}

func f_byte(byte ...int) int { return sum(byte...) }

func a_byte(byte ...int) []int {
	byte = append(byte, 7)
	g := func() { byte[0]++ }
	g()
	p := &byte[0]
	*p += 10
	return byte
}

func r_catch(catch ...int) int {
	t := 0
	for _, x := range catch {
		t += x
	}
	if len(catch) > 1 {
		t += catch[1]
	}
	return t
}

func f_catch(catch ...int) int { return sum(catch...) }

func a_catch(catch ...int) []int {
	catch = append(catch, 7)
	g := func() { catch[0]++ }
	g()
	p := &catch[0]
	*p += 10
	return catch
}

func r_char(char ...int) int {
	t := 0
	for _, x := range char {
		t += x
	}
	if len(char) > 1 {
		t += char[1]
	}
	return t
}

func f_char(char ...int) int { return sum(char...) }

func a_char(char ...int) []int {
	char = append(char, 7)
	g := func() { char[0]++ }
	g()
	p := &char[0]
	*p += 10
	return char
}

func r_checked(checked ...int) int {
	t := 0
	for _, x := range checked {
		t += x
	}
	if len(checked) > 1 {
		t += checked[1]
	}
	return t
}

func f_checked(checked ...int) int { return sum(checked...) }

func a_checked(checked ...int) []int {
	checked = append(checked, 7)
	g := func() { checked[0]++ }
	g()
	p := &checked[0]
	*p += 10
	return checked
}

func r_class(class ...int) int {
	t := 0
	for _, x := range class {
		t += x
	}
	if len(class) > 1 {
		t += class[1]
	}
	return t
}

func f_class(class ...int) int { return sum(class...) }

func a_class(class ...int) []int {
	class = append(class, 7)
	g := func() { class[0]++ }
	g()
	p := &class[0]
	*p += 10
	return class
}

func r_decimal(decimal ...int) int {
	t := 0
	for _, x := range decimal {
		t += x
	}
	if len(decimal) > 1 {
		t += decimal[1]
	}
	return t
}

func f_decimal(decimal ...int) int { return sum(decimal...) }

func a_decimal(decimal ...int) []int {
	decimal = append(decimal, 7)
	g := func() { decimal[0]++ }
	g()
	p := &decimal[0]
	*p += 10
	return decimal
}

func r_delegate(delegate ...int) int {
	t := 0
	for _, x := range delegate {
		t += x
	}
	if len(delegate) > 1 {
		t += delegate[1]
	}
	return t
}

func f_delegate(delegate ...int) int { return sum(delegate...) }

func a_delegate(delegate ...int) []int {
	delegate = append(delegate, 7)
	g := func() { delegate[0]++ }
	g()
	p := &delegate[0]
	*p += 10
	return delegate
}

func r_do(do ...int) int {
	t := 0
	for _, x := range do {
		t += x
	}
	if len(do) > 1 {
		t += do[1]
	}
	return t
}

func f_do(do ...int) int { return sum(do...) }

func a_do(do ...int) []int {
	do = append(do, 7)
	g := func() { do[0]++ }
	g()
	p := &do[0]
	*p += 10
	return do
}

func r_double(double ...int) int {
	t := 0
	for _, x := range double {
		t += x
	}
	if len(double) > 1 {
		t += double[1]
	}
	return t
}

func f_double(double ...int) int { return sum(double...) }

func a_double(double ...int) []int {
	double = append(double, 7)
	g := func() { double[0]++ }
	g()
	p := &double[0]
	*p += 10
	return double
}

func r_enum(enum ...int) int {
	t := 0
	for _, x := range enum {
		t += x
	}
	if len(enum) > 1 {
		t += enum[1]
	}
	return t
}

func f_enum(enum ...int) int { return sum(enum...) }

func a_enum(enum ...int) []int {
	enum = append(enum, 7)
	g := func() { enum[0]++ }
	g()
	p := &enum[0]
	*p += 10
	return enum
}

func r_event(event ...int) int {
	t := 0
	for _, x := range event {
		t += x
	}
	if len(event) > 1 {
		t += event[1]
	}
	return t
}

func f_event(event ...int) int { return sum(event...) }

func a_event(event ...int) []int {
	event = append(event, 7)
	g := func() { event[0]++ }
	g()
	p := &event[0]
	*p += 10
	return event
}

func r_explicit(explicit ...int) int {
	t := 0
	for _, x := range explicit {
		t += x
	}
	if len(explicit) > 1 {
		t += explicit[1]
	}
	return t
}

func f_explicit(explicit ...int) int { return sum(explicit...) }

func a_explicit(explicit ...int) []int {
	explicit = append(explicit, 7)
	g := func() { explicit[0]++ }
	g()
	p := &explicit[0]
	*p += 10
	return explicit
}

func r_extern(extern ...int) int {
	t := 0
	for _, x := range extern {
		t += x
	}
	if len(extern) > 1 {
		t += extern[1]
	}
	return t
}

func f_extern(extern ...int) int { return sum(extern...) }

func a_extern(extern ...int) []int {
	extern = append(extern, 7)
	g := func() { extern[0]++ }
	g()
	p := &extern[0]
	*p += 10
	return extern
}

func r_false(false ...int) int {
	t := 0
	for _, x := range false {
		t += x
	}
	if len(false) > 1 {
		t += false[1]
	}
	return t
}

func f_false(false ...int) int { return sum(false...) }

func a_false(false ...int) []int {
	false = append(false, 7)
	g := func() { false[0]++ }
	g()
	p := &false[0]
	*p += 10
	return false
}

func r_finally(finally ...int) int {
	t := 0
	for _, x := range finally {
		t += x
	}
	if len(finally) > 1 {
		t += finally[1]
	}
	return t
}

func f_finally(finally ...int) int { return sum(finally...) }

func a_finally(finally ...int) []int {
	finally = append(finally, 7)
	g := func() { finally[0]++ }
	g()
	p := &finally[0]
	*p += 10
	return finally
}

func r_fixed(fixed ...int) int {
	t := 0
	for _, x := range fixed {
		t += x
	}
	if len(fixed) > 1 {
		t += fixed[1]
	}
	return t
}

func f_fixed(fixed ...int) int { return sum(fixed...) }

func a_fixed(fixed ...int) []int {
	fixed = append(fixed, 7)
	g := func() { fixed[0]++ }
	g()
	p := &fixed[0]
	*p += 10
	return fixed
}

func r_float(float ...int) int {
	t := 0
	for _, x := range float {
		t += x
	}
	if len(float) > 1 {
		t += float[1]
	}
	return t
}

func f_float(float ...int) int { return sum(float...) }

func a_float(float ...int) []int {
	float = append(float, 7)
	g := func() { float[0]++ }
	g()
	p := &float[0]
	*p += 10
	return float
}

func r_foreach(foreach ...int) int {
	t := 0
	for _, x := range foreach {
		t += x
	}
	if len(foreach) > 1 {
		t += foreach[1]
	}
	return t
}

func f_foreach(foreach ...int) int { return sum(foreach...) }

func a_foreach(foreach ...int) []int {
	foreach = append(foreach, 7)
	g := func() { foreach[0]++ }
	g()
	p := &foreach[0]
	*p += 10
	return foreach
}

func r_implicit(implicit ...int) int {
	t := 0
	for _, x := range implicit {
		t += x
	}
	if len(implicit) > 1 {
		t += implicit[1]
	}
	return t
}

func f_implicit(implicit ...int) int { return sum(implicit...) }

func a_implicit(implicit ...int) []int {
	implicit = append(implicit, 7)
	g := func() { implicit[0]++ }
	g()
	p := &implicit[0]
	*p += 10
	return implicit
}

func r_in(in ...int) int {
	t := 0
	for _, x := range in {
		t += x
	}
	if len(in) > 1 {
		t += in[1]
	}
	return t
}

func f_in(in ...int) int { return sum(in...) }

func a_in(in ...int) []int {
	in = append(in, 7)
	g := func() { in[0]++ }
	g()
	p := &in[0]
	*p += 10
	return in
}

func r_int(int ...int) int {
	t := 0
	for _, x := range int {
		t += x
	}
	if len(int) > 1 {
		t += int[1]
	}
	return t
}

func f_int(int ...int) int { return sum(int...) }

func a_int(int ...int) []int {
	int = append(int, 7)
	g := func() { int[0]++ }
	g()
	p := &int[0]
	*p += 10
	return int
}

func r_internal(internal ...int) int {
	t := 0
	for _, x := range internal {
		t += x
	}
	if len(internal) > 1 {
		t += internal[1]
	}
	return t
}

func f_internal(internal ...int) int { return sum(internal...) }

func a_internal(internal ...int) []int {
	internal = append(internal, 7)
	g := func() { internal[0]++ }
	g()
	p := &internal[0]
	*p += 10
	return internal
}

func r_is(is ...int) int {
	t := 0
	for _, x := range is {
		t += x
	}
	if len(is) > 1 {
		t += is[1]
	}
	return t
}

func f_is(is ...int) int { return sum(is...) }

func a_is(is ...int) []int {
	is = append(is, 7)
	g := func() { is[0]++ }
	g()
	p := &is[0]
	*p += 10
	return is
}

func r_lock(lock ...int) int {
	t := 0
	for _, x := range lock {
		t += x
	}
	if len(lock) > 1 {
		t += lock[1]
	}
	return t
}

func f_lock(lock ...int) int { return sum(lock...) }

func a_lock(lock ...int) []int {
	lock = append(lock, 7)
	g := func() { lock[0]++ }
	g()
	p := &lock[0]
	*p += 10
	return lock
}

func r_long(long ...int) int {
	t := 0
	for _, x := range long {
		t += x
	}
	if len(long) > 1 {
		t += long[1]
	}
	return t
}

func f_long(long ...int) int { return sum(long...) }

func a_long(long ...int) []int {
	long = append(long, 7)
	g := func() { long[0]++ }
	g()
	p := &long[0]
	*p += 10
	return long
}

func r_namespace(namespace ...int) int {
	t := 0
	for _, x := range namespace {
		t += x
	}
	if len(namespace) > 1 {
		t += namespace[1]
	}
	return t
}

func f_namespace(namespace ...int) int { return sum(namespace...) }

func a_namespace(namespace ...int) []int {
	namespace = append(namespace, 7)
	g := func() { namespace[0]++ }
	g()
	p := &namespace[0]
	*p += 10
	return namespace
}

func r_new(new ...int) int {
	t := 0
	for _, x := range new {
		t += x
	}
	if len(new) > 1 {
		t += new[1]
	}
	return t
}

func f_new(new ...int) int { return sum(new...) }

func a_new(new ...int) []int {
	new = append(new, 7)
	g := func() { new[0]++ }
	g()
	p := &new[0]
	*p += 10
	return new
}

func r_null(null ...int) int {
	t := 0
	for _, x := range null {
		t += x
	}
	if len(null) > 1 {
		t += null[1]
	}
	return t
}

func f_null(null ...int) int { return sum(null...) }

func a_null(null ...int) []int {
	null = append(null, 7)
	g := func() { null[0]++ }
	g()
	p := &null[0]
	*p += 10
	return null
}

func r_object(object ...int) int {
	t := 0
	for _, x := range object {
		t += x
	}
	if len(object) > 1 {
		t += object[1]
	}
	return t
}

func f_object(object ...int) int { return sum(object...) }

func a_object(object ...int) []int {
	object = append(object, 7)
	g := func() { object[0]++ }
	g()
	p := &object[0]
	*p += 10
	return object
}

func r_operator(operator ...int) int {
	t := 0
	for _, x := range operator {
		t += x
	}
	if len(operator) > 1 {
		t += operator[1]
	}
	return t
}

func f_operator(operator ...int) int { return sum(operator...) }

func a_operator(operator ...int) []int {
	operator = append(operator, 7)
	g := func() { operator[0]++ }
	g()
	p := &operator[0]
	*p += 10
	return operator
}

func r_out(out ...int) int {
	t := 0
	for _, x := range out {
		t += x
	}
	if len(out) > 1 {
		t += out[1]
	}
	return t
}

func f_out(out ...int) int { return sum(out...) }

func a_out(out ...int) []int {
	out = append(out, 7)
	g := func() { out[0]++ }
	g()
	p := &out[0]
	*p += 10
	return out
}

func r_override(override ...int) int {
	t := 0
	for _, x := range override {
		t += x
	}
	if len(override) > 1 {
		t += override[1]
	}
	return t
}

func f_override(override ...int) int { return sum(override...) }

func a_override(override ...int) []int {
	override = append(override, 7)
	g := func() { override[0]++ }
	g()
	p := &override[0]
	*p += 10
	return override
}

func r_params(params ...int) int {
	t := 0
	for _, x := range params {
		t += x
	}
	if len(params) > 1 {
		t += params[1]
	}
	return t
}

func f_params(params ...int) int { return sum(params...) }

func a_params(params ...int) []int {
	params = append(params, 7)
	g := func() { params[0]++ }
	g()
	p := &params[0]
	*p += 10
	return params
}

func r_private(private ...int) int {
	t := 0
	for _, x := range private {
		t += x
	}
	if len(private) > 1 {
		t += private[1]
	}
	return t
}

func f_private(private ...int) int { return sum(private...) }

func a_private(private ...int) []int {
	private = append(private, 7)
	g := func() { private[0]++ }
	g()
	p := &private[0]
	*p += 10
	return private
}

func r_protected(protected ...int) int {
	t := 0
	for _, x := range protected {
		t += x
	}
	if len(protected) > 1 {
		t += protected[1]
	}
	return t
}

func f_protected(protected ...int) int { return sum(protected...) }

func a_protected(protected ...int) []int {
	protected = append(protected, 7)
	g := func() { protected[0]++ }
	g()
	p := &protected[0]
	*p += 10
	return protected
}

func r_public(public ...int) int {
	t := 0
	for _, x := range public {
		t += x
	}
	if len(public) > 1 {
		t += public[1]
	}
	return t
}

func f_public(public ...int) int { return sum(public...) }

func a_public(public ...int) []int {
	public = append(public, 7)
	g := func() { public[0]++ }
	g()
	p := &public[0]
	*p += 10
	return public
}

func r_readonly(readonly ...int) int {
	t := 0
	for _, x := range readonly {
		t += x
	}
	if len(readonly) > 1 {
		t += readonly[1]
	}
	return t
}

func f_readonly(readonly ...int) int { return sum(readonly...) }

func a_readonly(readonly ...int) []int {
	readonly = append(readonly, 7)
	g := func() { readonly[0]++ }
	g()
	p := &readonly[0]
	*p += 10
	return readonly
}

func r_ref(ref ...int) int {
	t := 0
	for _, x := range ref {
		t += x
	}
	if len(ref) > 1 {
		t += ref[1]
	}
	return t
}

func f_ref(ref ...int) int { return sum(ref...) }

func a_ref(ref ...int) []int {
	ref = append(ref, 7)
	g := func() { ref[0]++ }
	g()
	p := &ref[0]
	*p += 10
	return ref
}

func r_sbyte(sbyte ...int) int {
	t := 0
	for _, x := range sbyte {
		t += x
	}
	if len(sbyte) > 1 {
		t += sbyte[1]
	}
	return t
}

func f_sbyte(sbyte ...int) int { return sum(sbyte...) }

func a_sbyte(sbyte ...int) []int {
	sbyte = append(sbyte, 7)
	g := func() { sbyte[0]++ }
	g()
	p := &sbyte[0]
	*p += 10
	return sbyte
}

func r_sealed(sealed ...int) int {
	t := 0
	for _, x := range sealed {
		t += x
	}
	if len(sealed) > 1 {
		t += sealed[1]
	}
	return t
}

func f_sealed(sealed ...int) int { return sum(sealed...) }

func a_sealed(sealed ...int) []int {
	sealed = append(sealed, 7)
	g := func() { sealed[0]++ }
	g()
	p := &sealed[0]
	*p += 10
	return sealed
}

func r_short(short ...int) int {
	t := 0
	for _, x := range short {
		t += x
	}
	if len(short) > 1 {
		t += short[1]
	}
	return t
}

func f_short(short ...int) int { return sum(short...) }

func a_short(short ...int) []int {
	short = append(short, 7)
	g := func() { short[0]++ }
	g()
	p := &short[0]
	*p += 10
	return short
}

func r_sizeof(sizeof ...int) int {
	t := 0
	for _, x := range sizeof {
		t += x
	}
	if len(sizeof) > 1 {
		t += sizeof[1]
	}
	return t
}

func f_sizeof(sizeof ...int) int { return sum(sizeof...) }

func a_sizeof(sizeof ...int) []int {
	sizeof = append(sizeof, 7)
	g := func() { sizeof[0]++ }
	g()
	p := &sizeof[0]
	*p += 10
	return sizeof
}

func r_stackalloc(stackalloc ...int) int {
	t := 0
	for _, x := range stackalloc {
		t += x
	}
	if len(stackalloc) > 1 {
		t += stackalloc[1]
	}
	return t
}

func f_stackalloc(stackalloc ...int) int { return sum(stackalloc...) }

func a_stackalloc(stackalloc ...int) []int {
	stackalloc = append(stackalloc, 7)
	g := func() { stackalloc[0]++ }
	g()
	p := &stackalloc[0]
	*p += 10
	return stackalloc
}

func r_static(static ...int) int {
	t := 0
	for _, x := range static {
		t += x
	}
	if len(static) > 1 {
		t += static[1]
	}
	return t
}

func f_static(static ...int) int { return sum(static...) }

func a_static(static ...int) []int {
	static = append(static, 7)
	g := func() { static[0]++ }
	g()
	p := &static[0]
	*p += 10
	return static
}

func r_string(string ...int) int {
	t := 0
	for _, x := range string {
		t += x
	}
	if len(string) > 1 {
		t += string[1]
	}
	return t
}

func f_string(string ...int) int { return sum(string...) }

func a_string(string ...int) []int {
	string = append(string, 7)
	g := func() { string[0]++ }
	g()
	p := &string[0]
	*p += 10
	return string
}

func r_this(this ...int) int {
	t := 0
	for _, x := range this {
		t += x
	}
	if len(this) > 1 {
		t += this[1]
	}
	return t
}

func f_this(this ...int) int { return sum(this...) }

func a_this(this ...int) []int {
	this = append(this, 7)
	g := func() { this[0]++ }
	g()
	p := &this[0]
	*p += 10
	return this
}

func r_throw(throw ...int) int {
	t := 0
	for _, x := range throw {
		t += x
	}
	if len(throw) > 1 {
		t += throw[1]
	}
	return t
}

func f_throw(throw ...int) int { return sum(throw...) }

func a_throw(throw ...int) []int {
	throw = append(throw, 7)
	g := func() { throw[0]++ }
	g()
	p := &throw[0]
	*p += 10
	return throw
}

func r_true(true ...int) int {
	t := 0
	for _, x := range true {
		t += x
	}
	if len(true) > 1 {
		t += true[1]
	}
	return t
}

func f_true(true ...int) int { return sum(true...) }

func a_true(true ...int) []int {
	true = append(true, 7)
	g := func() { true[0]++ }
	g()
	p := &true[0]
	*p += 10
	return true
}

func r_try(try ...int) int {
	t := 0
	for _, x := range try {
		t += x
	}
	if len(try) > 1 {
		t += try[1]
	}
	return t
}

func f_try(try ...int) int { return sum(try...) }

func a_try(try ...int) []int {
	try = append(try, 7)
	g := func() { try[0]++ }
	g()
	p := &try[0]
	*p += 10
	return try
}

func r_typeof(typeof ...int) int {
	t := 0
	for _, x := range typeof {
		t += x
	}
	if len(typeof) > 1 {
		t += typeof[1]
	}
	return t
}

func f_typeof(typeof ...int) int { return sum(typeof...) }

func a_typeof(typeof ...int) []int {
	typeof = append(typeof, 7)
	g := func() { typeof[0]++ }
	g()
	p := &typeof[0]
	*p += 10
	return typeof
}

func r_uint(uint ...int) int {
	t := 0
	for _, x := range uint {
		t += x
	}
	if len(uint) > 1 {
		t += uint[1]
	}
	return t
}

func f_uint(uint ...int) int { return sum(uint...) }

func a_uint(uint ...int) []int {
	uint = append(uint, 7)
	g := func() { uint[0]++ }
	g()
	p := &uint[0]
	*p += 10
	return uint
}

func r_ulong(ulong ...int) int {
	t := 0
	for _, x := range ulong {
		t += x
	}
	if len(ulong) > 1 {
		t += ulong[1]
	}
	return t
}

func f_ulong(ulong ...int) int { return sum(ulong...) }

func a_ulong(ulong ...int) []int {
	ulong = append(ulong, 7)
	g := func() { ulong[0]++ }
	g()
	p := &ulong[0]
	*p += 10
	return ulong
}

func r_unchecked(unchecked ...int) int {
	t := 0
	for _, x := range unchecked {
		t += x
	}
	if len(unchecked) > 1 {
		t += unchecked[1]
	}
	return t
}

func f_unchecked(unchecked ...int) int { return sum(unchecked...) }

func a_unchecked(unchecked ...int) []int {
	unchecked = append(unchecked, 7)
	g := func() { unchecked[0]++ }
	g()
	p := &unchecked[0]
	*p += 10
	return unchecked
}

func r_unsafe(unsafe ...int) int {
	t := 0
	for _, x := range unsafe {
		t += x
	}
	if len(unsafe) > 1 {
		t += unsafe[1]
	}
	return t
}

func f_unsafe(unsafe ...int) int { return sum(unsafe...) }

func a_unsafe(unsafe ...int) []int {
	unsafe = append(unsafe, 7)
	g := func() { unsafe[0]++ }
	g()
	p := &unsafe[0]
	*p += 10
	return unsafe
}

func r_ushort(ushort ...int) int {
	t := 0
	for _, x := range ushort {
		t += x
	}
	if len(ushort) > 1 {
		t += ushort[1]
	}
	return t
}

func f_ushort(ushort ...int) int { return sum(ushort...) }

func a_ushort(ushort ...int) []int {
	ushort = append(ushort, 7)
	g := func() { ushort[0]++ }
	g()
	p := &ushort[0]
	*p += 10
	return ushort
}

func r_using(using ...int) int {
	t := 0
	for _, x := range using {
		t += x
	}
	if len(using) > 1 {
		t += using[1]
	}
	return t
}

func f_using(using ...int) int { return sum(using...) }

func a_using(using ...int) []int {
	using = append(using, 7)
	g := func() { using[0]++ }
	g()
	p := &using[0]
	*p += 10
	return using
}

func r_virtual(virtual ...int) int {
	t := 0
	for _, x := range virtual {
		t += x
	}
	if len(virtual) > 1 {
		t += virtual[1]
	}
	return t
}

func f_virtual(virtual ...int) int { return sum(virtual...) }

func a_virtual(virtual ...int) []int {
	virtual = append(virtual, 7)
	g := func() { virtual[0]++ }
	g()
	p := &virtual[0]
	*p += 10
	return virtual
}

func r_void(void ...int) int {
	t := 0
	for _, x := range void {
		t += x
	}
	if len(void) > 1 {
		t += void[1]
	}
	return t
}

func f_void(void ...int) int { return sum(void...) }

func a_void(void ...int) []int {
	void = append(void, 7)
	g := func() { void[0]++ }
	g()
	p := &void[0]
	*p += 10
	return void
}

func r_volatile(volatile ...int) int {
	t := 0
	for _, x := range volatile {
		t += x
	}
	if len(volatile) > 1 {
		t += volatile[1]
	}
	return t
}

func f_volatile(volatile ...int) int { return sum(volatile...) }

func a_volatile(volatile ...int) []int {
	volatile = append(volatile, 7)
	g := func() { volatile[0]++ }
	g()
	p := &volatile[0]
	*p += 10
	return volatile
}

func r_while(while ...int) int {
	t := 0
	for _, x := range while {
		t += x
	}
	if len(while) > 1 {
		t += while[1]
	}
	return t
}

func f_while(while ...int) int { return sum(while...) }

func a_while(while ...int) []int {
	while = append(while, 7)
	g := func() { while[0]++ }
	g()
	p := &while[0]
	*p += 10
	return while
}

func r_value(value ...int) int {
	t := 0
	for _, x := range value {
		t += x
	}
	if len(value) > 1 {
		t += value[1]
	}
	return t
}

func f_value(value ...int) int { return sum(value...) }

func a_value(value ...int) []int {
	value = append(value, 7)
	g := func() { value[0]++ }
	g()
	p := &value[0]
	*p += 10
	return value
}

func r_dynamic(dynamic ...int) int {
	t := 0
	for _, x := range dynamic {
		t += x
	}
	if len(dynamic) > 1 {
		t += dynamic[1]
	}
	return t
}

func f_dynamic(dynamic ...int) int { return sum(dynamic...) }

func a_dynamic(dynamic ...int) []int {
	dynamic = append(dynamic, 7)
	g := func() { dynamic[0]++ }
	g()
	p := &dynamic[0]
	*p += 10
	return dynamic
}

func r_async(async ...int) int {
	t := 0
	for _, x := range async {
		t += x
	}
	if len(async) > 1 {
		t += async[1]
	}
	return t
}

func f_async(async ...int) int { return sum(async...) }

func a_async(async ...int) []int {
	async = append(async, 7)
	g := func() { async[0]++ }
	g()
	p := &async[0]
	*p += 10
	return async
}

func r_await(await ...int) int {
	t := 0
	for _, x := range await {
		t += x
	}
	if len(await) > 1 {
		t += await[1]
	}
	return t
}

func f_await(await ...int) int { return sum(await...) }

func a_await(await ...int) []int {
	await = append(await, 7)
	g := func() { await[0]++ }
	g()
	p := &await[0]
	*p += 10
	return await
}

func r_nint(nint ...int) int {
	t := 0
	for _, x := range nint {
		t += x
	}
	if len(nint) > 1 {
		t += nint[1]
	}
	return t
}

func f_nint(nint ...int) int { return sum(nint...) }

func a_nint(nint ...int) []int {
	nint = append(nint, 7)
	g := func() { nint[0]++ }
	g()
	p := &nint[0]
	*p += 10
	return nint
}

func r_nuint(nuint ...int) int {
	t := 0
	for _, x := range nuint {
		t += x
	}
	if len(nuint) > 1 {
		t += nuint[1]
	}
	return t
}

func f_nuint(nuint ...int) int { return sum(nuint...) }

func a_nuint(nuint ...int) []int {
	nuint = append(nuint, 7)
	g := func() { nuint[0]++ }
	g()
	p := &nuint[0]
	*p += 10
	return nuint
}

func r_args(args ...int) int {
	t := 0
	for _, x := range args {
		t += x
	}
	if len(args) > 1 {
		t += args[1]
	}
	return t
}

func f_args(args ...int) int { return sum(args...) }

func a_args(args ...int) []int {
	args = append(args, 7)
	g := func() { args[0]++ }
	g()
	p := &args[0]
	*p += 10
	return args
}

func r_get(get ...int) int {
	t := 0
	for _, x := range get {
		t += x
	}
	if len(get) > 1 {
		t += get[1]
	}
	return t
}

func f_get(get ...int) int { return sum(get...) }

func a_get(get ...int) []int {
	get = append(get, 7)
	g := func() { get[0]++ }
	g()
	p := &get[0]
	*p += 10
	return get
}

func r_set(set ...int) int {
	t := 0
	for _, x := range set {
		t += x
	}
	if len(set) > 1 {
		t += set[1]
	}
	return t
}

func f_set(set ...int) int { return sum(set...) }

func a_set(set ...int) []int {
	set = append(set, 7)
	g := func() { set[0]++ }
	g()
	p := &set[0]
	*p += 10
	return set
}

func r_add(add ...int) int {
	t := 0
	for _, x := range add {
		t += x
	}
	if len(add) > 1 {
		t += add[1]
	}
	return t
}

func f_add(add ...int) int { return sum(add...) }

func a_add(add ...int) []int {
	add = append(add, 7)
	g := func() { add[0]++ }
	g()
	p := &add[0]
	*p += 10
	return add
}

func r_remove(remove ...int) int {
	t := 0
	for _, x := range remove {
		t += x
	}
	if len(remove) > 1 {
		t += remove[1]
	}
	return t
}

func f_remove(remove ...int) int { return sum(remove...) }

func a_remove(remove ...int) []int {
	remove = append(remove, 7)
	g := func() { remove[0]++ }
	g()
	p := &remove[0]
	*p += 10
	return remove
}

func r_where(where ...int) int {
	t := 0
	for _, x := range where {
		t += x
	}
	if len(where) > 1 {
		t += where[1]
	}
	return t
}

func f_where(where ...int) int { return sum(where...) }

func a_where(where ...int) []int {
	where = append(where, 7)
	g := func() { where[0]++ }
	g()
	p := &where[0]
	*p += 10
	return where
}

func r_yield(yield ...int) int {
	t := 0
	for _, x := range yield {
		t += x
	}
	if len(yield) > 1 {
		t += yield[1]
	}
	return t
}

func f_yield(yield ...int) int { return sum(yield...) }

func a_yield(yield ...int) []int {
	yield = append(yield, 7)
	g := func() { yield[0]++ }
	g()
	p := &yield[0]
	*p += 10
	return yield
}

func r_record(record ...int) int {
	t := 0
	for _, x := range record {
		t += x
	}
	if len(record) > 1 {
		t += record[1]
	}
	return t
}

func f_record(record ...int) int { return sum(record...) }

func a_record(record ...int) []int {
	record = append(record, 7)
	g := func() { record[0]++ }
	g()
	p := &record[0]
	*p += 10
	return record
}

func r_file(file ...int) int {
	t := 0
	for _, x := range file {
		t += x
	}
	if len(file) > 1 {
		t += file[1]
	}
	return t
}

func f_file(file ...int) int { return sum(file...) }

func a_file(file ...int) []int {
	file = append(file, 7)
	g := func() { file[0]++ }
	g()
	p := &file[0]
	*p += 10
	return file
}

func r_required(required ...int) int {
	t := 0
	for _, x := range required {
		t += x
	}
	if len(required) > 1 {
		t += required[1]
	}
	return t
}

func f_required(required ...int) int { return sum(required...) }

func a_required(required ...int) []int {
	required = append(required, 7)
	g := func() { required[0]++ }
	g()
	p := &required[0]
	*p += 10
	return required
}

func r_scoped(scoped ...int) int {
	t := 0
	for _, x := range scoped {
		t += x
	}
	if len(scoped) > 1 {
		t += scoped[1]
	}
	return t
}

func f_scoped(scoped ...int) int { return sum(scoped...) }

func a_scoped(scoped ...int) []int {
	scoped = append(scoped, 7)
	g := func() { scoped[0]++ }
	g()
	p := &scoped[0]
	*p += 10
	return scoped
}

func r_global(global ...int) int {
	t := 0
	for _, x := range global {
		t += x
	}
	if len(global) > 1 {
		t += global[1]
	}
	return t
}

func f_global(global ...int) int { return sum(global...) }

func a_global(global ...int) []int {
	global = append(global, 7)
	g := func() { global[0]++ }
	g()
	p := &global[0]
	*p += 10
	return global
}

func r_partial(partial ...int) int {
	t := 0
	for _, x := range partial {
		t += x
	}
	if len(partial) > 1 {
		t += partial[1]
	}
	return t
}

func f_partial(partial ...int) int { return sum(partial...) }

func a_partial(partial ...int) []int {
	partial = append(partial, 7)
	g := func() { partial[0]++ }
	g()
	p := &partial[0]
	*p += 10
	return partial
}

func r_nameof(nameof ...int) int {
	t := 0
	for _, x := range nameof {
		t += x
	}
	if len(nameof) > 1 {
		t += nameof[1]
	}
	return t
}

func f_nameof(nameof ...int) int { return sum(nameof...) }

func a_nameof(nameof ...int) []int {
	nameof = append(nameof, 7)
	g := func() { nameof[0]++ }
	g()
	p := &nameof[0]
	*p += 10
	return nameof
}

func r_when(when ...int) int {
	t := 0
	for _, x := range when {
		t += x
	}
	if len(when) > 1 {
		t += when[1]
	}
	return t
}

func f_when(when ...int) int { return sum(when...) }

func a_when(when ...int) []int {
	when = append(when, 7)
	g := func() { when[0]++ }
	g()
	p := &when[0]
	*p += 10
	return when
}

func r_and(and ...int) int {
	t := 0
	for _, x := range and {
		t += x
	}
	if len(and) > 1 {
		t += and[1]
	}
	return t
}

func f_and(and ...int) int { return sum(and...) }

func a_and(and ...int) []int {
	and = append(and, 7)
	g := func() { and[0]++ }
	g()
	p := &and[0]
	*p += 10
	return and
}

func r_or(or ...int) int {
	t := 0
	for _, x := range or {
		t += x
	}
	if len(or) > 1 {
		t += or[1]
	}
	return t
}

func f_or(or ...int) int { return sum(or...) }

func a_or(or ...int) []int {
	or = append(or, 7)
	g := func() { or[0]++ }
	g()
	p := &or[0]
	*p += 10
	return or
}

func r_not(not ...int) int {
	t := 0
	for _, x := range not {
		t += x
	}
	if len(not) > 1 {
		t += not[1]
	}
	return t
}

func f_not(not ...int) int { return sum(not...) }

func a_not(not ...int) []int {
	not = append(not, 7)
	g := func() { not[0]++ }
	g()
	p := &not[0]
	*p += 10
	return not
}

func r_with(with ...int) int {
	t := 0
	for _, x := range with {
		t += x
	}
	if len(with) > 1 {
		t += with[1]
	}
	return t
}

func f_with(with ...int) int { return sum(with...) }

func a_with(with ...int) []int {
	with = append(with, 7)
	g := func() { with[0]++ }
	g()
	p := &with[0]
	*p += 10
	return with
}

func r_init(init ...int) int {
	t := 0
	for _, x := range init {
		t += x
	}
	if len(init) > 1 {
		t += init[1]
	}
	return t
}

func f_init(init ...int) int { return sum(init...) }

func a_init(init ...int) []int {
	init = append(init, 7)
	g := func() { init[0]++ }
	g()
	p := &init[0]
	*p += 10
	return init
}

func r_managed(managed ...int) int {
	t := 0
	for _, x := range managed {
		t += x
	}
	if len(managed) > 1 {
		t += managed[1]
	}
	return t
}

func f_managed(managed ...int) int { return sum(managed...) }

func a_managed(managed ...int) []int {
	managed = append(managed, 7)
	g := func() { managed[0]++ }
	g()
	p := &managed[0]
	*p += 10
	return managed
}

func r_unmanaged(unmanaged ...int) int {
	t := 0
	for _, x := range unmanaged {
		t += x
	}
	if len(unmanaged) > 1 {
		t += unmanaged[1]
	}
	return t
}

func f_unmanaged(unmanaged ...int) int { return sum(unmanaged...) }

func a_unmanaged(unmanaged ...int) []int {
	unmanaged = append(unmanaged, 7)
	g := func() { unmanaged[0]++ }
	g()
	p := &unmanaged[0]
	*p += 10
	return unmanaged
}

func r_field(field ...int) int {
	t := 0
	for _, x := range field {
		t += x
	}
	if len(field) > 1 {
		t += field[1]
	}
	return t
}

func f_field(field ...int) int { return sum(field...) }

func a_field(field ...int) []int {
	field = append(field, 7)
	g := func() { field[0]++ }
	g()
	p := &field[0]
	*p += 10
	return field
}

func r_notnull(notnull ...int) int {
	t := 0
	for _, x := range notnull {
		t += x
	}
	if len(notnull) > 1 {
		t += notnull[1]
	}
	return t
}

func f_notnull(notnull ...int) int { return sum(notnull...) }

func a_notnull(notnull ...int) []int {
	notnull = append(notnull, 7)
	g := func() { notnull[0]++ }
	g()
	p := &notnull[0]
	*p += 10
	return notnull
}

func r_slice(slice ...int) int {
	t := 0
	for _, x := range slice {
		t += x
	}
	if len(slice) > 1 {
		t += slice[1]
	}
	return t
}

func f_slice(slice ...int) int { return sum(slice...) }

func a_slice(slice ...int) []int {
	slice = append(slice, 7)
	g := func() { slice[0]++ }
	g()
	p := &slice[0]
	*p += 10
	return slice
}

func r_array(array ...int) int {
	t := 0
	for _, x := range array {
		t += x
	}
	if len(array) > 1 {
		t += array[1]
	}
	return t
}

func f_array(array ...int) int { return sum(array...) }

func a_array(array ...int) []int {
	array = append(array, 7)
	g := func() { array[0]++ }
	g()
	p := &array[0]
	*p += 10
	return array
}

func r_channel(channel ...int) int {
	t := 0
	for _, x := range channel {
		t += x
	}
	if len(channel) > 1 {
		t += channel[1]
	}
	return t
}

func f_channel(channel ...int) int { return sum(channel...) }

func a_channel(channel ...int) []int {
	channel = append(channel, 7)
	g := func() { channel[0]++ }
	g()
	p := &channel[0]
	*p += 10
	return channel
}

func r_builtin(builtin ...int) int {
	t := 0
	for _, x := range builtin {
		t += x
	}
	if len(builtin) > 1 {
		t += builtin[1]
	}
	return t
}

func f_builtin(builtin ...int) int { return sum(builtin...) }

func a_builtin(builtin ...int) []int {
	builtin = append(builtin, 7)
	g := func() { builtin[0]++ }
	g()
	p := &builtin[0]
	*p += 10
	return builtin
}

func r_main(main ...int) int {
	t := 0
	for _, x := range main {
		t += x
	}
	if len(main) > 1 {
		t += main[1]
	}
	return t
}

func f_main(main ...int) int { return sum(main...) }

func a_main(main ...int) []int {
	main = append(main, 7)
	g := func() { main[0]++ }
	g()
	p := &main[0]
	*p += 10
	return main
}

func r_nil(nil ...int) int {
	t := 0
	for _, x := range nil {
		t += x
	}
	if len(nil) > 1 {
		t += nil[1]
	}
	return t
}

func f_nil(nil ...int) int { return sum(nil...) }

func a_nil(nil ...int) []int {
	nil = append(nil, 7)
	g := func() { nil[0]++ }
	g()
	p := &nil[0]
	*p += 10
	return nil
}

func r_len(len ...int) int {
	t := 0
	for _, x := range len {
		t += x
	}
	return t
}

func f_len(len ...int) int { return sum(len...) }

func a_len(len ...int) []int {
	len = append(len, 7)
	g := func() { len[0]++ }
	g()
	p := &len[0]
	*p += 10
	return len
}

func r_append(append ...int) int {
	t := 0
	for _, x := range append {
		t += x
	}
	if len(append) > 1 {
		t += append[1]
	}
	return t
}

func f_append(append ...int) int { return sum(append...) }

func r_make(make ...int) int {
	t := 0
	for _, x := range make {
		t += x
	}
	if len(make) > 1 {
		t += make[1]
	}
	return t
}

func f_make(make ...int) int { return sum(make...) }

func a_make(make ...int) []int {
	make = append(make, 7)
	g := func() { make[0]++ }
	g()
	p := &make[0]
	*p += 10
	return make
}

func r_cap(cap ...int) int {
	t := 0
	for _, x := range cap {
		t += x
	}
	if len(cap) > 1 {
		t += cap[1]
	}
	return t
}

func f_cap(cap ...int) int { return sum(cap...) }

func a_cap(cap ...int) []int {
	cap = append(cap, 7)
	g := func() { cap[0]++ }
	g()
	p := &cap[0]
	*p += 10
	return cap
}

func r_copy(copy ...int) int {
	t := 0
	for _, x := range copy {
		t += x
	}
	if len(copy) > 1 {
		t += copy[1]
	}
	return t
}

func f_copy(copy ...int) int { return sum(copy...) }

func a_copy(copy ...int) []int {
	copy = append(copy, 7)
	g := func() { copy[0]++ }
	g()
	p := &copy[0]
	*p += 10
	return copy
}

func r_any(any ...int) int {
	t := 0
	for _, x := range any {
		t += x
	}
	if len(any) > 1 {
		t += any[1]
	}
	return t
}

func f_any(any ...int) int { return sum(any...) }

func a_any(any ...int) []int {
	any = append(any, 7)
	g := func() { any[0]++ }
	g()
	p := &any[0]
	*p += 10
	return any
}

func r_error(error ...int) int {
	t := 0
	for _, x := range error {
		t += x
	}
	if len(error) > 1 {
		t += error[1]
	}
	return t
}

func f_error(error ...int) int { return sum(error...) }

func a_error(error ...int) []int {
	error = append(error, 7)
	g := func() { error[0]++ }
	g()
	p := &error[0]
	*p += 10
	return error
}

func r_iota(iota ...int) int {
	t := 0
	for _, x := range iota {
		t += x
	}
	if len(iota) > 1 {
		t += iota[1]
	}
	return t
}

func f_iota(iota ...int) int { return sum(iota...) }

func a_iota(iota ...int) []int {
	iota = append(iota, 7)
	g := func() { iota[0]++ }
	g()
	p := &iota[0]
	*p += 10
	return iota
}

func r_rune(rune ...int) int {
	t := 0
	for _, x := range rune {
		t += x
	}
	if len(rune) > 1 {
		t += rune[1]
	}
	return t
}

func f_rune(rune ...int) int { return sum(rune...) }

func a_rune(rune ...int) []int {
	rune = append(rune, 7)
	g := func() { rune[0]++ }
	g()
	p := &rune[0]
	*p += 10
	return rune
}

func r_uintptr(uintptr ...int) int {
	t := 0
	for _, x := range uintptr {
		t += x
	}
	if len(uintptr) > 1 {
		t += uintptr[1]
	}
	return t
}

func f_uintptr(uintptr ...int) int { return sum(uintptr...) }

func a_uintptr(uintptr ...int) []int {
	uintptr = append(uintptr, 7)
	g := func() { uintptr[0]++ }
	g()
	p := &uintptr[0]
	*p += 10
	return uintptr
}

func r_float64(float64 ...int) int {
	t := 0
	for _, x := range float64 {
		t += x
	}
	if len(float64) > 1 {
		t += float64[1]
	}
	return t
}

func f_float64(float64 ...int) int { return sum(float64...) }

func a_float64(float64 ...int) []int {
	float64 = append(float64, 7)
	g := func() { float64[0]++ }
	g()
	p := &float64[0]
	*p += 10
	return float64
}

func r_complex128(complex128 ...int) int {
	t := 0
	for _, x := range complex128 {
		t += x
	}
	if len(complex128) > 1 {
		t += complex128[1]
	}
	return t
}

func f_complex128(complex128 ...int) int { return sum(complex128...) }

func a_complex128(complex128 ...int) []int {
	complex128 = append(complex128, 7)
	g := func() { complex128[0]++ }
	g()
	p := &complex128[0]
	*p += 10
	return complex128
}

func r_xtotal(total ...int) int {
	t := 0
	for _, x := range total {
		t += x
	}
	if len(total) > 1 {
		t += total[1]
	}
	return t
}

func f_xtotal(total ...int) int { return sum(total...) }

func a_xtotal(total ...int) []int {
	total = append(total, 7)
	g := func() { total[0]++ }
	g()
	p := &total[0]
	*p += 10
	return total
}

func r_xMeta(Meta ...int) int {
	t := 0
	for _, x := range Meta {
		t += x
	}
	if len(Meta) > 1 {
		t += Meta[1]
	}
	return t
}

func f_xMeta(Meta ...int) int { return sum(Meta...) }

func a_xMeta(Meta ...int) []int {
	Meta = append(Meta, 7)
	g := func() { Meta[0]++ }
	g()
	p := &Meta[0]
	*p += 10
	return Meta
}

func r_xsum(sum ...int) int {
	t := 0
	for _, x := range sum {
		t += x
	}
	if len(sum) > 1 {
		t += sum[1]
	}
	return t
}

func f_xsum(sum ...int) int { return r_xsum(sum...) }

func a_xsum(sum ...int) []int {
	sum = append(sum, 7)
	g := func() { sum[0]++ }
	g()
	p := &sum[0]
	*p += 10
	return sum
}

func r_xline(line ...int) int {
	t := 0
	for _, x := range line {
		t += x
	}
	if len(line) > 1 {
		t += line[1]
	}
	return t
}

func f_xline(line ...int) int { return sum(line...) }

func a_xline(line ...int) []int {
	line = append(line, 7)
	g := func() { line[0]++ }
	g()
	p := &line[0]
	*p += 10
	return line
}

func r_xrec(rec ...int) int {
	t := 0
	for _, x := range rec {
		t += x
	}
	if len(rec) > 1 {
		t += rec[1]
	}
	return t
}

func f_xrec(rec ...int) int { return sum(rec...) }

func a_xrec(rec ...int) []int {
	rec = append(rec, 7)
	g := func() { rec[0]++ }
	g()
	p := &rec[0]
	*p += 10
	return rec
}

func r_xT(T ...int) int {
	t := 0
	for _, x := range T {
		t += x
	}
	if len(T) > 1 {
		t += T[1]
	}
	return t
}

func f_xT(T ...int) int { return sum(T...) }

func a_xT(T ...int) []int {
	T = append(T, 7)
	g := func() { T[0]++ }
	g()
	p := &T[0]
	*p += 10
	return T
}

func r_self(self ...int) int {
	t := 0
	for _, x := range self {
		t += x
	}
	if len(self) > 1 {
		t += self[1]
	}
	return t
}

func f_self(self ...int) int { return sum(self...) }

func a_self(self ...int) []int {
	self = append(self, 7)
	g := func() { self[0]++ }
	g()
	p := &self[0]
	*p += 10
	return self
}

func r_result(result ...int) int {
	t := 0
	for _, x := range result {
		t += x
	}
	if len(result) > 1 {
		t += result[1]
	}
	return t
}

func f_result(result ...int) int { return sum(result...) }

func a_result(result ...int) []int {
	result = append(result, 7)
	g := func() { result[0]++ }
	g()
	p := &result[0]
	*p += 10
	return result
}

func r_ch(ch ...int) int {
	t := 0
	for _, x := range ch {
		t += x
	}
	if len(ch) > 1 {
		t += ch[1]
	}
	return t
}

func f_ch(ch ...int) int { return sum(ch...) }

func a_ch(ch ...int) []int {
	ch = append(ch, 7)
	g := func() { ch[0]++ }
	g()
	p := &ch[0]
	*p += 10
	return ch
}

func main() {
	line("abstract", r_abstract(1, 2, 3), f_abstract(1, 2), a_abstract(1), r_abstract(), a_abstract())
	line("as", r_as(1, 2, 3), f_as(1, 2), a_as(1), r_as(), a_as())
	line("base", r_base(1, 2, 3), f_base(1, 2), a_base(1), r_base(), a_base())
	line("bool", r_bool(1, 2, 3), f_bool(1, 2), a_bool(1), r_bool(), a_bool())
	line("byte", r_byte(1, 2, 3), f_byte(1, 2), a_byte(1), r_byte(), a_byte())
	line("catch", r_catch(1, 2, 3), f_catch(1, 2), a_catch(1), r_catch(), a_catch())
	line("char", r_char(1, 2, 3), f_char(1, 2), a_char(1), r_char(), a_char())
	line("checked", r_checked(1, 2, 3), f_checked(1, 2), a_checked(1), r_checked(), a_checked())
	line("class", r_class(1, 2, 3), f_class(1, 2), a_class(1), r_class(), a_class())
	line("decimal", r_decimal(1, 2, 3), f_decimal(1, 2), a_decimal(1), r_decimal(), a_decimal())
	line("delegate", r_delegate(1, 2, 3), f_delegate(1, 2), a_delegate(1), r_delegate(), a_delegate())
	line("do", r_do(1, 2, 3), f_do(1, 2), a_do(1), r_do(), a_do())
	line("double", r_double(1, 2, 3), f_double(1, 2), a_double(1), r_double(), a_double())
	line("enum", r_enum(1, 2, 3), f_enum(1, 2), a_enum(1), r_enum(), a_enum())
	line("event", r_event(1, 2, 3), f_event(1, 2), a_event(1), r_event(), a_event())
	line("explicit", r_explicit(1, 2, 3), f_explicit(1, 2), a_explicit(1), r_explicit(), a_explicit())
	line("extern", r_extern(1, 2, 3), f_extern(1, 2), a_extern(1), r_extern(), a_extern())
	line("false", r_false(1, 2, 3), f_false(1, 2), a_false(1), r_false(), a_false())
	line("finally", r_finally(1, 2, 3), f_finally(1, 2), a_finally(1), r_finally(), a_finally())
	line("fixed", r_fixed(1, 2, 3), f_fixed(1, 2), a_fixed(1), r_fixed(), a_fixed())
	line("float", r_float(1, 2, 3), f_float(1, 2), a_float(1), r_float(), a_float())
	line("foreach", r_foreach(1, 2, 3), f_foreach(1, 2), a_foreach(1), r_foreach(), a_foreach())
	line("implicit", r_implicit(1, 2, 3), f_implicit(1, 2), a_implicit(1), r_implicit(), a_implicit())
	line("in", r_in(1, 2, 3), f_in(1, 2), a_in(1), r_in(), a_in())
	line("int", r_int(1, 2, 3), f_int(1, 2), a_int(1), r_int(), a_int())
	line("internal", r_internal(1, 2, 3), f_internal(1, 2), a_internal(1), r_internal(), a_internal())
	line("is", r_is(1, 2, 3), f_is(1, 2), a_is(1), r_is(), a_is())
	line("lock", r_lock(1, 2, 3), f_lock(1, 2), a_lock(1), r_lock(), a_lock())
	line("long", r_long(1, 2, 3), f_long(1, 2), a_long(1), r_long(), a_long())
	line("namespace", r_namespace(1, 2, 3), f_namespace(1, 2), a_namespace(1), r_namespace(), a_namespace())
	line("new", r_new(1, 2, 3), f_new(1, 2), a_new(1), r_new(), a_new())
	line("null", r_null(1, 2, 3), f_null(1, 2), a_null(1), r_null(), a_null())
	line("object", r_object(1, 2, 3), f_object(1, 2), a_object(1), r_object(), a_object())
	line("operator", r_operator(1, 2, 3), f_operator(1, 2), a_operator(1), r_operator(), a_operator())
	line("out", r_out(1, 2, 3), f_out(1, 2), a_out(1), r_out(), a_out())
	line("override", r_override(1, 2, 3), f_override(1, 2), a_override(1), r_override(), a_override())
	line("params", r_params(1, 2, 3), f_params(1, 2), a_params(1), r_params(), a_params())
	line("private", r_private(1, 2, 3), f_private(1, 2), a_private(1), r_private(), a_private())
	line("protected", r_protected(1, 2, 3), f_protected(1, 2), a_protected(1), r_protected(), a_protected())
	line("public", r_public(1, 2, 3), f_public(1, 2), a_public(1), r_public(), a_public())
	line("readonly", r_readonly(1, 2, 3), f_readonly(1, 2), a_readonly(1), r_readonly(), a_readonly())
	line("ref", r_ref(1, 2, 3), f_ref(1, 2), a_ref(1), r_ref(), a_ref())
	line("sbyte", r_sbyte(1, 2, 3), f_sbyte(1, 2), a_sbyte(1), r_sbyte(), a_sbyte())
	line("sealed", r_sealed(1, 2, 3), f_sealed(1, 2), a_sealed(1), r_sealed(), a_sealed())
	line("short", r_short(1, 2, 3), f_short(1, 2), a_short(1), r_short(), a_short())
	line("sizeof", r_sizeof(1, 2, 3), f_sizeof(1, 2), a_sizeof(1), r_sizeof(), a_sizeof())
	line("stackalloc", r_stackalloc(1, 2, 3), f_stackalloc(1, 2), a_stackalloc(1), r_stackalloc(), a_stackalloc())
	line("static", r_static(1, 2, 3), f_static(1, 2), a_static(1), r_static(), a_static())
	line("string", r_string(1, 2, 3), f_string(1, 2), a_string(1), r_string(), a_string())
	line("this", r_this(1, 2, 3), f_this(1, 2), a_this(1), r_this(), a_this())
	line("throw", r_throw(1, 2, 3), f_throw(1, 2), a_throw(1), r_throw(), a_throw())
	line("true", r_true(1, 2, 3), f_true(1, 2), a_true(1), r_true(), a_true())
	line("try", r_try(1, 2, 3), f_try(1, 2), a_try(1), r_try(), a_try())
	line("typeof", r_typeof(1, 2, 3), f_typeof(1, 2), a_typeof(1), r_typeof(), a_typeof())
	line("uint", r_uint(1, 2, 3), f_uint(1, 2), a_uint(1), r_uint(), a_uint())
	line("ulong", r_ulong(1, 2, 3), f_ulong(1, 2), a_ulong(1), r_ulong(), a_ulong())
	line("unchecked", r_unchecked(1, 2, 3), f_unchecked(1, 2), a_unchecked(1), r_unchecked(), a_unchecked())
	line("unsafe", r_unsafe(1, 2, 3), f_unsafe(1, 2), a_unsafe(1), r_unsafe(), a_unsafe())
	line("ushort", r_ushort(1, 2, 3), f_ushort(1, 2), a_ushort(1), r_ushort(), a_ushort())
	line("using", r_using(1, 2, 3), f_using(1, 2), a_using(1), r_using(), a_using())
	line("virtual", r_virtual(1, 2, 3), f_virtual(1, 2), a_virtual(1), r_virtual(), a_virtual())
	line("void", r_void(1, 2, 3), f_void(1, 2), a_void(1), r_void(), a_void())
	line("volatile", r_volatile(1, 2, 3), f_volatile(1, 2), a_volatile(1), r_volatile(), a_volatile())
	line("while", r_while(1, 2, 3), f_while(1, 2), a_while(1), r_while(), a_while())
	line("value", r_value(1, 2, 3), f_value(1, 2), a_value(1), r_value(), a_value())
	line("dynamic", r_dynamic(1, 2, 3), f_dynamic(1, 2), a_dynamic(1), r_dynamic(), a_dynamic())
	line("async", r_async(1, 2, 3), f_async(1, 2), a_async(1), r_async(), a_async())
	line("await", r_await(1, 2, 3), f_await(1, 2), a_await(1), r_await(), a_await())
	line("nint", r_nint(1, 2, 3), f_nint(1, 2), a_nint(1), r_nint(), a_nint())
	line("nuint", r_nuint(1, 2, 3), f_nuint(1, 2), a_nuint(1), r_nuint(), a_nuint())
	line("args", r_args(1, 2, 3), f_args(1, 2), a_args(1), r_args(), a_args())
	line("get", r_get(1, 2, 3), f_get(1, 2), a_get(1), r_get(), a_get())
	line("set", r_set(1, 2, 3), f_set(1, 2), a_set(1), r_set(), a_set())
	line("add", r_add(1, 2, 3), f_add(1, 2), a_add(1), r_add(), a_add())
	line("remove", r_remove(1, 2, 3), f_remove(1, 2), a_remove(1), r_remove(), a_remove())
	line("where", r_where(1, 2, 3), f_where(1, 2), a_where(1), r_where(), a_where())
	line("yield", r_yield(1, 2, 3), f_yield(1, 2), a_yield(1), r_yield(), a_yield())
	line("record", r_record(1, 2, 3), f_record(1, 2), a_record(1), r_record(), a_record())
	line("file", r_file(1, 2, 3), f_file(1, 2), a_file(1), r_file(), a_file())
	line("required", r_required(1, 2, 3), f_required(1, 2), a_required(1), r_required(), a_required())
	line("scoped", r_scoped(1, 2, 3), f_scoped(1, 2), a_scoped(1), r_scoped(), a_scoped())
	line("global", r_global(1, 2, 3), f_global(1, 2), a_global(1), r_global(), a_global())
	line("partial", r_partial(1, 2, 3), f_partial(1, 2), a_partial(1), r_partial(), a_partial())
	line("nameof", r_nameof(1, 2, 3), f_nameof(1, 2), a_nameof(1), r_nameof(), a_nameof())
	line("when", r_when(1, 2, 3), f_when(1, 2), a_when(1), r_when(), a_when())
	line("and", r_and(1, 2, 3), f_and(1, 2), a_and(1), r_and(), a_and())
	line("or", r_or(1, 2, 3), f_or(1, 2), a_or(1), r_or(), a_or())
	line("not", r_not(1, 2, 3), f_not(1, 2), a_not(1), r_not(), a_not())
	line("with", r_with(1, 2, 3), f_with(1, 2), a_with(1), r_with(), a_with())
	line("init", r_init(1, 2, 3), f_init(1, 2), a_init(1), r_init(), a_init())
	line("managed", r_managed(1, 2, 3), f_managed(1, 2), a_managed(1), r_managed(), a_managed())
	line("unmanaged", r_unmanaged(1, 2, 3), f_unmanaged(1, 2), a_unmanaged(1), r_unmanaged(), a_unmanaged())
	line("field", r_field(1, 2, 3), f_field(1, 2), a_field(1), r_field(), a_field())
	line("notnull", r_notnull(1, 2, 3), f_notnull(1, 2), a_notnull(1), r_notnull(), a_notnull())
	line("slice", r_slice(1, 2, 3), f_slice(1, 2), a_slice(1), r_slice(), a_slice())
	line("array", r_array(1, 2, 3), f_array(1, 2), a_array(1), r_array(), a_array())
	line("channel", r_channel(1, 2, 3), f_channel(1, 2), a_channel(1), r_channel(), a_channel())
	line("builtin", r_builtin(1, 2, 3), f_builtin(1, 2), a_builtin(1), r_builtin(), a_builtin())
	line("main", r_main(1, 2, 3), f_main(1, 2), a_main(1), r_main(), a_main())
	line("nil", r_nil(1, 2, 3), f_nil(1, 2), a_nil(1), r_nil(), a_nil())
	line("len", r_len(1, 2, 3), f_len(1, 2), a_len(1), r_len(), a_len())
	line("append", r_append(1, 2, 3), f_append(1, 2), r_append())
	line("make", r_make(1, 2, 3), f_make(1, 2), a_make(1), r_make(), a_make())
	line("cap", r_cap(1, 2, 3), f_cap(1, 2), a_cap(1), r_cap(), a_cap())
	line("copy", r_copy(1, 2, 3), f_copy(1, 2), a_copy(1), r_copy(), a_copy())
	line("any", r_any(1, 2, 3), f_any(1, 2), a_any(1), r_any(), a_any())
	line("error", r_error(1, 2, 3), f_error(1, 2), a_error(1), r_error(), a_error())
	line("iota", r_iota(1, 2, 3), f_iota(1, 2), a_iota(1), r_iota(), a_iota())
	line("rune", r_rune(1, 2, 3), f_rune(1, 2), a_rune(1), r_rune(), a_rune())
	line("uintptr", r_uintptr(1, 2, 3), f_uintptr(1, 2), a_uintptr(1), r_uintptr(), a_uintptr())
	line("float64", r_float64(1, 2, 3), f_float64(1, 2), a_float64(1), r_float64(), a_float64())
	line("complex128", r_complex128(1, 2, 3), f_complex128(1, 2), a_complex128(1), r_complex128(), a_complex128())
	line("total", r_xtotal(1, 2, 3), f_xtotal(1, 2), a_xtotal(1), r_xtotal(), a_xtotal())
	line("Meta", r_xMeta(1, 2, 3), f_xMeta(1, 2), a_xMeta(1), r_xMeta(), a_xMeta())
	line("sum", r_xsum(1, 2, 3), f_xsum(1, 2), a_xsum(1), r_xsum(), a_xsum())
	line("line", r_xline(1, 2, 3), f_xline(1, 2), a_xline(1), r_xline(), a_xline())
	line("rec", r_xrec(1, 2, 3), f_xrec(1, 2), a_xrec(1), r_xrec(), a_xrec())
	line("T", r_xT(1, 2, 3), f_xT(1, 2), a_xT(1), r_xT(), a_xT())
	line("self", r_self(1, 2, 3), f_self(1, 2), a_self(1), r_self(), a_self())
	line("result", r_result(1, 2, 3), f_result(1, 2), a_result(1), r_result(), a_result())
	line("ch", r_ch(1, 2, 3), f_ch(1, 2), a_ch(1), r_ch(), a_ch())
	w := W{n: 5}
	a1 := w.add(1, 2)
	g1 := w.grow(1, 2)
	n1 := w.n
	a2 := W.add(w, 3)
	g2 := (&w).grow()
	line("method", a1, g1, n1, a2, g2, w.n)
	line("rec", rec(1, 2, 3), rec(), metas(Meta{1}, Meta{2}), blank(1, 2), shadow(4, 5), total)
	line(gen("g", "a", "b"))
}
