package mail

import (
	"reflect"
	"testing"
)

func TestSplitEmails(t *testing.T) {
	got := SplitEmails(" a@b.com , ,c@d.com ")
	want := []string{"a@b.com", "c@d.com"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v want %v", got, want)
	}
}

func TestBuildRecipients(t *testing.T) {
	got := BuildRecipients([]string{"a@b.com"})
	if len(got) != 1 {
		t.Fatalf("expected 1 recipient")
	}
	rec, ok := got[0]["emailAddress"].(map[string]string)
	if !ok || rec["address"] != "a@b.com" {
		t.Fatalf("unexpected recipient: %#v", got[0])
	}
}
