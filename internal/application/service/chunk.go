// Package service provides business logic implementations for WeKnora application
// This package contains service layer implementations that coordinate between
// repositories and handlers, applying business rules and transaction management
package service

import (
	"RagX/internal/application"
	"context"
)

// chunkService implements the ChunkService interface
type chunkService struct {
	chunkRepository application.ChunkRepository
}

// NewChunkService creates a new chunk service.
func NewChunkService(
	chunkRepository application.ChunkRepository,
) application.ChunkService {
	return &chunkService{
		chunkRepository: chunkRepository,
	}
}

// CreateChunks creates multiple chunks.
func (s *chunkService) CreateChunks(ctx context.Context, chunks []*application.Chunk) error {
	return s.chunkRepository.CreateChunks(ctx, chunks)
}
