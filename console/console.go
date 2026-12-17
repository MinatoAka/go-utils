package console

import (
	"os"
	"time"
	"unicode"
	"unicode/utf8"
)

// typewrite mencetak teks per karakter ke stdout dengan efek mengetik.
// Spasi dicetak lebih cepat (speed/2). Buffer byte dipakai ulang antar
// karakter agar tidak ada alokasi per karakter seperti fmt.Printf("%c").
// Mengembalikan true bila teks berisi minimal satu karakter dan terakhir
// adalah '\n', false bila teks kosong atau tidak berakhir '\n'.
func typewrite(text string, speed time.Duration) (wroteAny, lastIsNewline bool) {
	var buf [utf8.UTFMax]byte
	for len(text) > 0 {
		r, size := utf8.DecodeRuneInString(text)
		n := utf8.EncodeRune(buf[:], r)
		_, _ = os.Stdout.Write(buf[:n])
		wroteAny = true
		lastIsNewline = r == '\n'
		text = text[size:]
		if len(text) == 0 {
			break
		}
		if unicode.IsSpace(r) {
			time.Sleep(speed / 2)
		} else {
			time.Sleep(speed)
		}
	}
	return wroteAny, lastIsNewline
}

// FmtTypeWriter mencetak teks dengan efek mengetik per karakter.
// Spasi dicetak lebih cepat (speed / 2) agar terlihat lebih alami.
// Secara otomatis menambahkan newline di akhir jika teks belum memilikinya.
func FmtTypeWriter(text string, speed time.Duration) {
	wroteAny, lastIsNewline := typewrite(text, speed)
	if !wroteAny || !lastIsNewline {
		_, _ = os.Stdout.WriteString("\n")
	}
}

// FmtLogWriter mencetak teks dengan efek mengetik, diawali dengan timestamp.
// Format timestamp: "2006/01/02 15:04:05 "
// Delegasi ke FmtTypeWriter agar perilaku identik (konkat- prefix+text lalu newline).
func FmtLogWriter(text string, speed time.Duration) {
	prefix := time.Now().Format("2006/01/02 15:04:05 ")
	FmtTypeWriter(prefix+text, speed)
}
