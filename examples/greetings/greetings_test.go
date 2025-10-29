package greetings

import (
	"regexp"
	"testing"
)

func TestHi(t *testing.T) {
	name := "TestUser"
	want := regexp.MustCompile(`\b` + name + `\b`)
	msg, err := Hi(name)

	if !want.MatchString(msg) || err != nil {
		t.Errorf(`Hi(%q) = %q, %v, want match for %q, nil`, name, msg, err, want)
	}
}

func TestHiEmpty(t *testing.T) {
	msg, err := Hi("")
	if msg != "" || err == nil {
		t.Errorf(`Hi("") = %q, %v, want "", error`, msg, err)
	}
}

func TestListHis(t *testing.T) {
	names := []string{"Alice", "Bob", "Charlie"}
	_, err := ListHis(names)
	if err != nil {
		t.Errorf("ListHis(%q) returned error: %v", names, err)
	}
}

func TestListHisEmpty(t *testing.T) {
	names := []string{}
	messages, err := ListHis(names)
	if messages != nil || err == nil {
		t.Errorf("ListHis(%q) = %v, %v; want nil, error", names, messages, err)
	}
}
