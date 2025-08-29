# API Key Authentication Example

This document shows how to use the new API key authentication feature in Ollama.

## Configuration

Set the following environment variables:

```bash
# Enable authentication
export OLLAMA_AUTH=true

# Set valid API keys (comma-separated)
export OLLAMA_API_KEYS="your-secret-key-1,another-key-2,dev-key-123"
```

## Usage Examples

### With curl (Bearer token format)
```bash
# This will work
curl -H "Authorization: Bearer your-secret-key-1" \
     -d '{"model": "llama2", "prompt": "Hello!"}' \
     http://localhost:11434/api/generate

# This will also work (without Bearer prefix)
curl -H "Authorization: your-secret-key-1" \
     -d '{"model": "llama2", "prompt": "Hello!"}' \
     http://localhost:11434/api/generate
```

### With HTTP client libraries

#### Python (requests)
```python
import requests

headers = {
    "Authorization": "Bearer your-secret-key-1",
    "Content-Type": "application/json"
}

data = {
    "model": "llama2", 
    "prompt": "Hello!"
}

response = requests.post(
    "http://localhost:11434/api/generate",
    headers=headers,
    json=data
)
```

#### JavaScript (fetch)
```javascript
const response = await fetch('http://localhost:11434/api/generate', {
  method: 'POST',
  headers: {
    'Authorization': 'Bearer your-secret-key-1',
    'Content-Type': 'application/json'
  },
  body: JSON.stringify({
    model: 'llama2',
    prompt: 'Hello!'
  })
});
```

### Version endpoint (no auth required)
```bash
# This works even with auth enabled
curl http://localhost:11434/api/version
```

## Error Responses

### Missing API key
```json
{
  "error": "authorization header required"
}
```

### Invalid API key
```json
{
  "error": "invalid API key"
}
```

### Auth enabled but no keys configured
```json
{
  "error": "authentication required but no API keys configured"
}
```

## Backward Compatibility

- When `OLLAMA_AUTH=false` or unset, all endpoints work without authentication (default behavior)
- When `OLLAMA_AUTH=true` but `OLLAMA_API_KEYS` is empty, all requests are denied except `/api/version`
- The `/api/version` endpoint is always accessible regardless of authentication settings

## Security Notes

- Store API keys securely (environment variables, secret management systems)
- Use HTTPS in production to protect API keys in transit
- Rotate API keys regularly
- Consider using different keys for different clients or environments