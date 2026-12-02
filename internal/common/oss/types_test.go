package oss

import "testing"

func TestObjectPrefix(t *testing.T) {
	cases := []struct {
		service string
		want    string
	}{
		{"task", "task/"},
		{"kids", "kids/"},
		{"ADMIN", "admin/"},
		{"", "common/"},
		{"task/../admin", "taskadmin/"},
	}
	for _, c := range cases {
		if got := ObjectPrefix(c.service); got != c.want {
			t.Errorf("ObjectPrefix(%q) = %q, want %q", c.service, got, c.want)
		}
	}
}
