package application

import (
	"RagX/internal/models/embedding"
	"context"
	"mime/multipart"
	"time"
)

// This file centralizes all service-level interfaces to avoid circular dependencies
// and redeclaration errors.

// --- Data Structures ---

type Knowledge struct {
	ID              string
	KnowledgeBaseID string
	TenantID        uint
	Type            string
	Title           string
	FileName        string
	FileType        string
	FileSize        int64
	FileHash        string
	FilePath        string
	ParseStatus     string
	EnableStatus    string
	ErrorMessage    string
	CreatedAt       time.Time
	UpdatedAt       time.Time
}

type Chunk struct {
	ID              string
	TenantID        uint
	KnowledgeID     string
	KnowledgeBaseID string
	Content         string
	ChunkIndex      int
	IsEnabled       bool
	CreatedAt       time.Time
	UpdatedAt       time.Time
}

type KnowledgeBase struct {
	ID               string
	Name             string
	Description      string
	TenantID         uint
	EmbeddingModelID string
	ChunkingConfig   struct {
		ChunkSize        int
		ChunkOverlap     int
		Separators       []string
		EnableMultimodal bool
	}
	CreatedAt time.Time
	UpdatedAt time.Time
}

type IndexInfo struct {
	Content         string
	SourceID        string
	SourceType      string
	ChunkID         string
	KnowledgeID     string
	KnowledgeBaseID string
}

type KnowledgeCheckParams struct {
	Type     string
	FileName string
	FileSize int64
	FileHash string
	URL      string
}

type Reference struct {
	Title    string  `json:"title"`
	Content  string  `json:"content"`
	FilePath string  `json:"file_path"`
	Score    float64 `json:"score"`
}

type References []Reference

// --- Service Interfaces ---

type KnowledgeService interface {
	CreateKnowledgeFromFile(ctx context.Context, kbID string, file *multipart.FileHeader) (*Knowledge, error)
}

type KnowledgeBaseService interface {
	CreateKnowledgeBase(ctx context.Context, kb *KnowledgeBase) (*KnowledgeBase, error)
	GetKnowledgeBaseByID(ctx context.Context, id string) (*KnowledgeBase, error)
	ListKnowledgeBases(ctx context.Context, tenantID uint) ([]*KnowledgeBase, error)
	UpdateKnowledgeBase(ctx context.Context, kb *KnowledgeBase) (*KnowledgeBase, error)
	DeleteKnowledgeBase(ctx context.Context, id string) error
	AddDocumentFromFile(ctx context.Context, kbID string, file *multipart.FileHeader) error
	AddDocumentFromURL(ctx context.Context, kbID string, url string) error
	Chat(ctx context.Context, kbID string, query string) (string, error)
}

type ChunkService interface {
	CreateChunks(ctx context.Context, chunks []*Chunk) error
}

type FileService interface {
	SaveFile(ctx context.Context, file *multipart.FileHeader, tenantID uint, knowledgeID string) (string, error)
}

// --- Repository Interfaces ---

type KnowledgeRepository interface {
	CreateKnowledge(ctx context.Context, knowledge *Knowledge) error
	UpdateKnowledge(ctx context.Context, knowledge *Knowledge) error
	GetKnowledgeBatch(ctx context.Context, tenantID uint, ids []string) ([]*Knowledge, error)
	CheckKnowledgeExists(ctx context.Context, tenantID uint, kbID string, params *KnowledgeCheckParams) (bool, *Knowledge, error)
}

// StreamManager defines the interface for stream management.
type StreamManager interface {
	RegisterStream(ctx context.Context, sessionID, requestID, query string) error
	UpdateStream(ctx context.Context, sessionID, requestID string, content string, references References) error
	CompleteStream(ctx context.Context, sessionID, requestID string) error
	GetStream(ctx context.Context, sessionID, requestID string) (*StreamInfo, error)
}

// StreamInfo represents the information of a stream.
type StreamInfo struct {
	SessionID           string
	RequestID           string
	Query               string
	Content             string
	KnowledgeReferences References
	LastUpdated         time.Time
	IsCompleted         bool
}

type KnowledgeBaseRepository interface {
	CreateKnowledgeBase(ctx context.Context, kb *KnowledgeBase) error
	GetKnowledgeBaseByID(ctx context.Context, id string) (*KnowledgeBase, error)
	ListKnowledgeBasesByTenantID(ctx context.Context, tenantID uint) ([]*KnowledgeBase, error)
	UpdateKnowledgeBase(ctx context.Context, kb *KnowledgeBase) error
	DeleteKnowledgeBase(ctx context.Context, id string) error
}

type ChunkRepository interface {
	CreateChunks(ctx context.Context, chunks []*Chunk) error
}

// --- Retriever Interfaces ---

type RetrieveEngine interface {
	BatchIndex(ctx context.Context, embedder embedding.Embedding, indexInfo []*IndexInfo) error
}

type RetrieveEngineRegistry interface {
	GetEngine(name string) (RetrieveEngine, error)
	Default() RetrieveEngine
}
