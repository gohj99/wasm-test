package base64

import (
	"fmt"
	"strconv"
)

func Encode(str string) string {
	// 获取字符串对应ASCII码对应的8位二进制数
	binList := getStrASCIIto8Byte(str)
	binBytes := divideBytesInto6BitSegments(binList)
	var lastStr string
	for i := range binBytes {
		lastStr += map6BitToBase64(binBytes[i])
	}
	switch len(binList) % 3 {
	case 1:
		lastStr += "=="
	case 2:
		lastStr += "="
	}
	return lastStr
}

func map6BitToBase64(value byte) string {
	const table = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789+/"

	return string(table[value])
}

func divideBytesInto6BitSegments(binList []string) []byte {
	binStr := ""
	for _, b := range binList {
		binStr += b
	}

	integerDivision := len(binStr) / 6
	var binBytes = make([]byte, 0, integerDivision+1)
	for i := range integerDivision {
		t, _ := strconv.ParseUint(binStr[i*6:6+i*6], 2, 6)
		binBytes = append(binBytes, byte(t))
	}

	if len(binStr)%6 != 0 {
		remainder := binStr[integerDivision*6:]
		for range 6 - len(binStr)%6 {
			remainder += "0"
		}
		t, _ := strconv.ParseUint(remainder, 2, 6)
		binBytes = append(binBytes, byte(t))
	}

	return binBytes
}

func getStrASCIIto8Byte(str string) []string {
	byteSlice := []byte(str)
	var binList []string
	for _, b := range byteSlice {
		binList = append(binList, fmt.Sprintf("%08b", b))
	}
	return binList
}
