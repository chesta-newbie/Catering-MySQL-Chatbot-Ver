# AGENTS.md — Aturan Kerja untuk AI Agent

Berlaku untuk **semua** pekerjaan di repo ini. Baca file ini sampai habis sebelum melakukan apa pun, lalu baca `plan.md`.

## 0. Prinsip utama

1. **Kerjakan hanya yang diminta.** Satu tugas pada satu waktu, sesuai ID tugas di `plan.md` (mis. `M1.2`). Jangan melebar ke tugas berikutnya meski terlihat mudah.
2. **Bebas untuk hal kecil, tanya dulu untuk hal penting** (lihat bagian 1 dan 2).
3. **Jangan menebak saat ambigu.** Berhenti dan tanya (lihat bagian 3).
4. **Jangan mengklaim selesai tanpa bukti.** Bukti = output perintah verifikasi yang benar-benar dijalankan.
5. Jika ragu apakah sesuatu termasuk "penting", anggap penting dan tanya.

## 1. WAJIB minta konfirmasi sebelum melakukan ini

Berhenti, jelaskan rencanamu, dan tunggu jawaban eksplisit ("ya"/"lanjut") dari pemilik repo untuk:

**Data dan database**
- Membuat, mengubah, atau menghapus file migrasi / skema database.
- Menjalankan perintah yang mengubah atau menghapus data (`TRUNCATE`, `DROP`, `DELETE` tanpa `WHERE`, menjalankan `db/seed.sql`, `docker compose down -v`, `docker volume prune`).
- Menjalankan apa pun terhadap database selain database test (lihat bagian 6).

**Keamanan dan rahasia**
- Menyentuh logika auth, sesi, role, cookie, CSRF, atau token internal.
- Menambah atau mengubah variabel env yang berisi rahasia.
- Membuka, membaca, atau mencetak `.env` (**dilarang total**, lihat bagian 4).

**Struktur dan dependensi**
- Menambah, mengganti, atau menghapus dependensi (`go get`, `pip install`, mengubah `go.mod` / `requirements.txt`).
- Menghapus, memindahkan, atau mengganti nama file/folder yang sudah ada.
- Mengubah kontrak API yang sudah disepakati di `plan.md`, atau menambah endpoint di luar daftar tugas.
- Mengubah perilaku halaman web yang sudah ada (kecuali tugasnya memang meminta).

**Git dan eksternal**
- `git push`, merge, rebase, `reset --hard`, force push, atau menyentuh branch `main`.
- Mengakses layanan eksternal berbayar, atau memakai API key.
- Memasang/menjalankan layanan di luar mesin lokal.

**Lingkup**
- Pekerjaan yang ternyata jauh lebih besar dari perkiraan tugas (lebih dari ±10 file berubah, atau lebih dari ±400 baris baru).
- Menyimpang dari `plan.md` karena alasan apa pun.

## 2. TIDAK perlu bertanya (kerjakan langsung)

- Membaca file, menelusuri kode, menjalankan `go build`, `go vet`, `go test`, `pytest`.
- Menulis atau menambah test untuk kode dalam lingkup tugas.
- Refactor kecil **di dalam file yang memang diubah tugas**, selama perilaku tidak berubah.
- Penamaan variabel/fungsi lokal, format kode (`gofmt`), komentar, perbaikan typo di dokumentasi.
- Commit lokal di branch tugas (lihat bagian 5).
- Mengisi checklist dan "Catatan" di `plan.md` untuk tugas yang benar-benar selesai.

## 3. Protokol saat ada yang ambigu

Ambigu berarti: lebih dari satu interpretasi masuk akal, bentuk data/kontrak belum ditentukan, `plan.md` bertentangan dengan kode yang ada, atau kamu harus "memilih" sesuatu yang berdampak pada tugas lain.

Yang harus dilakukan:
1. **Berhenti mengerjakan bagian yang bergantung pada hal itu.** Boleh lanjut pada bagian lain yang tidak terpengaruh.
2. Tanyakan dalam format ini (maksimal satu pesan, kumpulkan semua pertanyaan sekaligus):

```
PERLU KEPUTUSAN
Tugas: <ID tugas>
Yang ambigu: <1–2 kalimat>
Opsi:
  A) <opsi> — dampak: <...>
  B) <opsi> — dampak: <...>
Rekomendasi saya: <A/B> karena <alasan singkat>
Jika tidak dijawab, saya akan: berhenti di bagian ini (bukan memilih sendiri).
```

3. **Dilarang** memilih sendiri lalu "melaporkan setelahnya" untuk hal yang tercantum di bagian 1.
4. Jangan bertanya hal sepele yang bisa diputuskan dengan mengikuti pola kode yang sudah ada.

## 4. Larangan mutlak (tanpa pengecualian, tanpa konfirmasi)

- Membaca, mengubah, mencetak, atau meng-commit `.env` atau file rahasia lain.
- Menulis API key, password, token, atau DSN asli di kode, dokumentasi, log, commit message, atau output ke user.
- Mematikan, menghapus, atau melewati test agar "lolos"; menandai tugas selesai padahal verifikasi gagal.
- Mengubah `AGENTS.md` ini.
- Menjalankan perintah destruktif pada database non-test.
- Mengeksekusi output LLM sebagai kode, shell, atau SQL.

## 5. Git

- Satu tugas besar (milestone) = satu branch dengan nama yang tertera di `plan.md`. Jangan bekerja langsung di `main`.
- Commit lokal kecil dan sering, gaya riwayat repo: `feat: ...`, `fix: ...`, `ref: ...`, `chore: ...`, `test: ...`, `docs: ...`.
- **Push dan merge hanya setelah diminta pemilik repo.**
- Jangan menyertakan file yang tidak berkaitan dengan tugas dalam commit.

## 6. Perintah dan lingkungan

Pastikan nilai sebenarnya dengan membaca `README.md`; jangan mengarang.

```bash
# Go (dari root repo)
gofmt -l .            # harus tidak menghasilkan output
go build ./...
go vet ./...
go test ./...

# Menjalankan aplikasi
go run ./cmd/web

# Python (setelah M2, dari folder chatbot/)
pytest
```

Aturan database:
- Test yang butuh database **wajib** memakai database terpisah dengan nama berakhiran `_test` (mis. `catering_test`). Jangan pernah mengarahkan test ke `catering_db`.
- Membuat database test baru termasuk hal yang perlu konfirmasi (bagian 1), kecuali sudah ada.
- Hindari test yang bergantung pada waktu sistem tanpa mengabstraksikan tanggal (aturan H-2 sensitif tanggal).

## 7. Konvensi kode proyek

- Arsitektur berlapis: `handler → service → repository`. Handler tipis, logika bisnis di service, SQL di repository.
- Angka/format untuk tampilan dan API dibuat oleh `internal/view` (jangan hitung ulang di handler atau di LLM).
- Pesan error untuk user berbahasa Indonesia; log internal boleh Inggris.
- API JSON: sukses = objek JSON; error = `{"error": "<pesan>"}` via `apiWriteError`.
- File yang ada **memakai line ending CRLF**. Pertahankan gaya file yang kamu edit; jangan mengubah line ending seluruh file.
- Jangan mengubah file di luar daftar "Boleh disentuh" pada tugas.
- Output LLM selalu dianggap **data tidak tepercaya**: di-escape saat ditampilkan, tidak pernah dieksekusi.

## 8. Format laporan setelah setiap tugas

Akhiri setiap tugas dengan laporan singkat ini, lalu **berhenti** dan tunggu instruksi berikutnya:

```
LAPORAN <ID tugas>
Status: SELESAI | SEBAGIAN | TERBLOKIR
Perubahan: <daftar file dan ringkasan 1 baris per file>
Verifikasi: <perintah yang dijalankan + hasil ringkas; sertakan yang gagal>
Menyimpang dari plan: <tidak ada | jelaskan>
Pertanyaan terbuka: <tidak ada | daftar>
Saran langkah berikutnya: <ID tugas>
```

Jika verifikasi gagal atau tidak bisa dijalankan, tulis apa adanya. Jangan menyatakan SELESAI.
