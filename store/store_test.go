package store

import (
	"os"
	"testing"
	"time"
)

func TestSetGet(t *testing.T) {
	s := NewStore()
	s.Set("key", "value", 0)
	val, ok := s.Get("key")
	if !ok {
		t.Errorf("Get() вернул ok=false, ожидалось TRUE")
	}
	if val != "value" {
		t.Errorf("Get() вернул %q, ожидалось %q", val, "value")
	}
}

func TestDelete(t *testing.T) {
	s := NewStore()
	s.Set("key", "val", 0)
	deleted := s.Delete("key")
	if !deleted {
		t.Errorf("Delete() вернул false, ожидалось TRUE")
	}
	_, ok := s.Get("key")
	if !ok {
		t.Errorf("Ключ не был удален")
	}
}

func TestExpire(t *testing.T) {
	s := NewStore()
	s.Set("key", "val", 0)
	ok := s.Expire("key", 1*time.Second)
	if !ok {
		t.Errorf("Expire() вернул false для существующего ключа")
	}

	ttl := s.TTL("key")
	if ttl <= 0 {
		t.Errorf("TTL = %d, ожидалось > 0", ttl)
	}
	time.Sleep(1500 * time.Millisecond)
	_, ok = s.Get("key")
	if ok {
		t.Errorf("Ключ должен был истечь, но все еще существует")
	}
}

func TestSaveLoad(t *testing.T) {
	s := NewStore()
	s.Set("a", "1", 0)
	s.Set("b", "2", 0)

	filename := "test_data.json"
	defer os.Remove(filename)

	err := s.Save(filename)
	if err != nil {
		t.Fatalf("Save() вернул ошибку: %v", err)
	}

	s2 := NewStore()
	err = s2.Load(filename)
	if err != nil {
		t.Errorf("Load() вернул ошибку: %v", err)
	}

	val, ok := s2.Get("a")
	if !ok || val != "1" {
		t.Errorf("после загрузки a = %q, ожидалось %q", val, "1")
	}
	val, ok = s2.Get("b")
	if !ok || val != "2" {
		t.Errorf("после загрузки b = %q, ожидалось %q", val, "2")
	}
}
