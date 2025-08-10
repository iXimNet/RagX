# Active Context: RagX

**Last Updated**: 2025-08-10

## 1. Current Focus
The primary focus is the initial refactoring and setup of the `RagX` project. This involves cleaning the codebase, establishing the new architecture, and setting up the foundational documentation (the Memory Bank).

## 2. Recent Changes
- **Project Renamed**: The project has been officially renamed from `WeKnora` to `RagX`.
- **Codebase Cleanup**: A significant number of non-core files and modules have been removed from the original project.
- **Git Repository Initialized**: The old Git history has been wiped, and a new, clean repository has been created.
- **Go Module Path Updated**: All Go import paths have been updated from `github.com/Tencent/WeKnora` to `RagX`.
- **Protobuf Regeneration**: The gRPC and Protobuf files for the `docreader` service have been regenerated to align with the new module path.
- **README Updated**: The main `README.md` has been rewritten to reflect the new project vision and architecture.
- **Memory Bank Created**: This set of documentation has been created to serve as the single source of truth for the project's context and history.

## 3. Next Steps
1.  **Complete Memory Bank**: Finalize all the core documents in the `/memory-bank` directory, including `progress.md`.
2.  **Commit Memory Bank**: Add and commit the newly created Memory Bank to the Git repository.
3.  **Begin Phase 2 (Core Service Refactoring)**:
    *   Start by simplifying the `internal` directory, removing any remaining legacy code that doesn't serve the core RAG mission.
    *   Refactor the `cmd/server/main.go` to remove unused dependencies and services.
    *   Begin designing and implementing the new, simplified API endpoints in `internal/router/router.go`.

## 4. Key Decisions and Insights
- **Refactoring over Greenfield**: The decision was made to refactor the existing `WeKnora` codebase rather than starting from scratch. This allows us to leverage the mature and powerful `docreader` service, which is a key asset.
- **Memory Bank is Critical**: Given the project's fresh start and the reset of its history, this Memory Bank is the most critical piece of documentation. It must be kept up-to-date to ensure continuity and a shared understanding across the team.
- **`docreader` is the Core Asset**: The analysis of the `docreader` service revealed its sophisticated capabilities, especially in multimodal and table processing. The new architecture is designed to showcase and build upon this strength.
