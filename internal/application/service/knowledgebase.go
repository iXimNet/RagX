package service

import (
	"context"
	"errors"
	"mime/multipart"

	"RagX/internal/application"
	"RagX/internal/models/embedding"
	"RagX/services/docreader/src/proto"

	"github.com/google/uuid"
)

type knowledgeBaseService struct {
	repo           application.KnowledgeBaseRepository
	docReader      proto.DocReaderClient
	fileService    application.FileService
	knowledgeRepo  application.KnowledgeRepository
	chunkRepo      application.ChunkRepository
	embedder       embedding.Embedding
	retrieveEngine application.RetrieveEngine
}

// NewKnowledgeBaseService creates a new knowledge base service.
func NewKnowledgeBaseService(
	repo application.KnowledgeBaseRepository,
	docReader proto.DocReaderClient,
	fileService application.FileService,
	knowledgeRepo application.KnowledgeRepository,
	chunkRepo application.ChunkRepository,
	embedder embedding.Embedding,
	retrieveEngine application.RetrieveEngine,
) application.KnowledgeBaseService {
	return &knowledgeBaseService{
		repo:           repo,
		docReader:      docReader,
		fileService:    fileService,
		knowledgeRepo:  knowledgeRepo,
		chunkRepo:      chunkRepo,
		embedder:       embedder,
		retrieveEngine: retrieveEngine,
	}
}

// CreateKnowledgeBase creates a new knowledge base.
func (s *knowledgeBaseService) CreateKnowledgeBase(ctx context.Context, kb *application.KnowledgeBase) (*application.KnowledgeBase, error) {
	kb.ID = uuid.New().String()
	// kb.CreatedAt = time.Now() // Assuming the KnowledgeBase struct doesn't have these fields for now
	// kb.UpdatedAt = time.Now()
	if err := s.repo.CreateKnowledgeBase(ctx, kb); err != nil {
		return nil, err
	}
	return kb, nil
}

// GetKnowledgeBaseByID retrieves a knowledge base by its ID.
func (s *knowledgeBaseService) GetKnowledgeBaseByID(ctx context.Context, id string) (*application.KnowledgeBase, error) {
	if id == "" {
		return nil, errors.New("knowledge base ID cannot be empty")
	}
	return s.repo.GetKnowledgeBaseByID(ctx, id)
}

// ListKnowledgeBases returns all knowledge bases for a tenant.
func (s *knowledgeBaseService) ListKnowledgeBases(ctx context.Context, tenantID uint) ([]*application.KnowledgeBase, error) {
	return s.repo.ListKnowledgeBasesByTenantID(ctx, tenantID)
}

// UpdateKnowledgeBase updates a knowledge base's properties.
func (s *knowledgeBaseService) UpdateKnowledgeBase(ctx context.Context, kb *application.KnowledgeBase) (*application.KnowledgeBase, error) {
	if kb.ID == "" {
		return nil, errors.New("knowledge base ID cannot be empty")
	}
	// kb.UpdatedAt = time.Now()
	if err := s.repo.UpdateKnowledgeBase(ctx, kb); err != nil {
		return nil, err
	}
	return kb, nil
}

// DeleteKnowledgeBase deletes a knowledge base by its ID.
func (s *knowledgeBaseService) DeleteKnowledgeBase(ctx context.Context, id string) error {
	if id == "" {
		return errors.New("knowledge base ID cannot be empty")
	}
	return s.repo.DeleteKnowledgeBase(ctx, id)
}

// AddDocumentFromFile adds a document to a knowledge base from a file.
func (s *knowledgeBaseService) AddDocumentFromFile(ctx context.Context, kbID string, file *multipart.FileHeader) error {
	// TODO: Implement this
	return nil
}

// AddDocumentFromURL adds a document to a knowledge base from a URL.
func (s *knowledgeBaseService) AddDocumentFromURL(ctx context.Context, kbID string, url string) error {
	// TODO: Implement this
	return nil
}

// Chat performs a chat with a knowledge base.
func (s *knowledgeBaseService) Chat(ctx context.Context, kbID string, query string) (string, error) {
	// TODO: Implement this
	return "Chat placeholder", nil
}
