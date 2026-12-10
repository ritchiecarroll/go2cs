// Package codec stands in for a module's major 2 (go.yaml.in/yaml/v2): its directory is v2 under codec,
// and its package name is codec, so the two majors share a parent and a package name.
package codec

// Version reports which major answered.
func Version() int {
	return 2
}
