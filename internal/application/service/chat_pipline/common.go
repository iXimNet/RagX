package chatpipline

import (
	"context"

	"RagX/internal/logger"
)

// prepareChatModel shared logic to prepare chat model and options
func prepareChatModel(ctx context.Context, modelService ModelService,
	chatManage *ChatManage,
) (Chat, *ChatOptions, error) {
	logger.Infof(ctx, "Getting chat model, model ID: %s", chatManage.ModelID)

	chatModel, err := modelService.GetChatModel(ctx, chatManage.ModelID)
	if err != nil {
		logger.Errorf(ctx, "Failed to get chat model: %v", err)
		return nil, nil, err
	}

	logger.Info(ctx, "Setting up chat options")
	opt := &ChatOptions{
		Temperature:         chatManage.Temperature,
		TopP:                chatManage.TopP,
		MaxTokens:           chatManage.MaxTokens,
		MaxCompletionTokens: chatManage.MaxTokens,
	}

	return chatModel, opt, nil
}

// prepareBaseMessages prepare basic messages (system prompt and current user content)
func prepareBaseMessages(chatManage *ChatManage) []Message {
	var chatMessages []Message
	chatMessages = append(chatMessages, Message{Role: "system", Content: chatManage.SystemMessage})
	chatMessages = append(chatMessages, Message{Role: "user", Content: chatManage.Query})
	return chatMessages
}

// prepareMessagesWithHistory prepare complete messages including history
func prepareMessagesWithHistory(chatManage *ChatManage) []Message {
	chatMessages := []Message{
		{Role: "system", Content: chatManage.SystemMessage},
	}

	chatHistory := chatManage.History
	if len(chatHistory) > 2 {
		chatHistory = chatHistory[len(chatHistory)-2:]
	}

	// Add conversation history
	for _, history := range chatHistory {
		chatMessages = append(chatMessages, Message{Role: "user", Content: history.Content})
		chatMessages = append(chatMessages, Message{Role: "assistant", Content: history.Content})
	}

	// Add current user message
	chatMessages = append(chatMessages, Message{Role: "user", Content: chatManage.Query})

	return chatMessages
}
