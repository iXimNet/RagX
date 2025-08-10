# Product Context: RagX

## 1. Problem Statement
Modern applications increasingly need to answer questions and generate content based on large, private document sets. Building a robust system for this is complex, involving many moving parts: document parsing, data extraction (including from images and tables), text splitting, embedding, indexing, and retrieval-augmented generation.

The original `WeKnora` project was a broad platform with many features. This lack of focus made it difficult to excel in the core RAG tasks. Developers need a streamlined, high-performance service that handles the most difficult parts of the RAG pipeline—specifically, high-quality document ingestion—while remaining flexible enough to integrate with their preferred tools for other parts of the process.

## 2. Vision
RagX aims to be the **industry-leading open-source engine for the "Ingestion" and "Retrieval" phases of the RAG pipeline**. It will provide a reliable, scalable, and easy-to-use service that developers can depend on to build powerful, context-aware AI applications.

## 3. Target Audience
- **AI/ML Engineers and Developers**: Professionals who are building applications that require question-answering or content generation over private data.
- **Enterprise Development Teams**: Teams that need to integrate RAG capabilities into their existing products and workflows.
- **Researchers and Hobbyists**: Individuals exploring the capabilities of RAG and in need of a solid foundation to build upon.

## 4. User Experience Goals
- **For Developers (Primary Users)**:
    - **Simplicity**: The API should be intuitive and easy to learn. Getting started should take minutes, not hours.
    - **Flexibility**: The service should be configurable and allow for easy integration with popular vector databases (e.g., Milvus, Pinecone, Weaviate), embedding models (e.g., from Hugging Face, OpenAI), and reranking models.
    - **Transparency**: The system's behavior, especially during document processing, should be predictable and easy to debug.
- **For Testers (via the Web UI)**:
    - **Functionality**: The UI should provide a straightforward way to upload documents and test the RAG pipeline's output.
    - **Clarity**: The results should be presented clearly, showing the retrieved context and the generated answer.
