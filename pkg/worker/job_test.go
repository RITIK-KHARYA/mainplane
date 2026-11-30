package worker

import (
	"fmt"
	"strings"
	"testing"
)

func TestJobTailUnderLimit(t *testing.T) {
	var j jobTail
	in := []byte("a\nb\nc\n")
	j.add(in)
	if j.cut != 0 {
		t.Fatalf("cut %d, want 0", j.cut)
	}
	if string(j.b) != string(in) {
		t.Fatalf("body %q, want %q", j.b, in)
	}
}

func TestJobTailCountsDroppedLines(t *testing.T) {
	const n = 20000
	var whole strings.Builder
	for i := 0; i < n; i++ {
		fmt.Fprintf(&whole, "line %06d\n", i)
	}
	src := []byte(whole.String())
	var j jobTail
	for len(src) > 0 {
		step := 97
		if step > len(src) {
			step = len(src)
		}
		j.add(src[:step])
		src = src[step:]
	}
	kept := strings.Count(string(j.b), "\n")
	if j.cut+kept != n {
		t.Fatalf("cut %d + kept %d = %d, want %d", j.cut, kept, j.cut+kept, n)
	}
	if j.cut == 0 {
		t.Fatal("nothing was dropped")
	}
	if len(j.b) > 2*MaxBytes {
		t.Fatalf("body %d bytes, over twice MaxBytes %d", len(j.b), 2*MaxBytes)
	}
	if !strings.HasSuffix(whole.String(), string(j.b)) {
		t.Fatal("kept is not the tail of the log")
	}
}

func TestJobTailCountsSplitLine(t *testing.T) {
	big := strings.Repeat("x", 3*MaxBytes)
	var j jobTail
	j.add([]byte(big))
	if j.cut != 1 {
		t.Fatalf("cut %d, want 1", j.cut)
	}
	if len(j.b) != MaxBytes {
		t.Fatalf("body %d bytes, want %d", len(j.b), MaxBytes)
	}
	if string(j.b) != big[len(big)-MaxBytes:] {
		t.Fatal("body is not the tail")
	}
	if !j.mid {
		t.Fatal("tail should start inside a counted line")
	}
}
