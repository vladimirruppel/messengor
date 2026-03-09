package server

import (
	"testing"

	"golang.org/x/crypto/bcrypt"
)

// setupTestUserInStore добавляет тестового пользователя напрямую в userStore,
// минуя файловый ввод-вывод функции RegisterNewUser.
func setupTestUserInStore(t *testing.T, username, password, id string) {
	t.Helper()
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.MinCost)
	if err != nil {
		t.Fatalf("failed to hash password: %v", err)
	}
	userStoreMutex.Lock()
	if userStore == nil {
		userStore = make(map[string]*User)
	}
	userStore[username] = &User{
		ID:           id,
		Username:     username,
		PasswordHash: string(hash),
		DisplayName:  username,
	}
	userStoreMutex.Unlock()
}

// resetUserStore очищает userStore перед/после каждого теста.
func resetUserStore(t *testing.T) {
	t.Helper()
	userStoreMutex.Lock()
	userStore = make(map[string]*User)
	userStoreMutex.Unlock()
}

// TestAuthenticateUser_Success проверяет успешную аутентификацию с корректными данными.
func TestAuthenticateUser_Success(t *testing.T) {
	resetUserStore(t)
	defer resetUserStore(t)
	setupTestUserInStore(t, "alice", "password123", "id-1")

	user, err := AuthenticateUser("alice", "password123")
	if err != nil {
		t.Fatalf("expected successful auth, got error: %v", err)
	}
	if user.Username != "alice" {
		t.Errorf("expected username alice, got %s", user.Username)
	}
}

// TestAuthenticateUser_WrongPassword проверяет, что неверный пароль
// возвращает ErrInvalidPassword.
func TestAuthenticateUser_WrongPassword(t *testing.T) {
	resetUserStore(t)
	defer resetUserStore(t)
	setupTestUserInStore(t, "bob", "correctpass", "id-2")

	_, err := AuthenticateUser("bob", "wrongpass")
	if err != ErrInvalidPassword {
		t.Errorf("expected ErrInvalidPassword, got %v", err)
	}
}

// TestAuthenticateUser_UserNotFound проверяет, что запрос несуществующего пользователя
// возвращает ErrUserNotFound.
func TestAuthenticateUser_UserNotFound(t *testing.T) {
	resetUserStore(t)
	defer resetUserStore(t)

	_, err := AuthenticateUser("nonexistent", "anypass")
	if err != ErrUserNotFound {
		t.Errorf("expected ErrUserNotFound, got %v", err)
	}
}
