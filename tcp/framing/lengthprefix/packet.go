// Package lengthprefix demonstrates binary frames with a payload length in the header.
package lengthprefix

import (
	"encoding/binary"
	"fmt"
	"io"
	"math"
)

const (
	headerSize  = 4  // two version bytes and a big-endian int16 length
	minBodySize = 12 // timestamp and two int16 field lengths
)

// Package is a V1 frame. Length counts bytes after the four-byte header.
type Package struct {
	Version        [2]byte
	Length         int16
	Timestamp      int64
	HostnameLength int16
	Hostname       []byte
	TagLength      int16
	Tag            []byte
	Msg            []byte
}

func (p *Package) Pack(w io.Writer) error {
	bodySize := minBodySize + len(p.Hostname) + len(p.Tag) + len(p.Msg)
	if bodySize > math.MaxInt16 || int(p.Length) != bodySize ||
		int(p.HostnameLength) != len(p.Hostname) || int(p.TagLength) != len(p.Tag) {
		return fmt.Errorf("inconsistent packet lengths")
	}
	for _, field := range []any{p.Version, p.Length, p.Timestamp, p.HostnameLength, p.Hostname, p.TagLength, p.Tag, p.Msg} {
		if err := binary.Write(w, binary.BigEndian, field); err != nil {
			return err
		}
	}
	return nil
}

func (p *Package) Unpack(r io.Reader) error {
	var header [headerSize]byte
	if _, err := io.ReadFull(r, header[:]); err != nil {
		return err
	}
	bodySize, err := readBodySize(header[:])
	if err != nil {
		return err
	}

	body := make([]byte, bodySize)
	if _, err := io.ReadFull(r, body); err != nil {
		return err
	}
	hostnameLength := int(binary.BigEndian.Uint16(body[8:10]))
	tagLengthOffset := 10 + hostnameLength
	if tagLengthOffset+2 > len(body) {
		return fmt.Errorf("invalid hostname length %d", hostnameLength)
	}
	tagLength := int(binary.BigEndian.Uint16(body[tagLengthOffset : tagLengthOffset+2]))
	tagStart := tagLengthOffset + 2
	messageStart := tagStart + tagLength
	if messageStart > len(body) {
		return fmt.Errorf("invalid tag length %d", tagLength)
	}
	*p = Package{
		Version:        [2]byte(header[:2]),
		Length:         int16(bodySize),
		Timestamp:      int64(binary.BigEndian.Uint64(body[:8])),
		HostnameLength: int16(hostnameLength),
		Hostname:       body[10:tagLengthOffset:tagLengthOffset],
		TagLength:      int16(tagLength),
		Tag:            body[tagStart:messageStart:messageStart],
		Msg:            body[messageStart:],
	}
	return nil
}

func (p *Package) String() string {
	return fmt.Sprintf("version:%s length:%d timestamp:%d hostname:%s tag:%s msg:%s",
		p.Version, p.Length, p.Timestamp, p.Hostname, p.Tag, p.Msg)
}

func readBodySize(header []byte) (int, error) {
	size := int(int16(binary.BigEndian.Uint16(header[2:4])))
	if header[0] != 'V' || size < minBodySize {
		return 0, fmt.Errorf("invalid packet header %x", header)
	}
	return size, nil
}
