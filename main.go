package main

import (
	"bufio"
	"context"
	"fmt"
	"os"
	"strings"

	"github.com/joho/godotenv"
	"github.com/openai/openai-go/v3"
	"github.com/openai/openai-go/v3/option"
	"github.com/openai/openai-go/v3/responses"
)

func main() {

	// Membaca file .env
	err := godotenv.Load()
	if err != nil {
		panic(err)
	}

	// Mengambil API key dari .env
	apiKey := os.Getenv("OPENROUTER_API_KEY")

	// Membuat client OpenAI SDK yang diarahkan ke OpenRouter
	client := openai.NewClient(
		option.WithAPIKey(apiKey),
		option.WithBaseURL("https://openrouter.ai/api/v1"),
	)

	reader := bufio.NewReader(os.Stdin)

	// Menyimpan seluruh percakapan
	var history []string

	fmt.Println("=== Simple AI Chatbot ===")
	fmt.Println("Ketik 'exit' untuk keluar.")

	for {

		fmt.Print("\nKamu: ")

		question, err := reader.ReadString('\n')
		if err != nil {
			fmt.Println("Gagal membaca input:", err)
			continue
		}

		question = strings.TrimSpace(question)

		// Keluar dari program
		if strings.ToLower(question) == "exit" {
			fmt.Println("Chatbot selesai.")
			break
		}

		// Menambahkan pertanyaan user ke history
		history = append(history, "User: "+question)

		// Menggabungkan seluruh history menjadi satu prompt
		prompt := strings.Join(history, "\n")

		// Request ke AI
		ctx := context.Background()

		resp, err := client.Responses.New(ctx, responses.ResponseNewParams{
			Input: responses.ResponseNewParamsInputUnion{
				OfString: openai.String(
					"Berikut adalah percakapan kita sebelumnya:\n\n" +
						prompt +
						"\n\nJawab pertanyaan terakhir user dengan memahami konteks percakapan.",
				),
			},
			Model:           openai.ChatModel("openai/gpt-5"),
			MaxOutputTokens: openai.Int(1000),
		})

		if err != nil {
			fmt.Println("Terjadi error:", err)
			continue
		}

		answer := resp.OutputText()

		// Menyimpan jawaban AI ke history
		history = append(history, "AI: "+answer)

		// Menampilkan jawaban
		fmt.Println("\nAI:", answer)
	}
}