package models

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestStateRoundTrip(t *testing.T) {
	for _, state := range []string{"PENDING", "COMPLETED"} {
		var b Basket
		if err := json.Unmarshal([]byte(`{"state":"`+state+`","data":"[]"}`), &b); err != nil {
			t.Fatal(err)
		}
		if b.State != (state == "COMPLETED") || b.Data != "[]" {
			t.Fatal("state or data lost")
		}
		b.UserID = 17
		body, err := json.Marshal(b)
		if err != nil || !strings.Contains(string(body), `"state":"`+state+`"`) || strings.Contains(string(body), "user_id") {
			t.Fatal("unexpected response", string(body))
		}
	}
}

func TestUnknownState(t *testing.T) {
	var b Basket
	if json.Unmarshal([]byte(`{"state":"SHIPPED"}`), &b) == nil {
		t.Fatal("expected invalid state")
	}
}
