package main

import (
	"fmt"
	"os"

	lua "github.com/yuin/gopher-lua"
)

func main() {
	run := func(dir string, files ...string) {
		if err := os.Chdir(dir); err != nil {
			panic(err)
		}
		for _, f := range files {
			L := lua.NewState(lua.Options{RegistrySize: 1024 * 20, CallStackSize: 1024, IncludeGoStackTrace: false})
			err := L.DoFile(f)
			fmt.Println("==", f, err)
			L.Close()
		}
	}
	root := os.Getenv("LUAT")
	run(root+"/g", "base.lua", "coroutine.lua", "db.lua", "issues.lua", "os.lua", "table.lua", "vm.lua", "math.lua", "strings.lua", "goto.lua")
	run(root+"/l", "attrib.lua", "calls.lua", "closure.lua", "constructs.lua", "events.lua", "literals.lua", "locals.lua", "math.lua", "sort.lua", "strings.lua", "vararg.lua", "pm.lua", "files.lua")
}
