package shortid_test

import (
	"fmt"

	"github.com/CodeLineage/tool/shortid"
)

func Example() {
	c := shortid.MustNew("MaEOTQwuIhd4BbmtYcivKAsJfZV9rjCUPNl12o7LSWX05Rg6DznH8pFGkex3yq", 5)
	fmt.Println("MaxID:", c.MaxID())

	for _, id := range []uint64{1, 2, 3, 100, 12345, 1000000} {
		s, _ := c.Encode(id)
		got, ok := c.Decode(s)
		fmt.Println(id, s, got, ok)
	}

	_, err := c.Encode(c.MaxID() + 1)
	fmt.Println(err)

	// Output:
	// MaxID: 13845840
	// 1 KeILo 1 true
	// 2 YJWAH 2 true
	// 3 foMyt 3 true
	// 100 ZWX1M 100 true
	// 12345 OMxeA 12345 true
	// 1000000 Ytipy 1000000 true
	// shortid: id exceeds max encodable value
}
