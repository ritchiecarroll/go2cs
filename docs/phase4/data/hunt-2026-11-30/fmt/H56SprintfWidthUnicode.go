package main

import "fmt"

func main() {
	fmt.Printf("[%5s][%-5s][%5q]\n", "é", "世界", "é")
	fmt.Printf("[%3c][%-3c]\n", 'é', '世')
	fmt.Printf("[%.1s][%.3q]\n", "世界", "héllo")
	fmt.Printf("[%6.2v][%v]\n", 3.14159, []float32{0.1, 0.25})
	fmt.Printf("[%x][% X][%#v]\n", "é", "é", "é\xff")
	fmt.Printf("[%08b][%o][%#b]\n", -5, -8, 5)
	fmt.Printf("[%v][%d][%s]\n", []byte{}, []byte("A"), []byte(nil))
}
