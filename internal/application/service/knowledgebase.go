package service

import (
	"context"
	"errors"

	"github.com/google/uuid"
)

type knowledgeBaseService struct {
	repo KnowledgeBaseRepository
}

// NewKnowledgeBaseService creates a new knowledge base service.
func NewKnowledgeBaseService(repo KnowledgeBaseRepository) KnowledgeBaseService {
	return &knowledgeBaseService{
		repo: repo,
	}
}

// CreateKnowledgeBase creates a new knowledge base.
func (s *knowledgeBaseService) CreateKnowledgeBase(ctx context.Context, kb *KnowledgeBase) (*KnowledgeBase, error) {
	kb.ID = uuid.New().String()
	// kb.CreatedAt = time.Now() // Assuming the KnowledgeBase struct doesn't have these fields for now
	// kb.UpdatedAt = time.Now()
	if err := s.repo.CreateKnowledgeBase(ctx, kb); err != nil {
		return nil, err
	}
	return kb, nil
}

// GetKnowledgeBaseByID retrieves a knowledge base by its ID.
func (s *knowledgeBaseService) GetKnowledgeBaseByID(ctx context.Context, id string) (*KnowledgeBase, error) {
	if id == "" {
		return nil, errors.New("knowledge base ID cannot be empty")
	}
	return s.repo.GetKnowledgeBaseByID(ctx, id)
}

// ListKnowledgeBases returns all knowledge bases for a tenant.
func (s *knowledgeBaseService) ListKnowledgeBases(ctx context.Context, tenantID uint) ([]*KnowledgeBase, error) {
	return s.repo.ListKnowledgeBasesByTenantID(ctx, tenantID)
}

// UpdateKnowledgeBase updates a knowledge base's properties.
func (s *knowledgeBaseService) UpdateKnowledgeBase(ctx context.Context, kb *KnowledgeBase) (*KnowledgeBase, error) {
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
