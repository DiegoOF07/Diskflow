package model

import "testing"

func TestKindString(t *testing.T) {
	tests := []struct {
		kind Kind
		want string
	}{
		{KindFile, "file"},
		{KindDir, "dir"},
		{KindLink, "link"},
		{KindOther, "other"},
		{Kind(99), "other"},
	}
	for _, tt := range tests {
		if got := tt.kind.String(); got != tt.want {
			t.Errorf("Kind(%d).String() = %q, want %q", tt.kind, got, tt.want)
		}
	}
}

func TestParseKindRoundTrips(t *testing.T) {
	for _, k := range []Kind{KindFile, KindDir, KindLink, KindOther} {
		if got := ParseKind(k.String()); got != k {
			t.Errorf("ParseKind(%q) = %v, want %v", k.String(), got, k)
		}
	}
	if got := ParseKind("bogus"); got != KindOther {
		t.Errorf("ParseKind(bogus) = %v, want KindOther", got)
	}
}
