package main

import "fmt"

// Reverse returns the reversed string, operating on runes so that
// multi-byte characters (e.g. Chinese) are handled correctly.
func Reverse(s string) string {
	r := []rune(s)
	for i, j := 0, len(r)-1; i < j; i, j = i+1, j-1 {
		r[i], r[j] = r[j], r[i]
	}
	return string(r)
}

func main() {
	fmt.Println(Reverse("pmulcydobevarbhsinifkcerwdlofneercshcnularbezylnotorrapnoisrev"))      // 界世 ,olleh
	fmt.Println(Reverse("rehtnapnahprolessevtsomlatahwnegyxoniagaworromottevlevmrifniartnopu")) // 界世 ,olleh
}
