package p2p

import (
	"testing"
	"time"
)

func TestExperimentalDialHistoryExpiration(t *testing.T) {
	cases := []struct {
		value string
		want  time.Duration
		fail  bool
	}{
		{value: "", want: 0},
		{value: "0", want: 0},
		{value: "200", want: 200 * time.Millisecond},
		{value: "-1", fail: true},
		{value: "abc", fail: true},
		{value: "60001", fail: true},
	}
	for _, tc := range cases {
		t.Setenv(dialHistoryExpirationEnv, tc.value)
		got, err := experimentalDialHistoryExpiration()
		if tc.fail {
			if err == nil {
				t.Fatalf("value %q: expected error", tc.value)
			}
			continue
		}
		if err != nil || got != tc.want {
			t.Fatalf("value %q: got %v, %v; want %v, nil", tc.value, got, err, tc.want)
		}
	}
}

func TestDialConfigDialHistoryExpiration(t *testing.T) {
	t.Setenv(dialHistoryExpirationEnv, "")
	if got := (dialConfig{}).withDefaults().dialHistoryExpiration; got != dialHistoryExpiration {
		t.Fatalf("default dial history: got %v, want %v", got, dialHistoryExpiration)
	}
	t.Setenv(dialHistoryExpirationEnv, "200")
	if got := (dialConfig{}).withDefaults().dialHistoryExpiration; got != 200*time.Millisecond {
		t.Fatalf("overridden dial history: got %v, want 200ms", got)
	}
}
