package margin

import "testing"

func TestMarginWriterMultipleWrites(t *testing.T) {
	f := NewWriter(10, 2, nil)
	if _, err := f.Write([]byte("foo")); err != nil {
		t.Fatal(err)
	}
	if _, err := f.Write([]byte("bar")); err != nil {
		t.Fatal(err)
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}
	if got := f.String(); got != "  foobar  " {
		t.Fatalf("got %q, want %q", got, "  foobar  ")
	}
}
