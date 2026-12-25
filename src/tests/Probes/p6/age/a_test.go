package agets

import (
	"os"
	"syscall"
	"testing"

	"github.com/rogpeppe/go-internal/testscript"
)

func run(n string) func() {
	return func() {
		a := append([]string{n}, os.Args[1:]...)
		panic(syscall.Exec(os.Getenv("P6_BINS")+"/"+n, a, os.Environ()))
	}
}

func TestMain(m *testing.M) {
	testscript.Main(m, map[string]func(){"age": run("age"), "age-plugin-test": run("age-plugin-test"),
		"age-keygen": run("age-keygen"), "age-plugin-batchpass": run("age-plugin-batchpass"), "age-plugin-pq": run("age-plugin-pq")})
}

func TestS(t *testing.T) {
	testscript.Run(t, testscript.Params{Dir: os.Getenv("SCRIPTS"), Setup: func(e *testscript.Env) error {
		e.Setenv("P6_BINS", os.Getenv("BINS"))
		e.Setenv("P6_AGE_HOOK", "1")
		e.Setenv("AGE_PQC_WARNINGS", "SILENCE_I_KNOW_ITS_NOT_SAFE")
		return nil
	}})
}
