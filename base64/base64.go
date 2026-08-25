package base64

import (
	"fmt"
	"strconv"
	"strings"
)

const table = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789+/"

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

func Decode(str string) string {
	equalsCount := 0
	var binStr string
	for _, b := range str {
		if string(b) != "=" {
			byte6Bit := base64ToMap6Bit(string(b))
			rawStr := strconv.FormatUint(uint64(byte6Bit), 2)
			if len(rawStr) < 6 {
				rawStr = strings.Repeat("0", 6-len(rawStr)) + rawStr
			}
			binStr += rawStr
		} else {
			equalsCount += 1
		}
	}

	var binList = make([]string, 0, len(binStr)/8+1)
	for i := range len(binStr) / 8 {
		binList = append(binList, binStr[i*8:(i+1)*8])
	}

	/*if len(binStr)%8 != 0 {
		addStr := binStr[len(binStr)-len(binStr)%8:] + strings.Repeat("0", 8-len(binStr)%8)
		binList = append(binList, addStr)
	}*/

	/*switch equalsCount {
	case 2:
		switch len(binList) % 3 {
		case 0:
			binList = append(binList, "0000000", "0000000")
		case 1:
			binList = append(binList, "0000000")
		}
	case 1:
		if len(binList)%3 == 0 {
			binList = append(binList, "0000000")
		}
	}*/

	/*switch len(binList) % 4 {
	case 1:
		return "error: invalid base64 string"
	case 2:
		binList = append(binList[:len(binList)-2], binList[len(binList)-1][:4])
	case 3:
		binList = append(binList[:len(binList)-2], binList[len(binList)-1][:6])
	}*/

	var lastStr string
	for _, c := range binList {
		val, _ := strconv.ParseUint(c, 2, 8)
		lastStr += string(byte(val))
	}

	return lastStr
}

func base64ToMap6Bit(value string) byte {
	for i, b := range table {
		if value == string(b) {
			return byte(i)
		}
	}
	return 0
}

func map6BitToBase64(value byte) string {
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
		t, _ := strconv.ParseUint(binStr[i*6:(1+i)*6], 2, 6)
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
