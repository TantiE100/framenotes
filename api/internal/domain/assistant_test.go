package domain

import (
	"errors"
	"strings"
	"testing"
)

func TestValidateConversation(t *testing.T) {
	user := func(text string) ChatMessage { return ChatMessage{Role: ChatRoleUser, Content: text} }
	assistant := func(text string) ChatMessage { return ChatMessage{Role: ChatRoleAssistant, Content: text} }
	cases := []struct {
		name         string
		conversation []ChatMessage
		want         error
	}{
		{"one question", []ChatMessage{user("¿Qué?")}, nil},
		{"a full exchange", []ChatMessage{user("a"), assistant("b"), user("c")}, nil},
		{"empty", nil, ErrConversationInvalid},
		{"ends with the assistant", []ChatMessage{user("a"), assistant("b")}, ErrConversationInvalid},
		{"starts with the assistant", []ChatMessage{assistant("b"), user("a")}, ErrConversationInvalid},
		{"two users in a row", []ChatMessage{user("a"), user("b")}, ErrConversationInvalid},
		{"blank message", []ChatMessage{user("  ")}, ErrConversationInvalid},
		{"unknown role", []ChatMessage{{Role: "system", Content: "x"}}, ErrConversationInvalid},
		{"message at the limit", []ChatMessage{user(strings.Repeat("é", 5))}, nil},
		{"message over the limit", []ChatMessage{user(strings.Repeat("é", 6))}, ErrConversationInvalid},
		{"three messages at the limit", []ChatMessage{user("a"), assistant("b"), user("c")}, nil},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if err := ValidateConversation(c.conversation, 3, 5); !errors.Is(err, c.want) {
				t.Fatalf("want %v, got %v", c.want, err)
			}
		})
	}
	if err := ValidateConversation([]ChatMessage{user("a"), assistant("b"), user("c")}, 2, 5); !errors.Is(err, ErrConversationInvalid) {
		t.Fatal("over the message limit")
	}
}
