// Package pb declares the types forms/plugin re-exports.
package pb

type Response_File struct {
	Name    string
	Content string
}

type Response struct {
	File []*Response_File
}
