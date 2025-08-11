// Package chatpipline provides chat pipeline processing capabilities
// Including query rewriting, history processing, model invocation and other features
package chatpipline

import (
	"bytes"
	"context"
	"html/template"
	"regexp"
	"time"

	"RagX/internal/config"
	"RagX/internal/logger"
)

// PluginRewrite is a plugin for rewriting user queries
// It uses historical dialog context and large language models to optimize the user's original query
type PluginRewrite struct {
	modelService   ModelService   // Model service for calling large language models
	messageService MessageService // Message service for retrieving historical messages
	config         *config.Config // System configuration
}

// reg is a regular expression used to match and remove content between <think></think> tags
var reg = regexp.MustCompile(`(?s)<think>.*?</think>`)

// NewPluginRewrite creates a new query rewriting plugin instance
// Also registers the plugin with the event manager
func NewPluginRewrite(eventManager *EventManager,
	modelService ModelService, messageService MessageService,
	config *config.Config,
) *PluginRewrite {
	res := &PluginRewrite{
		modelService:   modelService,
		messageService: messageService,
		config:         config,
	}
	eventManager.Register(res)
	return res
}

// ActivationEvents returns the list of event types this plugin responds to
// This plugin only responds to REWRITE_QUERY events
func (p *PluginRewrite) ActivationEvents() []EventType {
	return []EventType{EventRewrite}
}

// OnEvent processes triggered events
// When receiving a REWRITE_QUERY event, it rewrites the user query using conversation history and the language model
func (p *PluginRewrite) OnEvent(ctx context.Context,
	eventType EventType, chatManage *ChatManage, next func() *PluginError,
) *PluginError {
	// Initialize rewritten query as original query
	chatManage.Query = chatManage.OriginQuery

	// Get conversation history
	history, err := p.messageService.GetRecentMessagesBySession(ctx, chatManage.SessionID, 20)
	if err != nil {
		logger.Errorf(ctx, "Failed to get conversation history, session_id: %s, error: %v", chatManage.SessionID, err)
	}

	// Convert historical messages to conversation history structure
	chatManage.History = history

	userTmpl, err := template.New("rewriteContent").Parse(p.config.Conversation.RewritePromptUser)
	if err != nil {
		logger.Errorf(ctx, "Failed to execute template, session_id: %s, error: %v", chatManage.SessionID, err)
		return next()
	}
	systemTmpl, err := template.New("rewriteContent").Parse(p.config.Conversation.RewritePromptSystem)
	if err != nil {
		logger.GetLogger(ctx).Errorf("Failed to execute template, session_id: %s, error: %v", chatManage.SessionID, err)
		return next()
	}
	currentTime := time.Now().Format("2006-01-02 15:04:05")
	var userContent, systemContent bytes.Buffer
	err = userTmpl.Execute(&userContent, map[string]interface{}{
		"Query":        chatManage.Query,
		"CurrentTime":  currentTime,
		"Yesterday":    time.Now().AddDate(0, 0, -1).Format("2006-01-02"),
		"Conversation": history,
	})
	if err != nil {
		logger.GetLogger(ctx).Errorf("Failed to execute template, session_id: %s, error: %v", chatManage.SessionID, err)
		return next()
	}
	err = systemTmpl.Execute(&systemContent, map[string]interface{}{
		"Query":        chatManage.Query,
		"CurrentTime":  currentTime,
		"Yesterday":    time.Now().AddDate(0, 0, -1).Format("2006-01-02"),
		"Conversation": history,
	})
	if err != nil {
		logger.Errorf(ctx, "Failed to execute template, session_id: %s, error: %v", chatManage.SessionID, err)
		return next()
	}
	rewriteModel, err := p.modelService.GetChatModel(ctx, chatManage.ModelID)
	if err != nil {
		logger.Errorf(ctx, "Failed to get model, session_id: %s, error: %v", chatManage.SessionID, err)
		return next()
	}

	// Call model to rewrite query
	response, err := rewriteModel.Chat(ctx, []Message{
		{
			Role:    "system",
			Content: systemContent.String(),
		},
		{
			Role:    "user",
			Content: userContent.String(),
		},
	}, &ChatOptions{
		Temperature: 0.3,
		MaxTokens:   50,
	})
	if err != nil {
		logger.Errorf(ctx, "Failed to execute model, session_id: %s, error: %v", chatManage.SessionID, err)
		return next()
	}

	// Update rewritten query
	chatManage.Query = response.Content
	logger.GetLogger(ctx).Infof("Rewritten query, session_id: %s, rewrite_query: %s",
		chatManage.SessionID, chatManage.Query)
	return next()
}
