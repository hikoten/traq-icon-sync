package main

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"log"
)

func main() {
	s := "hikoten"
	cryptedS := sha256.Sum256([]byte(s))

	res := hex.EncodeToString(cryptedS[:])

	fmt.Println(res)
	mainColor := takeSuffix6(res)
	subColor := takePrefix6(res)

	freq := make([]int, 16)
	for _, c := range res {
		if c >= '0' && c <= '9' {
			freq[c-'0']++
		} else {
			freq[c-'a'+10]++
		}
	}

	fmt.Println(mainColor)
	fmt.Println(subColor)
	fmt.Println(freq)

	dc := drawIcon(freq, mainColor, subColor)
	if err := dc.SavePNG("icon.png"); err != nil {
		log.Fatal(err)
	}
}

func takePrefix6(s string) string {
	r := []rune(s)
	if len(r) < 6 {
		return s
	}
	return string(r[:6])
}

func takeSuffix6(s string) string {
	r := []rune(s)
	if len(r) <= 6 {
		return s
	}
	return string(r[len(r)-6:])
}
