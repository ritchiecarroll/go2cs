// Package registry is a reduced database/sql: drivers register by name, Open looks one up.
package registry

var drivers = map[string]string{}

// Register records a driver.
func Register(name, status string) { drivers[name] = status }

// Open reports the named driver's status, or "unknown driver".
func Open(name string) string {
	if s, ok := drivers[name]; ok {
		return name + ":" + s
	}
	return name + ":unknown driver"
}
