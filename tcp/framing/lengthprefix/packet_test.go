package lengthprefix

import (
	"bufio"
	"bytes"
	"errors"
	"io"
	"testing"
)

const demoFrame = "V1\x00\x12\x00\x00\x00\x00\x00\x00\x00\x2a\x00\x01h\x00\x01tdata"

func TestPacketWireFormat(t *testing.T) {
	packet := Package{
		Version: [2]byte{'V', '1'}, Length: 18, Timestamp: 42,
		HostnameLength: 1, Hostname: []byte("h"),
		TagLength: 1, Tag: []byte("t"), Msg: []byte("data"),
	}
	var wire bytes.Buffer
	if err := packet.Pack(&wire); err != nil {
		t.Fatal(err)
	}
	if got := wire.String(); got != demoFrame {
		t.Fatalf("encoded packet = %x, want %x", got, demoFrame)
	}
}

func TestUnpackReportsTruncatedHeader(t *testing.T) {
	var packet Package
	if err := packet.Unpack(bytes.NewBufferString("V1\x00")); !errors.Is(err, io.ErrUnexpectedEOF) {
		t.Fatalf("Unpack error = %v, want unexpected EOF", err)
	}
}

func TestScannerSplitsStream(t *testing.T) {
	stream := demoFrame + demoFrame + demoFrame + demoFrame
	scanner := bufio.NewScanner(io.MultiReader(
		bytes.NewBufferString(stream[:3]),
		bytes.NewBufferString(stream[3:10]),
		bytes.NewBufferString(stream[10:]),
	))
	scanner.Split(SplitPacket)
	count := 0
	for scanner.Scan() {
		var packet Package
		if err := packet.Unpack(bytes.NewReader(scanner.Bytes())); err != nil {
			t.Fatal(err)
		}
		if packet.Timestamp != 42 || string(packet.Hostname) != "h" ||
			string(packet.Tag) != "t" || string(packet.Msg) != "data" {
			t.Fatalf("decoded packet = %v", &packet)
		}
		count++
	}
	if err := scanner.Err(); err != nil {
		t.Fatal(err)
	}
	if count != 4 {
		t.Fatalf("decoded %d packets, want 4", count)
	}
}

func TestScannerRejectsTruncatedPacket(t *testing.T) {
	scanner := bufio.NewScanner(bytes.NewBufferString(demoFrame[:len(demoFrame)-1]))
	scanner.Split(SplitPacket)
	if scanner.Scan() || !errors.Is(scanner.Err(), io.ErrUnexpectedEOF) {
		t.Fatalf("Scan error = %v, want unexpected EOF without any packet", scanner.Err())
	}
}
