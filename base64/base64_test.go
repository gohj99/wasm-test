package base64

import (
	"fmt"
	"testing"
)

func TestEncode(t *testing.T) {
	testStr := "hello"
	encodeStr := Encode(testStr)
	fmt.Println(encodeStr)
}

func TestDecode(t *testing.T) {
	testStr := "aGVsbG8="
	decodeStr := Decode(testStr)
	fmt.Println(decodeStr)
}

func TestGetStrASCIIto8Byte(t *testing.T) {
	testStr := "hello"
	binList := getStrASCIIto8Byte(testStr)
	fmt.Println(binList)
}

func TestBase64ToMap6Bit(t *testing.T) {
	test := base64ToMap6Bit("C")
	fmt.Println(test)
}
