package chatpipline

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"strings"

	"RagX/internal/logger"
)

// PluginRerank implements reranking functionality for chat pipeline
type PluginRerank struct {
	modelService ModelService // Service to access rerank models
}

// NewPluginRerank creates a new rerank plugin instance
func NewPluginRerank(eventManager *EventManager, modelService ModelService) *PluginRerank {
	res := &PluginRerank{
		modelService: modelService,
	}
	eventManager.Register(res)
	return res
}

// ActivationEvents returns the event types this plugin handles
func (p *PluginRerank) ActivationEvents() []EventType {
	return []EventType{EventRerank}
}

// OnEvent handles reranking events in the chat pipeline
func (p *PluginRerank) OnEvent(ctx context.Context,
	eventType EventType, chatManage *ChatManage, next func() *PluginError,
) *PluginError {
	logger.Info(ctx, "Starting reranking process")
	logger.Infof(ctx, "Getting rerank model, model ID: %s", chatManage.ModelID)
	if len(chatManage.SearchResult) == 0 {
		logger.Infof(ctx, "No search result, skip reranking")
		return next()
	}
	if chatManage.ModelID == "" {
		logger.Warn(ctx, "Rerank model ID is empty, skipping reranking")
		return next()
	}

	// Get rerank model from service
	rerankModel, err := p.modelService.GetRerankModel(ctx, chatManage.ModelID)
	if err != nil {
		logger.Errorf(ctx, "Failed to get rerank model: %v, rerank model ID: %s", err, chatManage.ModelID)
		return ErrGetRerankModel.WithError(err)
	}

	// Prepare passages for reranking
	logger.Infof(ctx, "Preparing passages for reranking, search result count: %d", len(chatManage.SearchResult))
	var passages []string
	for _, result := range chatManage.SearchResult {
		// 合并Content和ImageInfo的文本内容
		passage := getEnrichedPassage(ctx, result)
		passages = append(passages, passage)
	}

	// Try reranking with different query variants in priority order
	rerankResp := p.rerank(ctx, chatManage, rerankModel, chatManage.Query, passages)
	if len(rerankResp) == 0 {
		rerankResp = p.rerank(ctx, chatManage, rerankModel, chatManage.ProcessedQuery, passages)
		if len(rerankResp) == 0 {
			rerankResp = p.rerank(ctx, chatManage, rerankModel, chatManage.Query, passages)
		}
	}

	// Update search results with reranked scores
	logger.Infof(ctx, "Filtered rerank results, original: %d, filtered: %d", len(rerankResp), len(rerankResp))
	var result []*RerankResult
	for _, rr := range rerankResp {
		searchResult := chatManage.SearchResult[rr.Index]
		result = append(result, &RerankResult{
			Score:       rr.RelevanceScore,
			Content:     searchResult.Content,
			ImageInfo:   searchResult.ImageInfo,
			KnowledgeID: searchResult.KnowledgeID,
			StartAt:     searchResult.StartAt,
			EndAt:       searchResult.EndAt,
			ChunkType:   searchResult.ChunkType,
			ID:          searchResult.ID,
			SubChunkID:  searchResult.SubChunkID,
		})
	}
	chatManage.RerankResult = result

	if len(chatManage.RerankResult) == 0 {
		logger.Warn(ctx, "Reranking produced no results above threshold")
		return ErrSearchNothing
	}

	logger.Infof(ctx, "Reranking process completed successfully, result count: %d", len(chatManage.RerankResult))
	return next()
}

// rerank performs the actual reranking operation with given query and passages
func (p *PluginRerank) rerank(ctx context.Context,
	chatManage *ChatManage, rerankModel Reranker, query string, passages []string,
) []RankResult {
	logger.Infof(ctx, "Executing reranking with query: %s, passage count: %d", query, len(passages))
	rerankResp, err := rerankModel.Rerank(ctx, query, passages)
	if err != nil {
		logger.Errorf(ctx, "Reranking failed: %v", err)
		return nil
	}

	// Log top scores for debugging
	logger.Infof(ctx, "Reranking completed, filtering results with threshold: %d", chatManage.RerankTopK)
	for i := range min(3, len(rerankResp)) {
		logger.Infof(ctx, "Top %d score of rerankResp: %f, passages: %s, index: %d",
			i+1, rerankResp[i].RelevanceScore, rerankResp[i].Document.Text, rerankResp[i].Index,
		)
	}

	// Filter results based on threshold with special handling for history matches
	var rankFilter []RankResult
	for _, result := range rerankResp {
		th := chatManage.RerankTopK
		matchType := chatManage.SearchResult[result.Index].ChunkType
		if matchType == "history" {
			th = int(math.Max(float64(th-1), 0.5)) // Lower threshold for history matches
		}
		if result.RelevanceScore > float64(th) {
			rankFilter = append(rankFilter, result)
		}
	}
	return rankFilter
}

// getEnrichedPassage 合并Content和ImageInfo的文本内容
func getEnrichedPassage(ctx context.Context, result *SearchResult) string {
	if result.ImageInfo == "" {
		return result.Content
	}

	// 解析ImageInfo
	var imageInfos []ImageInfo
	err := json.Unmarshal([]byte(result.ImageInfo), &imageInfos)
	if err != nil {
		logger.Warnf(ctx, "Failed to parse ImageInfo: %v, using content only", err)
		return result.Content
	}

	if len(imageInfos) == 0 {
		return result.Content
	}

	// 提取所有图片的描述和OCR文本
	var imageTexts []string
	for _, img := range imageInfos {
		if img.Caption != "" {
			imageTexts = append(imageTexts, fmt.Sprintf("图片描述: %s", img.Caption))
		}
		if img.OCRText != "" {
			imageTexts = append(imageTexts, fmt.Sprintf("图片文本: %s", img.OCRText))
		}
	}

	if len(imageTexts) == 0 {
		return result.Content
	}

	// 组合内容和图片信息
	combinedText := result.Content
	if combinedText != "" {
		combinedText += "\n\n"
	}
	combinedText += strings.Join(imageTexts, "\n")

	logger.Debugf(ctx, "Enhanced passage with image info: content length %d, image texts length %d",
		len(result.Content), len(strings.Join(imageTexts, "\n")))

	return combinedText
}
