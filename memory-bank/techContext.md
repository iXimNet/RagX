# Technical Context: RagX

## 1. Core Technologies

### `ragx-server` (Backend)
- **Language**: Go (Golang)
  - **Why**: Excellent for building high-performance, concurrent network services. Statically typed for maintainability.
- **Web Framework**: Gin
  - **Why**: Lightweight, fast, and has a robust middleware ecosystem.
- **Task Queue**: Asynq
  - **Why**: A simple, reliable, and efficient distributed task queue for Go, backed by Redis.
- **Configuration**: Viper
  - **Why**: A complete configuration solution for Go applications, supporting multiple formats and environment variables.
- **Dependency Injection**: `go.uber.org/dig`
  - **Why**: A reflection-based dependency injection container that helps manage dependencies and promotes clean architecture.

### `docreader` (Document Parsing Service)
- **Language**: Python
  - **Why**: The de facto language for data science and machine learning, with an extensive ecosystem of libraries for document processing (e.g., PyMuPDF, python-docx) and ML (e.g., PaddlePaddle, Transformers).
- **OCR Engine (Default)**: PaddleOCR
  - **Why**: A powerful, open-source OCR toolkit that can be run locally, ensuring data privacy and low cost.
- **VLM / Advanced OCR**: Configurable (e.g., Nanonets)
  - **Why**: To handle complex tasks like table extraction from images, the system can be configured to use external, powerful Vision-Language Models via API calls.
- **Communication**: gRPC
  - **Why**: A high-performance, language-agnostic RPC framework for communication between `ragx-server` and `docreader`. Protobuf definitions ensure a clear, strongly-typed contract between services.

## 2. Development and Deployment
- **Containerization**: Docker and Docker Compose
  - **Why**: To ensure a consistent development environment and simplify deployment. A `docker-compose.yml` file will be provided to spin up the entire application stack (backend, docreader, Redis, etc.) with a single command.
- **Build/CI**: (To be defined) A CI/CD pipeline (e.g., using GitHub Actions) will be set up to automate testing, building Docker images, and deploying the application.

## 3. Key Dependencies & Tools
- **`protoc`**: The Protocol Buffers compiler, used to generate Go and Python code from `.proto` files.
- **`go-migrate`**: (To be considered) For managing database schema migrations in a structured way.
- **`git`**: For version control.

## 4. Technical Constraints & Considerations
- **Performance**: The `docreader` service, especially the PDF-to-image rendering and OCR processes, is computationally intensive. It needs to be provisioned with sufficient CPU and memory resources.
- **Extensibility**: The "Strategy" design pattern is central to the system's flexibility. When adding new integrations (e.g., a new vector database), developers must adhere to the defined interfaces.
- **Configuration Management**: All sensitive information (API keys, database credentials) must be managed through environment variables or a secrets management system, not hardcoded in the configuration files.
