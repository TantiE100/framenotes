package domain

var ErrConversationInvalid = invalid("La conversación no es válida.").WithField("messages")

type ChatRole string

const (
	ChatRoleUser      ChatRole = "user"
	ChatRoleAssistant ChatRole = "assistant"
)

type ChatMessage struct {
	Role    ChatRole
	Content string
}

type VersionDigest struct {
	Version    Version
	Comments   []Comment
	Transcript []TranscriptSegment
}

type ProjectDigest struct {
	Project  Project
	Status   ProjectStatus
	Versions []VersionDigest
	Tasks    []TaskView
}

func ValidateConversation(conversation []ChatMessage, maxMessages, maxLength int) error {
	if len(conversation) == 0 || len(conversation) > maxMessages {
		return ErrConversationInvalid
	}
	for i, message := range conversation {
		expected := ChatRoleUser
		if i%2 == 1 {
			expected = ChatRoleAssistant
		}
		content := cleanText(message.Content)
		if message.Role != expected || content == "" || textLength(content) > maxLength {
			return ErrConversationInvalid
		}
	}
	if conversation[len(conversation)-1].Role != ChatRoleUser {
		return ErrConversationInvalid
	}
	return nil
}

var ErrAssistantFailed = unavailable("El asistente no pudo responder. Intenta de nuevo.").WithCode("assistant_failed")
