package server

import (
	"strings"
	"testing"
)

// TestGeneratePrivateChatID_ValidIDs проверяет, что для двух корректных ID
// возвращается ID в формате "private:id1:id2" (лексикографически отсортированных).
func TestGeneratePrivateChatID_ValidIDs(t *testing.T) {
	id, err := GeneratePrivateChatID("alice", "bob")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	expected := "private:alice:bob"
	if id != expected {
		t.Errorf("expected %s, got %s", expected, id)
	}
}

// TestGeneratePrivateChatID_ReverseOrder проверяет, что порядок передачи ID
// не влияет на результат — функция детерминирована.
func TestGeneratePrivateChatID_ReverseOrder(t *testing.T) {
	id1, err1 := GeneratePrivateChatID("alice", "bob")
	id2, err2 := GeneratePrivateChatID("bob", "alice")
	if err1 != nil || err2 != nil {
		t.Fatalf("unexpected errors: %v, %v", err1, err2)
	}
	if id1 != id2 {
		t.Errorf("expected same result regardless of order, got %q and %q", id1, id2)
	}
}

// TestGeneratePrivateChatID_EmptyFirstID проверяет, что пустой первый ID
// возвращает ошибку.
func TestGeneratePrivateChatID_EmptyFirstID(t *testing.T) {
	_, err := GeneratePrivateChatID("", "bob")
	if err == nil {
		t.Error("expected error for empty first ID, got nil")
	}
}

// TestGeneratePrivateChatID_EmptySecondID проверяет, что пустой второй ID
// возвращает ошибку.
func TestGeneratePrivateChatID_EmptySecondID(t *testing.T) {
	_, err := GeneratePrivateChatID("alice", "")
	if err == nil {
		t.Error("expected error for empty second ID, got nil")
	}
}

// TestGeneratePrivateChatID_SameUserID проверяет, что одинаковые ID
// не вызывают ошибку и результат содержит этот ID.
func TestGeneratePrivateChatID_SameUserID(t *testing.T) {
	id, err := GeneratePrivateChatID("user123", "user123")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(id, "user123") {
		t.Errorf("expected ID to contain user123, got %s", id)
	}
}
