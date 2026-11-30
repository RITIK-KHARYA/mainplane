package harness

import (
	"bytes"
	"fmt"
	"strings"
	"testing"

	"github.com/mainplane-ai/mainplane/pkg/worker"
)

func TestClipUnderLimits(t *testing.T) {
	b := []byte("a\nb\nc\n")
	kept, cut := clip(b, true)
	if cut != 0 || !bytes.Equal(kept, b) {
		t.Fatalf("cut %d, kept %q", cut, kept)
	}
}

func TestClipKeepsTailAndCounts(t *testing.T) {
	var b strings.Builder
	for i := 0; i < worker.MaxLines+5; i++ {
		if i > 0 {
			b.WriteByte('\n')
		}
		fmt.Fprintf(&b, "line %d", i)
	}
	kept, cut := clip([]byte(b.String()), true)
	if cut != 5 {
		t.Fatalf("cut %d, want 5", cut)
	}
	lines := strings.Split(string(kept), "\n")
	if len(lines) != worker.MaxLines {
		t.Fatalf("kept %d lines, want %d", len(lines), worker.MaxLines)
	}
	if lines[0] != "line 5" || lines[len(lines)-1] != fmt.Sprintf("line %d", worker.MaxLines+4) {
		t.Fatalf("kept %q ... %q, want the tail", lines[0], lines[len(lines)-1])
	}
}

func TestClipKeepsHeadAndCounts(t *testing.T) {
	line := strings.Repeat("x", 99)
	var b strings.Builder
	for i := 0; i < 600; i++ {
		if i > 0 {
			b.WriteByte('\n')
		}
		b.WriteString(line)
	}
	kept, cut := clip([]byte(b.String()), false)
	if cut <= 0 {
		t.Fatalf("cut %d, want over zero", cut)
	}
	if len(kept) > worker.MaxBytes {
		t.Fatalf("kept %d bytes, over MaxBytes %d", len(kept), worker.MaxBytes)
	}
	if !strings.HasPrefix(b.String(), string(kept)) {
		t.Fatal("kept is not the head")
	}
	if want := 600 - (strings.Count(string(kept), "\n") + 1); cut != want {
		t.Fatalf("cut %d, want %d", cut, want)
	}
}

func TestClipSingleLongLine(t *testing.T) {
	b := bytes.Repeat([]byte("x"), worker.MaxBytes+123)
	kept, cut := clip(b, true)
	if cut != 1 {
		t.Fatalf("cut %d, want 1", cut)
	}
	if len(kept) != worker.MaxBytes {
		t.Fatalf("kept %d bytes, want %d", len(kept), worker.MaxBytes)
	}
	if !bytes.Equal(kept, b[len(b)-worker.MaxBytes:]) {
		t.Fatal("kept is not the tail")
	}
}
