package radix

import "testing"

func TestWalkDeleteRegression(t *testing.T) {
	r := New()
	for _, key := range []string{"init0/0", "init0/1", "init0/2", "init1/0", "init1/1", "init2"} {
		r.Insert(key, nil)
	}

	r.WalkPrefix("init1", func(key string, _ interface{}) bool {
		r.Delete(key)
		return false
	})

	if _, ok := r.Get("init0/0"); !ok {
		t.Fatal("unrelated key was deleted")
	}
	if _, ok := r.Get("init1/0"); ok {
		t.Fatal("WalkPrefix failed to delete init1/0")
	}
	if _, ok := r.Get("init1/1"); ok {
		t.Fatal("WalkPrefix failed to delete init1/1")
	}

	r.Walk(func(key string, _ interface{}) bool {
		r.Delete(key)
		return false
	})
	if got := r.Len(); got != 0 {
		t.Fatalf("Len() = %d, want 0", got)
	}
}
