package bot

import (
	"testing"
)

func TestEngineIsInitialized(t *testing.T) {
	if Engine == nil {
		t.Fatal("Engine must not be nil at package init")
	}
	if Engine.activeBots == nil {
		t.Fatal("Engine.activeBots must not be nil")
	}
}

func TestProcessMessageNonCommand(t *testing.T) {
	// Should not panic for plain text
	defer func() {
		if r := recover(); r != nil {
			t.Errorf("ProcessMessage panicked: %v", r)
		}
	}()
	Engine.ProcessMessage("token123", Message{
		ChatID: 1,
		Text:   "hello bot",
		FromID: 42,
	})
}

func TestProcessMessageCommandStart(t *testing.T) {
	defer func() {
		if r := recover(); r != nil {
			t.Errorf("handleCommand /start panicked: %v", r)
		}
	}()
	Engine.ProcessMessage("token123", Message{
		ChatID: 1,
		Text:   "/start",
		FromID: 10,
	})
}

func TestProcessMessageCommandHelp(t *testing.T) {
	defer func() {
		if r := recover(); r != nil {
			t.Errorf("handleCommand /help panicked: %v", r)
		}
	}()
	Engine.ProcessMessage("token123", Message{
		ChatID: 1,
		Text:   "/help",
		FromID: 10,
	})
}

func TestProcessMessageUnknownCommand(t *testing.T) {
	defer func() {
		if r := recover(); r != nil {
			t.Errorf("handleCommand unknown panicked: %v", r)
		}
	}()
	Engine.ProcessMessage("token123", Message{
		ChatID: 1,
		Text:   "/unknown_command",
		FromID: 10,
	})
}

func TestProcessMessageCommandWithArgs(t *testing.T) {
	defer func() {
		if r := recover(); r != nil {
			t.Errorf("command with args panicked: %v", r)
		}
	}()
	Engine.ProcessMessage("token123", Message{
		ChatID: 1,
		Text:   "/start extra_arg",
		FromID: 5,
	})
}

func TestProcessMessageEmptyText(t *testing.T) {
	defer func() {
		if r := recover(); r != nil {
			t.Errorf("empty text panicked: %v", r)
		}
	}()
	Engine.ProcessMessage("token123", Message{
		ChatID: 1,
		Text:   "",
		FromID: 5,
	})
}

func TestProcessMessageSlashOnly(t *testing.T) {
	// "/" is a command prefix but no command name — handleCommand should handle gracefully
	defer func() {
		if r := recover(); r != nil {
			t.Errorf("slash-only message panicked: %v", r)
		}
	}()
	Engine.ProcessMessage("token123", Message{
		ChatID: 1,
		Text:   "/",
		FromID: 5,
	})
}

func TestProcessMessageDifferentTokens(t *testing.T) {
	// Engine should not crash processing messages for different bot tokens
	tokens := []string{"token-a", "token-b", "token-c"}
	for _, tok := range tokens {
		func() {
			defer func() {
				if r := recover(); r != nil {
					t.Errorf("token %q panicked: %v", tok, r)
				}
			}()
			Engine.ProcessMessage(tok, Message{Text: "/start", FromID: 1})
		}()
	}
}
