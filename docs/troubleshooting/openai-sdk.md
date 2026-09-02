```markdown
# Catatan Troubleshooting: Integrasi OpenAI SDK

Berikut adalah beberapa kendala yang sering ditemui selama proses praktikum dan cara penyelesaiannya:

* **Kendala 1: Error `API Key missing` atauUnauthorized (401)**
  * *Penyebab:* Variabel lingkungan belum terbaca atau file `.env` belum dimuat dengan benar di awal program.
  * *Solusi:* Pastikan pustaka `github.com/joho/godotenv` sudah di-import dan fungsi `godotenv.Load()` dipanggil sebelum inisialisasi *client*.
* **Kendala 2: Gagal merespons saat riwayat chat bertambah panjang**
  * *Penyebab:* Struktur *array* pesan pada *conversation history* keliru dalam menyusun urutan peran (*role* `user` dan `assistant`).
  * *Solusi:* Pastikan *slice* pesan di-append secara berurutan sesuai format payload chat yang diminta oleh SDK.