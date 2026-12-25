package main

import "fmt"

const pkgMode = "fast"
const typed string = "fast"

type mode string

const m1 mode = "fast"

var n = 1

func sw(k int) string {
	const local = "fast"
	switch k {
	case 0:
		switch pkgMode {
		case "fast":
			return "ok0"
		}
	case 1:
		switch local {
		case "slow":
			return "bad"
		case "fast":
			return "ok1"
		}
	case 2:
		switch typed {
		case "fast":
			return "ok2"
		}
	case 3:
		switch m1 {
		case "fast":
			return "ok3"
		}
	case 4:
		switch ("fast") {
		case "fast":
			return "ok4"
		}
	case 5:
		switch ("fa" + "st") {
		case "fast":
			return "ok5"
		}
	case 6:
		switch "fa" + local {
		case "fafast":
			return "ok6"
		}
	case 7:
		switch "xfast"[n:] {
		case "slow", "fast":
			return "ok7"
		default:
			return "default"
		}
	case 8:
		switch x := "fast"; "fa" + x[2:] {
		case "fast":
			fallthrough
		case "other":
			return "ok8"
		}
	case 9:
		switch "fast" {
		case "xfast"[n:]:
			return "ok9"
		}
	case 10:
		switch "fast" {
		case pkgMode:
			return "ok10"
		}
	case 11:
		s := "fast"
		switch "fast" {
		case "slow", s:
			return "ok11"
		}
	case 12:
		var a any = "fast"
		switch a {
		case "slow"[n:], "xfast"[n:]:
			return "ok12"
		}
	case 13:
		switch any("fast") {
		case "fast":
			return "ok13"
		}
	case 14:
		switch mode("fast") {
		case "fast":
			return "ok14"
		}
	case 15:
		switch "fast" {
		case "f":
			fallthrough
		case "g":
			return "bad"
		case "fast":
			fallthrough
		default:
			return "ok15"
		}
	case 16:
		var a any = "fast"
		s := "fast"
		switch any(s) {
		case a:
			return "ok16"
		}
	case 17:
		switch "xxfast"[n:][n:] {
		case "fast":
			return "ok17"
		}
	case 18:
		switch ("x" + "fast")[n:] {
		case "fast":
			return "ok18"
		}
	case 19:
		switch "fast" {
		}
		switch "fast" {
		default:
			return "ok19"
		}
	case 20:
		switch string("fast") {
		case "fast":
			return "ok20"
		}
	case 21:
		switch "fast"[0] {
		case 'f':
			return "ok21"
		}
	case 22:
		switch len("fast") {
		case 4:
			return "ok22"
		}
	case 23:
		switch `raw
line` {
		case "raw\nline":
			return "ok23"
		}
	case 24:
		switch "\xff\x00" {
		case "\xff\x00":
			return "ok24"
		}
	case 25:
		switch "\xffa"[0:] {
		case "\xffa":
			return "ok25"
		}
	case 26:
		for {
			switch "fast" {
			case "fast":
				break
			}
			return "ok26"
		}
	case 27:
		if pkgMode == "fast" && local == "fast" && "fast" == typed && "fa"+"st" == "fast" && ("fast") == "fast" {
			return "ok27"
		}
	case 28:
		if pkgMode[1:] == "ast" && local[n:] == "ast" && "fast"[1:] == local[1:] && "ab" < "ac" && !("b" < "a") {
			return "ok28"
		}
	}
	return "MISS"
}

func main() {
	for k := 0; k <= 28; k++ {
		fmt.Println(k, sw(k))
	}
}
