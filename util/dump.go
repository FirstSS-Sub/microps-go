package util

import (
	"fmt"
	"os"
	"strings"
)

// hexdumpEnabled は起動時に1度だけ決まる。C版は-DHEXDUMPでダンプ処理を
// コンパイルに含めるかどうかを切り替えるが、Goにコンパイル時マクロは無いので、
// 代わりに環境変数HEXDUMPで実行時に切り替える。
var hexdumpEnabled = os.Getenv("HEXDUMP") != ""

// Debugdump はdataを16進数とASCIIの表として標準エラー出力へ書く。
// 並べ方はC版のhexdump()と同じにしてあるので、両版のダンプを1行ずつ
// 突き合わせられる。
func Debugdump(data []byte) {
	if !hexdumpEnabled {
		return
	}
	var b strings.Builder
	border := "+------+-------------------------------------------------+------------------+\n"
	b.WriteString(border)
	for offset := 0; offset < len(data); offset += 16 {
		fmt.Fprintf(&b, "| %04x | ", offset)
		for i := 0; i < 16; i++ {
			if offset+i < len(data) {
				fmt.Fprintf(&b, "%02x ", data[offset+i])
			} else {
				b.WriteString(" ")
			}
		}
		b.WriteString("| ")
		for i := 0; i < 16; i++ {
			if offset+i < len(data) {
				c := data[offset+i]
				if c >= 0x20 && c <= 0x7e {
					b.WriteByte(c)
				} else {
					b.WriteByte('.')
				}
			} else {
				b.WriteByte(' ')
			}
		}
		b.WriteString(" |\n")
	}
	b.WriteString(border)
	mu.Lock()
	defer mu.Unlock()
	fmt.Fprint(os.Stderr, b.String())
}
