package lengthprefix

import "io"

// SplitPacket is a bufio.SplitFunc that waits for one complete frame.
func SplitPacket(data []byte, atEOF bool) (advance int, token []byte, err error) {
	if len(data) == 0 && atEOF {
		return 0, nil, nil
	}
	if len(data) >= headerSize {
		bodySize, err := readBodySize(data[:headerSize])
		if err != nil {
			return 0, nil, err
		}
		frameSize := headerSize + bodySize
		if len(data) >= frameSize {
			return frameSize, data[:frameSize], nil
		}
	}
	if atEOF {
		return 0, nil, io.ErrUnexpectedEOF
	}
	return 0, nil, nil
}
