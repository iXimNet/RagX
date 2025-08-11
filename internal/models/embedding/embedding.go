package embedding

import (
	"context"
	"fmt"
)

// Embedding defines the interface for embedding models.
type Embedding interface {
	BatchEmbed(ctx context.Context, documents []string) ([][]float32, error)
	GetDimensions() int
	GetModelID() string
}

// BatchEmbedder manages different embedding models.
type BatchEmbedder struct {
	models map[string]Embedding
}

// NewBatchEmbedder creates a new BatchEmbedder.
// For now, it's empty. We will add models to it later via configuration.
func NewBatchEmbedder() *BatchEmbedder {
	return &BatchEmbedder{
		models: make(map[string]Embedding),
	}
}

// GetEmbeddingModel retrieves a specific embedding model by its ID.
func (b *BatchEmbedder) GetEmbeddingModel(modelID string) (Embedding, error) {
	model, ok := b.models[modelID]
	if !ok {
		return nil, fmt.Errorf("embedding model '%s' not found", modelID)
	}
	return model, nil
}

// AddModel adds a new embedding model to the embedder.
func (b *BatchEmbedder) AddModel(model Embedding) {
	b.models[model.GetModelID()] = model
}
