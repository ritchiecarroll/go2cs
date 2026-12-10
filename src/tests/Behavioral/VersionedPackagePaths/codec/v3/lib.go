// Package codec stands in for a module's major 3 (go.yaml.in/yaml/v3): its directory is v3 under codec,
// and its package name is codec, so the two majors share a parent and a package name.
package codec

// Version reports which major answered.
func Version() int {
	return 3
}

// Options is this major's settings.
type Options struct {
	Major int
}

// Config is an exported alias: an importer that names it renders the alias's TARGET, this package's class.
type Config = Options
