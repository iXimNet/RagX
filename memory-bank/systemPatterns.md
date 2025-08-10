# System Patterns: RagX

## 1. High-Level Architecture
RagX is designed as a microservices-based architecture to ensure scalability, maintainability, and separation of concerns. The two primary services are:

1.  **`ragx-server` (Go)**: The core application server that exposes the public API, manages the RAG pipeline orchestration, and handles interactions with the database and other components.
2.  **`docreader` (Python)**: A specialized service dedicated to parsing documents. It handles the complexities of various file formats and performs computationally intensive tasks like OCR and image analysis.

This separation allows each service to be scaled independently and use the best language and tools for its specific job (Go for high-concurrency networking, Python for data science and ML).

## 2. Key Design Patterns

### 2.1. Service-Oriented Architecture (SOA)
- **Description**: The system is broken down into independent services (`ragx-server`, `docreader`) that communicate over the network (gRPC).
- **Rationale**: This promotes loose coupling, allows for independent development and deployment, and enables technology stack diversification.

### 2.2. Asynchronous Processing via Task Queue
- **Description**: Document ingestion is a long-running task. When a document is uploaded, a job is pushed to a task queue (e.g., Redis-based Asynq). Worker processes then pick up these jobs to perform the actual parsing, chunking, and embedding.
- **Rationale**: This prevents blocking the API, improves system responsiveness, and allows for robust, scalable, and fault-tolerant background processing.

### 2.3. Strategy Pattern for Pluggable Components
- **Description**: For components like vector databases, embedding models, and rerankers, the system defines a common interface (a "strategy"). Concrete implementations for different providers (e.g., `Pinecone`, `Milvus`, `OpenAIEmbedder`, `CohereReranker`) can be created and swapped out at runtime via configuration.
- **Rationale**: This makes the system highly extensible and avoids vendor lock-in. It allows users to easily adapt the system to their existing infrastructure and preferences.

### 2.4. Two-Stage OCR for Efficiency (Dynamic OCR)
- **Description**: This is a specialized pattern for handling images and tables within documents.
    1.  **Stage 1 (Fast Path)**: A fast, low-cost local OCR engine (e.g., PaddleOCR) is used for all images to quickly extract plain text.
    2.  **Stage 2 (Quality Path)**: A heuristic analysis is performed on the extracted text. If it looks like a table, the *original image* is sent to a more powerful, but slower and more expensive, VLM-based OCR service (e.g., Nanonets) to extract structured data.
- **Rationale**: This pattern optimizes for both cost and performance. It avoids using expensive resources on simple text-based images while ensuring that complex, high-value content like tables is processed with the highest possible quality.

## 3. Data Flow: Document Ingestion
1.  **Upload**: User uploads a document via the HTTP API to `ragx-server`.
2.  **Dispatch**: `ragx-server` saves the file to a temporary location (or object store) and creates a parsing job in the task queue.
3.  **Parse**: A `docreader` worker picks up the job, retrieves the file, and performs deep parsing (including applying the Two-Stage OCR pattern).
4.  **Chunk**: The extracted text is split into smaller, semantically meaningful chunks.
5.  **Embed & Index**: The chunks are passed to the configured embedding model. The resulting vectors, along with the chunk metadata, are stored in the configured vector database.
6.  **Status Update**: The status of the document is updated in the main database to "Processed".
