package chatpipline

import (
	"context"

	"RagX/internal/logger"
)

// PluginFilterTopK is a plugin that filters search results to keep only the top K items
type PluginFilterTopK struct{}

// NewPluginFilterTopK creates a new instance of PluginFilterTopK and registers it with the event manager
func NewPluginFilterTopK(eventManager *EventManager) *PluginFilterTopK {
	res := &PluginFilterTopK{}
	eventManager.Register(res)
	return res
}

// ActivationEvents returns the event types that this plugin responds to
func (p *PluginFilterTopK) ActivationEvents() []EventType {
	return []EventType{EventFilterTopK}
}

// OnEvent handles the FILTER_TOP_K event by filtering results to keep only the top K items
// It can filter MergeResult, RerankResult, or SearchResult depending on which is available
func (p *PluginFilterTopK) OnEvent(ctx context.Context,
	eventType EventType, chatManage *ChatManage, next func() *PluginError,
) *PluginError {
	logger.Info(ctx, "Starting filter top-K process")
	logger.Infof(ctx, "Filter configuration: top-K = %d", chatManage.RerankTopK)

	if len(chatManage.MergeResult) > 0 {
		if chatManage.RerankTopK > 0 && len(chatManage.MergeResult) > chatManage.RerankTopK {
			chatManage.MergeResult = chatManage.MergeResult[:chatManage.RerankTopK]
		}
	} else if len(chatManage.RerankResult) > 0 {
		if chatManage.RerankTopK > 0 && len(chatManage.RerankResult) > chatManage.RerankTopK {
			chatManage.RerankResult = chatManage.RerankResult[:chatManage.RerankTopK]
		}
	} else if len(chatManage.SearchResult) > 0 {
		if chatManage.RerankTopK > 0 && len(chatManage.SearchResult) > chatManage.RerankTopK {
			chatManage.SearchResult = chatManage.SearchResult[:chatManage.RerankTopK]
		}
	} else {
		logger.Info(ctx, "No results to filter")
	}

	logger.Info(ctx, "Filter top-K process completed")
	return next()
}
