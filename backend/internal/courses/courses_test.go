package courses

import "testing"

func TestList(t *testing.T) {
	list := List()
	if len(list) == 0 {
		t.Fatal("expected at least one course")
	}
	for _, c := range list {
		if c.Name == "" || c.Weeks <= 0 {
			t.Errorf("invalid course: %+v", c)
		}
	}
}
