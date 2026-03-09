package server

import (
	"testing"
)

// makeTestClient создаёт Client без WebSocket-соединения для использования в тестах.
// conn намеренно оставлен nil — тестируемые методы Hub к нему не обращаются.
func makeTestClient(userID, displayName string, isAuthenticated bool) *Client {
	return &Client{
		UserID:          userID,
		DisplayName:     displayName,
		IsAuthenticated: isAuthenticated,
		send:            make(chan []byte, 256),
	}
}

// TestGetAuthenticatedUsersInfo_ExcludesSelf проверяет, что метод возвращает
// только аутентифицированных пользователей, исключая указанного (себя),
// и не включает неаутентифицированных клиентов.
func TestGetAuthenticatedUsersInfo_ExcludesSelf(t *testing.T) {
	hub := NewHub()

	c1 := makeTestClient("user1", "Alice", true)
	c2 := makeTestClient("user2", "Bob", true)
	c3 := makeTestClient("user3", "Charlie", false) // не аутентифицирован

	hub.clients[c1] = true
	hub.clients[c2] = true
	hub.clients[c3] = true

	result := hub.GetAuthenticatedUsersInfo("user1")

	if len(result) != 1 {
		t.Fatalf("expected 1 user in result, got %d", len(result))
	}
	if result[0].UserID != "user2" {
		t.Errorf("expected user2 in result, got %s", result[0].UserID)
	}
}

// TestFindClientByUserID_Found проверяет, что аутентифицированный клиент
// находится по своему UserID.
func TestFindClientByUserID_Found(t *testing.T) {
	hub := NewHub()

	c1 := makeTestClient("user42", "Dave", true)
	hub.clients[c1] = true

	found, ok := hub.FindClientByUserID("user42")
	if !ok {
		t.Fatal("expected to find client, got false")
	}
	if found.UserID != "user42" {
		t.Errorf("expected user42, got %s", found.UserID)
	}
}
