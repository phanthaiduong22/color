package color

import (
	"bytes"
	"testing"
)

func TestTerminalWriteCounts(t *testing.T) {
	oldOutput, oldEnable, oldLevel := output, Enable, colorLevel
	defer func() { output, Enable, colorLevel = oldOutput, oldEnable, oldLevel }()
	var buf bytes.Buffer
	output, Enable, colorLevel = &buf, true, Level16
	n, err := Set(FgRed)
	if err != nil || n == 0 || n != buf.Len() {
		t.Fatalf("Set returned %d, %v for %d bytes", n, err, buf.Len())
	}
	buf.Reset()
	n, err = Reset()
	if err != nil || n == 0 || n != buf.Len() {
		t.Fatalf("Reset returned %d, %v for %d bytes", n, err, buf.Len())
	}
}
