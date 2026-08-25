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

func TestGetStrASCIIto8Byte(t *testing.T) {
	testStr := "hello"
	binList := getStrASCIIto8Byte(testStr)
	fmt.Println(binList)
}
