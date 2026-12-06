package xbools_test

import (
	"fmt"

	"github.com/DaanV2/mechanus/server/pkg/extensions/xbools"
)

func ExampleAnd() {
	result1 := xbools.And(true, true, true)
	result2 := xbools.And(true, false, true)
	result3 := xbools.And(true, true)

	fmt.Println(result1)
	fmt.Println(result2)
	fmt.Println(result3)
	// Output:
	// true
	// false
	// true
}

func ExampleAnd_empty() {
	// Empty input returns true
	result := xbools.And()
	fmt.Println(result)
	// Output: true
}

func ExampleOr() {
	result1 := xbools.Or(false, false, false)
	result2 := xbools.Or(false, true, false)
	result3 := xbools.Or(true, false)

	fmt.Println(result1)
	fmt.Println(result2)
	fmt.Println(result3)
	// Output:
	// false
	// true
	// true
}

func ExampleOr_empty() {
	// Empty input returns false
	result := xbools.Or()
	fmt.Println(result)
	// Output: false
}
