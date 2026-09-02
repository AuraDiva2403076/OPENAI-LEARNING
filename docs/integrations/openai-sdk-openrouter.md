# Panduan Integrasi OpenAI SDK dengan OpenRouter di Golang

## Konfigurasi Klien
Untuk menghubungkan OpenAI SDK ke OpenRouter, kita perlu mengubah parameter `BaseURL` agar mengarah ke endpoint OpenRouter, bukan ke server default OpenAI.

## Contoh Potongan Kode (Code Snippet)
Berikut adalah implementasi dasar saat menginisialisasi *client* di dalam project Golang:

```go
package main

import (
	"context"
	"fmt"
	"os"

	"[github.com/joho/godotenv](https://github.com/joho/godotenv)"
	"[github.com/openai/openai-go](https://github.com/openai/openai-go)"
	"[github.com/openai/openai-go/option](https://github.com/openai/openai-go/option)"
)

func main() {
	// Load environment variables
	_ = godotenv.Load()

	// Inisialisasi client OpenAI yang diarahkan ke OpenRouter
	client := openai.NewClient(
		option.WithAPIKey(os.Getenv("OPENROUTER_API_KEY")),
		option.WithBaseURL("[https://openrouter.ai/api/v1](https://openrouter.ai/api/v1)"),
	)

	fmt.Println("OpenAI SDK successfully configured with OpenRouter!")
}