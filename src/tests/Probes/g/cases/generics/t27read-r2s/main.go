package main

type Field struct{ Key, Val string }

type anyFieldC[T any] func(string, T) Field

func (f anyFieldC[T]) Any(key string, val any) Field {
	v, _ := val.(T)
	return f(key, v)
}

func Bool(key string, v bool) Field {
	if v {
		return Field{key, "true"}
	}
	return Field{key, "false"}
}

func main() {
	var c interface{ Any(string, any) Field }
	c = anyFieldC[bool](Bool)
	f := c.Any("b", true)
	println(f.Key, f.Val)
}
