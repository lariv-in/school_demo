package lib

import "testing"

func TestStatsZeroValue(t *testing.T) {
	var st Stats
	if st.Users != 0 || st.Students != 0 {
		t.Fatal("expected zero stats")
	}
}
