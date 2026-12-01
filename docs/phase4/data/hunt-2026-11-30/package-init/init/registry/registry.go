package registry

var drivers = map[string]string{}

func Register(name, v string) { drivers[name] = v }

func Open(name string) string {
	if v, ok := drivers[name]; ok {
		return name + ":" + v
	}
	return name + ":unknown driver"
}
