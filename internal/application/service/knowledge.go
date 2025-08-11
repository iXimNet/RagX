package service

import (
	"context"
	"crypto/md5"
	"encoding/hex"
	"fmt"
	"io"
	"mime/multipart"
	"strings"
	"time"

	"RagX/internal/application"
	"RagX/internal/config"
	"RagX/internal/models/embedding"
	"RagX/services/docreader/src/proto"

	"github.com/google/uuid"
)

const ChunkSourceType = "chunk"

type knowledgeService struct {
	config          *config.Config
	repo            application.KnowledgeRepository
	kbRepo          application.KnowledgeBaseRepository
	chunkService    application.ChunkService
	fileSvc         application.FileService
	docReaderClient proto.DocReaderClient
	retriever       application.RetrieveEngineRegistry
	embedder        *embedding.BatchEmbedder
}

// NewKnowledgeService creates a new knowledge service.
func NewKnowledgeService(
	config *config.Config,
	repo application.KnowledgeRepository,
	kbRepo application.KnowledgeBaseRepository,
	chunkService application.ChunkService,
	fileSvc application.FileService,
	docReaderClient proto.DocReaderClient,
	retriever application.RetrieveEngineRegistry,
	embedder *embedding.BatchEmbedder,
) application.KnowledgeService {
	return &knowledgeService{
		config:          config,
		repo:            repo,
		kbRepo:          kbRepo,
		chunkService:    chunkService,
		fileSvc:         fileSvc,
		docReaderClient: docReaderClient,
		retriever:       retriever,
		embedder:        embedder,
	}
}

// CreateKnowledgeFromFile handles the creation of a knowledge item from a file.
func (s *knowledgeService) CreateKnowledgeFromFile(ctx context.Context, kbID string, file *multipart.FileHeader) (*application.Knowledge, error) {
	kb, err := s.kbRepo.GetKnowledgeBaseByID(ctx, kbID)
	if err != nil {
		return nil, fmt.Errorf("failed to get knowledge base: %w", err)
	}

	hash, err := calculateFileHash(file)
	if err != nil {
		return nil, fmt.Errorf("failed to calculate file hash: %w", err)
	}

	// Dummy tenant ID for now
	tenantID := uint(1)

	exists, _, err := s.repo.CheckKnowledgeExists(ctx, tenantID, kbID, &application.KnowledgeCheckParams{
		Type:     "file",
		FileName: file.Filename,
		FileSize: file.Size,
		FileHash: hash,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to check for existing knowledge: %w", err)
	}
	if exists {
		return nil, fmt.Errorf("file already exists")
	}

	knowledge := &application.Knowledge{
		ID:              uuid.New().String(),
		TenantID:        tenantID,
		KnowledgeBaseID: kbID,
		Type:            "file",
		Title:           file.Filename,
		FileName:        file.Filename,
		FileType:        getFileType(file.Filename),
		FileSize:        file.Size,
		FileHash:        hash,
		ParseStatus:     "pending",
		EnableStatus:    "disabled",
		CreatedAt:       time.Now(),
		UpdatedAt:       time.Now(),
	}

	if err := s.repo.CreateKnowledge(ctx, knowledge); err != nil {
		return nil, fmt.Errorf("failed to create knowledge record: %w", err)
	}

	filePath, err := s.fileSvc.SaveFile(ctx, file, knowledge.TenantID, knowledge.ID)
	if err != nil {
		return nil, fmt.Errorf("failed to save file: %w", err)
	}
	knowledge.FilePath = filePath

	if err := s.repo.UpdateKnowledge(ctx, knowledge); err != nil {
		return nil, fmt.Errorf("failed to update knowledge with file path: %w", err)
	}

	go s.processDocument(context.Background(), kb, knowledge, file)

	return knowledge, nil
}

func (s *knowledgeService) processDocument(ctx context.Context, kb *application.KnowledgeBase, knowledge *application.Knowledge, file *multipart.FileHeader) {
	knowledge.ParseStatus = "processing"
	_ = s.repo.UpdateKnowledge(ctx, knowledge)

	f, err := file.Open()
	if err != nil {
		knowledge.ParseStatus = "failed"
		knowledge.ErrorMessage = err.Error()
		_ = s.repo.UpdateKnowledge(ctx, knowledge)
		return
	}
	defer f.Close()

	contentBytes, err := io.ReadAll(f)
	if err != nil {
		knowledge.ParseStatus = "failed"
		knowledge.ErrorMessage = err.Error()
		_ = s.repo.UpdateKnowledge(ctx, knowledge)
		return
	}

	resp, err := s.docReaderClient.ReadFromFile(ctx, &proto.ReadFromFileRequest{
		FileContent: contentBytes,
		FileName:    knowledge.FileName,
		FileType:    knowledge.FileType,
		ReadConfig: &proto.ReadConfig{
			ChunkSize:        int32(kb.ChunkingConfig.ChunkSize),
			ChunkOverlap:     int32(kb.ChunkingConfig.ChunkOverlap),
			Separators:       kb.ChunkingConfig.Separators,
			EnableMultimodal: kb.ChunkingConfig.EnableMultimodal,
		},
	})
	if err != nil {
		knowledge.ParseStatus = "failed"
		knowledge.ErrorMessage = err.Error()
		_ = s.repo.UpdateKnowledge(ctx, knowledge)
		return
	}

	s.processChunks(ctx, kb, knowledge, resp.Chunks)
}

func (s *knowledgeService) processChunks(ctx context.Context, kb *application.KnowledgeBase, knowledge *application.Knowledge, protoChunks []*proto.Chunk) {
	chunks := make([]*application.Chunk, 0, len(protoChunks))
	indexInfos := make([]*application.IndexInfo, 0, len(protoChunks))

	for _, pc := range protoChunks {
		if strings.TrimSpace(pc.Content) == "" {
			continue
		}
		chunk := &application.Chunk{
			ID:              uuid.New().String(),
			TenantID:        knowledge.TenantID,
			KnowledgeID:     knowledge.ID,
			KnowledgeBaseID: knowledge.KnowledgeBaseID,
			Content:         pc.Content,
			ChunkIndex:      int(pc.Seq),
			IsEnabled:       true,
			CreatedAt:       time.Now(),
			UpdatedAt:       time.Now(),
		}
		chunks = append(chunks, chunk)
		indexInfos = append(indexInfos, &application.IndexInfo{
			Content:         chunk.Content,
			SourceID:        chunk.ID,
			SourceType:      ChunkSourceType,
			ChunkID:         chunk.ID,
			KnowledgeID:     knowledge.ID,
			KnowledgeBaseID: knowledge.KnowledgeBaseID,
		})
	}

	if err := s.chunkService.CreateChunks(ctx, chunks); err != nil {
		knowledge.ParseStatus = "failed"
		knowledge.ErrorMessage = err.Error()
		_ = s.repo.UpdateKnowledge(ctx, knowledge)
		return
	}

	// For now, we'll just use the default retriever.
	// A more robust solution would select the retriever based on the knowledge base config.
	retriever := s.retriever.Default()
	if retriever == nil {
		knowledge.ParseStatus = "failed"
		knowledge.ErrorMessage = "no default retriever configured"
		_ = s.repo.UpdateKnowledge(ctx, knowledge)
		return
	}

	embeddingModel, err := s.embedder.GetEmbeddingModel(kb.EmbeddingModelID)
	if err != nil {
		knowledge.ParseStatus = "failed"
		knowledge.ErrorMessage = fmt.Sprintf("embedding model '%s' not found", kb.EmbeddingModelID)
		_ = s.repo.UpdateKnowledge(ctx, knowledge)
		return
	}

	err = retriever.BatchIndex(ctx, embeddingModel, indexInfos)
	if err != nil {
		knowledge.ParseStatus = "failed"
		knowledge.ErrorMessage = err.Error()
		_ = s.repo.UpdateKnowledge(ctx, knowledge)
		return
	}

	knowledge.ParseStatus = "completed"
	knowledge.EnableStatus = "enabled"
	_ = s.repo.UpdateKnowledge(ctx, knowledge)
}

// Helper functions
func getFileType(filename string) string {
	ext := strings.Split(filename, ".")
	if len(ext) < 2 {
		return "unknown"
	}
	return ext[len(ext)-1]
}

func calculateFileHash(file *multipart.FileHeader) (string, error) {
	f, err := file.Open()
	if err != nil {
		return "", err
	}
	defer f.Close()

	h := md5.New()
	if _, err := io.Copy(h, f); err != nil {
		return "", err
	}
	if _, err := f.Seek(0, 0); err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}
