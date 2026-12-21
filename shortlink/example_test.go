package shortlink_test

import (
	"encoding/hex"
	"fmt"

	"github.com/CodeLineage/tool/shortlink"
)

func Example() {
	// Demo only: generate your own alphabet and key, and keep them private.
	key, _ := hex.DecodeString("8f1d1b2c3a4e5f60718293a4b5c6d7e8f90a1b2c3d4e5f60718293a4b5c6d7e8")
	c := shortlink.MustNew("MaEOTQwuIhd4BbmtYcivKAsJfZV9rjCUPNl12o7LSWX05Rg6DznH8pFGkex3yq", 6, 4, key)
	fmt.Println("Length:", c.Length(), "MaxID:", c.MaxID())

	code, _ := c.Encode(12345)
	id, ok := c.Decode(code)
	fmt.Println(code, id, ok)

	// Tampered or forged codes are rejected.
	_, ok = c.Decode(code[:6] + "aaaa")
	fmt.Println(ok)

	// Output:
	// Length: 10 MaxID: 844596300
	// OMxeAhyhjN 12345 true
	// false
}
