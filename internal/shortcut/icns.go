package shortcut

import "encoding/binary"

const (
	icnsHeaderLength = 8
	icnsMagic        = "icns"
	icnsPNG256Type   = "ic08"
)

func encodeICNS(png256 []byte) []byte {
	entryLength := icnsHeaderLength + len(png256)
	totalLength := icnsHeaderLength + entryLength
	icns := make([]byte, 0, totalLength)
	icns = append(icns, icnsMagic...)
	icns = binary.BigEndian.AppendUint32(icns, uint32(totalLength))
	icns = append(icns, icnsPNG256Type...)
	icns = binary.BigEndian.AppendUint32(icns, uint32(entryLength))
	return append(icns, png256...)
}
