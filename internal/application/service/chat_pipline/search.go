package chatpipline

import (
	"context"
	"strings"

	"RagX/internal/config"
	"RagX/internal/logger"
)

// PluginSearch implements search functionality for chat pipeline
type PluginSearch struct {
	knowledgeBaseService KnowledgeBaseService
	modelService         ModelService
	config               *config.Config
}

func NewPluginSearch(eventManager *EventManager,
	knowledgeBaseService KnowledgeBaseService,
	modelService ModelService,
	config *config.Config,
) *PluginSearch {
	res := &PluginSearch{
		knowledgeBaseService: knowledgeBaseService,
		modelService:         modelService,
		config:               config,
	}
	eventManager.Register(res)
	return res
}

// ActivationEvents returns the event types this plugin handles
func (p *PluginSearch) ActivationEvents() []EventType {
	return []EventType{EventSearch}
}

// OnEvent handles search events in the chat pipeline
func (p *PluginSearch) OnEvent(ctx context.Context,
	eventType EventType, chatManage *ChatManage, next func() *PluginError,
) *PluginError {
	// Prepare search parameters
	searchParams := SearchParams{
		QueryText:        strings.TrimSpace(chatManage.RewriteQuery),
		VectorThreshold:  chatManage.RerankThreshold,
		KeywordThreshold: chatManage.RerankThreshold,
		MatchCount:       chatManage.RerankTopK,
	}
	logger.Infof(ctx, "Search parameters: %v", searchParams)

	// Perform initial hybrid search
	searchResults, err := p.knowledgeBaseService.HybridSearch(ctx, chatManage.ModelID, searchParams)
	logger.Infof(ctx, "Search results count: %d, error: %v", len(searchResults), err)
	if err != nil {
		return ErrSearch.WithError(err)
	}
	chatManage.SearchResult = searchResults
	logger.Infof(ctx, "Search result count: %d", len(chatManage.SearchResult))

	// Add relevant results from chat history
	historyResult := p.getSearchResultFromHistory(chatManage)
	if historyResult != nil {
		logger.Infof(ctx, "Add history result, result count: %d", len(historyResult))
		chatManage.SearchResult = append(chatManage.SearchResult, historyResult...)
	}

	// Try search with processed query if different from rewrite query
	if chatManage.RewriteQuery != chatManage.ProcessedQuery {
		searchParams.QueryText = strings.TrimSpace(chatManage.ProcessedQuery)
		searchResults, err = p.knowledgeBaseService.HybridSearch(ctx, chatManage.KnowledgeBaseID, searchParams)
		logger.Infof(ctx, "Search by processed query: %s, results count: %d, error: %v",
			searchParams.QueryText, len(searchResults), err,
		)
		if err != nil {
			return ErrSearch.WithError(err)
		}
		chatManage.SearchResult = append(chatManage.SearchResult, searchResults...)
	}
	// remove duplicate results
	chatManage.SearchResult = removeDuplicateResults(chatManage.SearchResult)

	// Return if we have results
	if len(chatManage.SearchResult) != 0 {
		logger.Infof(
			ctx,
			"Get search results, count: %d, session_id: %s",
			len(chatManage.SearchResult), chatManage.SessionID,
		)
		return next()
	}
	logger.Infof(ctx, "No search result, session_id: %s", chatManage.SessionID)
	return ErrSearchNothing
}

// getSearchResultFromHistory retrieves relevant knowledge references from chat history
func (p *PluginSearch) getSearchResultFromHistory(chatManage *ChatManage) []*SearchResult {
	if len(chatManage.History) == 0 {
		return nil
	}
	// Search history in reverse chronological order
	for i := len(chatManage.History) - 1; i >= 0; i-- {
		if len(chatManage.History[i].Content) > 0 {
			// Mark all references as history matches
			var results []*SearchResult
			results = append(results, &SearchResult{
				ChunkType: "history",
				Content:   chatManage.History[i].Content,
			})
			return results
		}
	}
	return nil
}

func removeDuplicateResults(results []*SearchResult) []*SearchResult {
	seen := make(map[string]bool)
	var uniqueResults []*SearchResult
	for _, result := range results {
		if !seen[result.ID] {
			seen[result.ID] = true
			uniqueResults = append(uniqueResults, result)
		}
	}
	return uniqueResults
}
