package chatpipline

import (
	"context"
)

type EventType string

const (
	EventSearch          EventType = "search"
	EventRerank          EventType = "rerank"
	EventPreprocess      EventType = "preprocess"
	EventMerge           EventType = "merge"
	EventIntoChatMessage EventType = "into_chat_message"
	EventRewrite         EventType = "rewrite"
	EventChat            EventType = "chat"
	EventChatStream      EventType = "chat_stream"
	EventFilterTopK      EventType = "filter_top_k"
	EventFilterStream    EventType = "stream_filter"
)

type ResponseType string

const (
	ResponseTypeAnswer      ResponseType = "answer"
	ResponseTypeRerank      ResponseType = "rerank"
	ResponseTypeSearch      ResponseType = "search"
	ResponseTypeStreamEnd   ResponseType = "stream_end"
	ResponseTypeStreamStart ResponseType = "stream_start"
	ResponseTypeError       ResponseType = "error"
	ResponseTypeTool        ResponseType = "tool"
)

type StreamResponse struct {
	ID           string
	ResponseType ResponseType
	Content      string
	Done         bool
}

type ChatManage struct {
	Query            string
	OriginQuery      string
	IsRewrite        bool
	References       []RerankResult
	Messages         []Message
	Stream           bool
	ResponseChan     <-chan StreamResponse
	SessionID        string
	RequestID        string
	ModelID          string
	Temperature      float32
	TopP             float32
	MaxTokens        int
	History          []Message
	SystemMessage    string
	UserContent      string
	ChatResponse     *ChatResponse
	MergeResult      []*MergeResult
	RerankResult     []*RerankResult
	SearchResult     []*SearchResult
	RerankTopK       int
	ProcessedQuery   string
	RewriteQuery     string
	RerankThreshold  float64
	KnowledgeBaseID  string
	SummaryConfig    SummaryConfig
	FallbackResponse string
	VectorThreshold  float64
	KeywordThreshold float64
	EmbeddingTopK    int
	RerankModelID    string
	ChatModelID      string
}

type SummaryConfig struct {
	NoMatchPrefix string
}

type SearchResult struct {
	Score       float64
	Content     string
	ImageInfo   string
	KnowledgeID string
	StartAt     int
	EndAt       int
	ChunkType   string
	ID          string
	SubChunkID  []string
}

type RerankResult struct {
	Score       float64
	Content     string
	ImageInfo   string
	KnowledgeID string
	StartAt     int
	EndAt       int
	ChunkType   string
	ID          string
	SubChunkID  []string
}

type MergeResult struct {
	Score     float64
	Content   string
	ImageInfo string
}

type ImageInfo struct {
	URL         string
	OriginalURL string
	Caption     string
	OCRText     string
}

type ModelService interface {
	GetChatModel(ctx context.Context, modelID string) (Chat, error)
	GetRerankModel(ctx context.Context, modelID string) (Reranker, error)
}

type MessageService interface {
	GetRecentMessagesBySession(ctx context.Context, sessionID string, limit int) ([]Message, error)
}

type KnowledgeBaseService interface {
	HybridSearch(ctx context.Context, knowledgeBaseID string, params SearchParams) ([]*SearchResult, error)
}

type SearchParams struct {
	QueryText        string
	VectorThreshold  float64
	KeywordThreshold float64
	MatchCount       int
}

type ResourceCleaner interface {
	RegisterWithName(name string, f func() error)
}

type Message struct {
	Role    string
	Content string
}

type ChatOptions struct {
	Temperature         float32
	TopP                float32
	Seed                int
	MaxTokens           int
	MaxCompletionTokens int
	FrequencyPenalty    float32
	PresencePenalty     float32
}

type ChatResponse struct {
	Content string
	Usage   Usage
}

type Usage struct {
	TotalTokens      int
	PromptTokens     int
	CompletionTokens int
}

type Chat interface {
	Chat(ctx context.Context, messages []Message, options *ChatOptions) (*ChatResponse, error)
	ChatStream(ctx context.Context, messages []Message, options *ChatOptions) (<-chan StreamResponse, error)
}

type Reranker interface {
	Rerank(ctx context.Context, query string, passages []string) ([]RankResult, error)
}

type RankResult struct {
	Index          int
	RelevanceScore float64
	Document       struct {
		Text string
	}
}
