# RAG Core Service

This project is a refactored version of WeKnora, focusing on providing a high-performance, scalable, and extensible RAG (Retrieval-Augmented Generation) core service.

## Core Features

- **High-Quality Document Parsing**: Supports various document formats, including text, PDF, DOCX, and images (with OCR). Special focus on handling complex layouts and tables.
- **Pluggable Components**: Easily integrate with different vector databases, embedding models, and rerankers.
- **Scalable Architecture**: Designed for high-concurrency and low-latency serving.
- **Developer-Friendly API**: Clear and concise HTTP API for all core functionalities.

## Project Structure

- `cmd/server`: Main application entry point.
- `internal/`: Core application logic.
  - `application/`: Application services and repositories.
  - `config/`: Configuration management.
  - `container/`: Dependency injection.
  - `router/`: HTTP routing.
- `services/docreader`: Python-based document parsing service.
- `config/`: Configuration files.

## Getting Started

(To be updated)
