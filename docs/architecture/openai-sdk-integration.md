# Arsitektur Integrasi OpenAI SDK pada Backend Golang

## Gambaran Umum
Dokumen ini menjelaskan struktur arsitektur komunikasi antara aplikasi backend berbasis Golang dengan *Large Language Model* (LLM) menggunakan perantara OpenAI SDK dan OpenRouter sebagai *API provider*.

## Alur Komunikasi (Data Flow)
1. **User / Klien** mengirimkan pesan atau prompt melalui endpoint backend Golang.
2. **Backend Golang** menangkap *input* tersebut, lalu memprosesnya ke dalam struktur data yang didukung oleh **OpenAI SDK**.
3. **OpenAI SDK** mengirimkan *request* HTTP terstruktur ke **OpenRouter API** dengan menyertakan kredensial aman dari *environment variable*.
4. **OpenRouter** meneruskan *request* ke model LLM yang dipilih.
5. **Respons LLM** dikembalikan melalui jalur yang sama (OpenRouter -> SDK -> Backend -> User), lengkap dengan dukungan *conversation history* agar konteks percakapan tetap terjaga.