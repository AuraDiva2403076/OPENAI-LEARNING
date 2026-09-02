# Runbook: Penanganan Kegagalan API LLM (Error Handling)

## Skenario Gangguan
Gangguan dapat terjadi ketika OpenRouter *down*, koneksi internet terputus, atau batas kuota token habis.

## Langkah Penanganan (Mitigasi)
1. **Pemeriksaan Error di Kode:** Pastikan setiap pemanggilan fungsi SDK dibungkus dengan pengecekan error Golang standar:
   ```go
   chatCompletion, err := client.Chat.Completions.New(ctx, params)
   if err != nil {
       // Catat error ke log server dan berikan respons yang aman ke user
       fmt.Printf("Gagal menghubungi LLM: %v\n", err)
       return
   }