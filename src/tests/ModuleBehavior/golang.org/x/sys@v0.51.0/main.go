// A program over the structs of golang.org/x/sys that hold arrays. go2cs holds those arrays inline, and a program that
// takes the module as a NuGet package learns it from the package (J684).
package main

func main() {
	structs()
	held()
}
