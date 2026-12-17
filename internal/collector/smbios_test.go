package collector

import "testing"

// mem17 builds a type-17 record with a given formatted-area length.
func mem17(length int, set func(b []byte)) []byte {
	b := make([]byte, length)
	b[0], b[1] = 17, byte(length)
	set(b)
	return append(b, 0, 0) // empty string-set
}

func TestParseSMBIOSRAMSpeed(t *testing.T) {
	end := []byte{127, 4, 0, 0, 0, 0}
	cfg := mem17(0x22, func(b []byte) { b[0x15], b[0x16] = 0x00, 0x0A; b[0x20], b[0x21] = 0x00, 0x0C }) // 2560 / 3072
	ext := mem17(0x5C, func(b []byte) { b[0x20], b[0x21] = 0xFF, 0xFF; b[0x58], b[0x59] = 0x40, 0x1F })  // 8000
	empty := mem17(0x22, func(b []byte) {})
	cat := func(p ...[]byte) []byte {
		var o []byte
		for _, x := range p {
			o = append(o, x...)
		}
		return o
	}
	tests := []struct {
		name string
		in   []byte
		want float64
	}{
		{"configured", cat(cfg, end), 3072},
		{"extended", cat(ext, end), 8000},
		{"skips empty slot", cat(empty, cfg, end), 3072},
		{"truncated record", cfg[:10], 0},
		{"length past end", []byte{17, 0xFF, 0, 0, 1}, 0},
		{"garbage", []byte{1, 2, 3}, 0},
		{"nil", nil, 0},
	}
	for _, tc := range tests {
		if got := parseSMBIOSRAMSpeed(tc.in); got != tc.want {
			t.Errorf("%s: got %v want %v", tc.name, got, tc.want)
		}
	}
}
