```markdown
# Manajemen Keamanan & API Key

## Kebijakan Keamanan Kredensial
Untuk mencegah kebocoran data rahasia (*secret exposure*) pada repositori publik (seperti GitHub), aturan berikut wajib diterapkan dalam project ini:

1. **Penggunaan Environment Variable:** Kunci API tidak boleh ditulis secara langsung (*hardcode*) di dalam *source code* Golang. Kunci harus dibaca melalui `os.Getenv("OPENROUTER_API_KEY")`.
2. **File `.env`:** Seluruh kredensial lokal disimpan di dalam berkas `.env`.
3. **Pengecualian Git (`.gitignore`):** Berkas `.env` wajib didaftarkan di dalam `.gitignore` agar tidak ikut ter-commit ke dalam sistem kontrol versi Git.