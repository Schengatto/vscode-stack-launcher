package shortcut

import (
	"bytes"
	"encoding/binary"
	"testing"
)

func TestEncodeICNSWrapsThePNGInOneIc08Entry(t *testing.T) {
	png := []byte("\x89PNG fake payload")
	icns := encodeICNS(png)
	if got, want := len(icns), 16+len(png); got != want {
		t.Fatalf("length = %d, want %d", got, want)
	}
	if got := string(icns[0:4]); got != "icns" {
		t.Errorf("magic = %q, want %q", got, "icns")
	}
	if got := binary.BigEndian.Uint32(icns[4:8]); got != uint32(len(icns)) {
		t.Errorf("total length = %d, want %d", got, len(icns))
	}
	if got := string(icns[8:12]); got != "ic08" {
		t.Errorf("entry type = %q, want %q", got, "ic08")
	}
	if got := binary.BigEndian.Uint32(icns[12:16]); got != uint32(8+len(png)) {
		t.Errorf("entry length = %d, want %d", got, 8+len(png))
	}
	if !bytes.Equal(icns[16:], png) {
		t.Errorf("payload = %q, want %q", icns[16:], png)
	}
}
