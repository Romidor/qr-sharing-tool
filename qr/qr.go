package qr

import (
	"fmt"
	"github.com/skip2/go-qrcode"
	"strings"
)

func PrintAsQRCode(text string) {
	code, err := qrcode.New(text, qrcode.Low)
	if err != nil {
		fmt.Println("failed to init QR code:", err)
		return
	}
	bitmap := code.Bitmap()
	sb := strings.Builder{}
	sb.Grow(len(bitmap) * len(bitmap[0]))

	for i := 1; i < len(bitmap); i = i + 2 {
		for j := 1; j < len(bitmap); j += 2 {
			r := mapBoolBitsToRune(
				bitmap[i-1][j-1],
				bitmap[i-1][j],
				bitmap[i][j-1],
				bitmap[i][j],
			)
			sb.WriteRune(r)
		}
		sb.WriteString("\n")
	}
	fmt.Println(sb.String())
}

// 0 1
// 2 3
var bitMapping = map[byte]rune{
	0b1111: ' ',

	0b0111: '▘',
	0b1011: '▝',
	0b1101: '▖',
	0b1110: '▗',

	0b0101: '▌',
	0b1010: '▐',

	0b0011: '▀',
	0b1100: '▄',

	0b0110: '▚',
	0b1001: '▞',

	0b1000: '▟',
	0b0100: '▙',
	0b0010: '▜',
	0b0001: '▛',

	0b0000: '█',
}

func mapBoolBitsToRune(a, b, c, d bool) rune {
	var mask byte
	mask += boolToByte(a) * (1 << 3)
	mask += boolToByte(b) * (1 << 2)
	mask += boolToByte(c) * (1 << 1)
	mask += boolToByte(d) * (1 << 0)
	return bitMapping[mask]
}

func boolToByte(b bool) byte {
	if b {
		return 1
	} else {
		return 0
	}
}
