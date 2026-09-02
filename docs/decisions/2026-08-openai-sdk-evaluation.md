# Keputusan Evaluasi Teknologi: OpenAI SDK vs Direct HTTP

## Ringkasan Keputusan
* **Teknologi Terpilih:** OpenAI SDK (`github.com/openai/openai-go/v3`)
* **Status:** EVALUATE / FURTHER VALIDATION
* **Tanggal:** Agustus 2026

## Alasan Pemilihan
Berdasarkan hasil pengujian *Proof of Concept* (PoC), penggunaan OpenAI SDK dipilih karena:
1. Menyediakan *client abstraction* yang membuat kode backend Golang jauh lebih bersih.
2. Mengurangi jumlah kode *boilerplate* secara signifikan dibanding harus menulis *raw HTTP request* dan *JSON parsing* secara manual.
3. Memudahkan pengelolaan *conversation history* untuk fitur chatbot interaktif.