package main

import "fmt"

const (
	uInt   = 5
	uFloat = 2.5
	uRune  = 'r'
	uStr   = "s"
	uCplx  = 2i
	uBool  = true
)

func key(m map[any]int) string {
	for k := range m {
		return fmt.Sprintf("%T=%v", k, k)
	}
	return "none"
}

func main() {
	n := make([]map[string]map[any]int, 40)
	for i := range n {
		n[i] = map[string]map[any]int{"a": {}}
	}
	n[0]["a"][-uInt] = 1
	n[1]["a"][+3] = 1
	n[2]["a"][^5] = 1
	n[3]["a"][(5)] = 1
	n[4]["a"][uRune+1] = 1
	n[5]["a"]['a'+1] = 1
	n[6]["a"][uInt == 5] = 1
	n[7]["a"][!uBool] = 1
	n[8]["a"][1<<uInt] = 1
	n[9]["a"][uFloat/2] = 1
	n[10]["a"][10/4.0] = 1
	n[11]["a"][3-1.0] = 1
	n[12]["a"][uCplx] = 1
	n[13]["a"][1i*2] = 1
	n[14]["a"][uStr+"x"] = 1
	n[15]["a"][`raw`] = 1
	n[16]["a"][len("abc")] = 1
	n[17]["a"][0x10] = 1
	n[18]["a"][1e3] = 1
	n[19]["a"][-(2)] = 1
	n[20]["a"][(uInt + 1)] = 1
	n[21]["a"]["a" < "b"] = 1
	n[22]["a"]['\n'] = 1
	n[23]["a"][-uRune] = 1
	n[24]["a"][+uRune] = 1
	n[25]["a"][1<<40] = 1
	n[26]["a"][-uFloat] = 1
	n[27]["a"][uInt*1.0] = 1
	n[28]["a"][(-5)] = 1
	n[29]["a"][+uInt] = 1
	n[30]["a"][^uInt] = 1
	n[31]["a"][1/2.0] = 1
	n[32]["a"][3/2] = 1
	n[33]["a"][nil] = 1
	n[34]["a"][int64(3)] = 1
	n[35]["a"][float32(1.5)] = 1
	n[36]["a"]['a'*1.0] = 1
	n[37]["a"][-1.5] = 1
	n[38]["a"][+1.5] = 1
	n[39]["a"][uRune] = 1
	for i := range n {
		fmt.Println(i, key(n[i]["a"]))
	}
}
