# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project Overview

Ollama is a lightweight, extensible framework for running large language models locally. It provides:

- A REST API for model interaction
- Command-line interface for model management
- Support for multiple hardware backends (CPU, CUDA, Metal, ROCm)
- Model quantization and conversion tools
- Template system for different model types

## Development Commands

### Building and Running

**Quick development setup:**
```bash
go run . serve
```

**Full build (with GPU acceleration):**
```bash
# Configure build
cmake -B build

# Build project
cmake --build build

# Run Ollama
go run . serve
```

**Platform-specific builds:**
- macOS (Intel): Requires CMake
- Windows: Requires Visual Studio 2022 + CMake
- Linux: CMake + optional GPU libraries
- Windows ARM: Use `go run` or `go build` only (no cmake)

### Testing

```bash
# Run all tests
go test ./...

# Run tests with synctest (Go 1.24)
GOEXPERIMENT=synctest go test ./...
```

### Docker

```bash
# Standard build
docker build .

# ROCm build
docker build --build-arg FLAVOR=rocm .
```

### Vendor Sync

```bash
# Sync with upstream llama.cpp
make -f Makefile.sync sync

# Apply patches
make -f Makefile.sync apply-patches
```

## Architecture

### Core Components

- **`main.go`**: Entry point and CLI setup
- **`server/`**: HTTP API server, model management, and routing
- **`llm/`**: Platform-specific LLM backends and memory management
- **`llama/`**: llama.cpp integration and Go bindings
- **`ml/backend/`**: Machine learning backend abstraction layer
- **`convert/`**: Model format conversion (safetensors, torch, etc.)
- **`runner/`**: Model execution runners (llamarunner, ollamarunner)

### Key Directories

- **`api/`**: Client SDK and type definitions
- **`cmd/`**: CLI commands and interactive features
- **`model/`**: Model architectures, tokenization, and text processing
- **`template/`**: Chat templates for different model types
- **`discover/`**: GPU and hardware detection
- **`auth/`**: Authentication handling
- **`progress/`**: Progress bars and UI components

### Hardware Acceleration

- **CPU**: Pure Go implementation with optimizations
- **CUDA**: NVIDIA GPU support via CUDA toolkit
- **Metal**: Apple Silicon GPU acceleration (macOS)
- **ROCm**: AMD GPU support (Linux/Windows)
- **GGML**: Core tensor operations library

Library detection paths:
- `./lib/ollama` (Windows)
- `../lib/ollama` (Linux)  
- `.` (macOS)
- `build/lib/ollama` (development)

## Model Support

### Supported Architectures

- **Llama** family (1, 2, 3.x, 4): `model/models/llama/`, `model/models/llama4/`
- **Gemma** series: `model/models/gemma2/`, `model/models/gemma3/`
- **Qwen**: `model/models/qwen2/`, `model/models/qwen25vl/`
- **Mistral**: `model/models/mistral3/`
- **Multimodal**: Vision support in llama4, mllama, qwen25vl

### Model Format Support

- **GGUF**: Native format via `fs/gguf/`
- **Safetensors**: Conversion via `convert/reader_safetensors.go`
- **PyTorch**: Conversion via `convert/reader_torch.go`

## API Structure

### REST API (`server/routes.go`)

- `/api/generate`: Single completion
- `/api/chat`: Chat conversations  
- `/api/create`: Model creation
- `/api/pull`: Model download
- `/api/push`: Model upload
- `/api/delete`: Model deletion
- `/api/list`: List models
- `/api/show`: Model information

### OpenAI Compatibility

OpenAI-compatible endpoints in `openai/openai.go`

## Development Guidelines

### Commit Message Format

```
<package>: <short description>
```

Examples:
- `llm: add support for new quantization method`
- `server: fix model loading race condition`
- `convert: support gemma2 architecture`

### Testing Strategy

- Unit tests alongside implementation files
- Integration tests in `integration/`
- Performance tests for model operations
- Cross-platform compatibility testing

### Code Organization

- Follow Go package conventions
- Platform-specific code uses build tags
- Hardware acceleration in separate packages
- Model-specific logic in `model/models/`

## Common Patterns

### Error Handling

Ollama uses structured error types in `types/errtypes/` for consistent error reporting across the API.

### Concurrency

- `golang.org/x/sync` for coordination
- Context-aware operations throughout
- Careful resource management for GPU memory

### Model Loading

Models are loaded through the `server/model.go` abstraction, which handles:
- Format detection and conversion
- Memory allocation and optimization  
- Hardware backend selection
- Template application

This architecture allows Ollama to efficiently run various LLM architectures locally while maintaining a simple user interface.