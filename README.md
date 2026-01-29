# 👨‍🍳 Recipe AI: Your Cooking Assistant

[![Go Version](https://img.shields.io/badge/Go-1.22+-00ADD8?style=for-the-badge&logo=go&logoColor=white)](https://go.dev/)
[![Gemini API](https://img.shields.io/badge/AI-Gemini%202.5%20Flash-orange?style=for-the-badge&logo=google-gemini&logoColor=white)](https://aistudio.google.com/)
[![Tailwind CSS](https://img.shields.io/badge/UI-Tailwind%20CSS-38B2AC?style=for-the-badge&logo=tailwind-css&logoColor=white)](https://tailwindcss.com/)

**Recipe AI** adalah aplikasi web modern yang mengubah bahan-bahan makanan tersisa di kulkas/dapur kamu, menjadi resep masakan yang istimewa. Ditenagai oleh **Gemini 2.5 Flash**, aplikasi ini memberikan saran menu yang cerdas dengan antarmuka yang bersih dan interaktif.

---

## ✨ Fitur Utama

* **🤖 AI Recipe Generation**: Cukup sebutkan bahan yang kamu punya, AI akan meracik langkah-langkah memasaknya.
* **🌓 Seamless Dark Mode**: Dukungan penuh untuk mode gelap dan terang yang nyaman di mata.
* **🫧 Gemini-Style UI**: Layout minimalis dengan *floating input bar* ala asisten AI masa kini.
* **🌀 Smooth Interaction**: Animasi loading yang elegan dan efek *reveal* teks yang halus.
* **📱 Responsive Design**: Tampilan yang optimal baik di desktop maupun perangkat mobile.

---

## 🛠️ Tech Stack

| Komponen | Teknologi |
| :--- | :--- |
| **Language** | [Golang](https://go.dev/) (net/http, html/template) |
| **AI Model** | [Gemini 2.5 Flash](https://aistudio.google.com/) |
| **CSS Framework** | [Tailwind CSS](https://tailwindcss.com/) |
| **Icons** | [Phosphor Icons](https://phosphoricons.com/) |
| **Environment** | [GoDotEnv](https://github.com/joho/godotenv) |

---

## 🚀 Starts

Ikuti langkah-langkah di bawah ini untuk menjalankan project di lokal kamu:

### 1. Clone Repository
```bash
git clone https://github.com/ahmadsyahani/final-recipe-ai.git
cd recipe-ai
```

lalu setelahnya kalian inisialisasi project ini
```bash
go mod init final-recipe-ai
```

### 2. Install Dependencies
```bash
go mod tidy
```
jalankan command ini untuk sinkronisasi otomatis untuk semua library (dependency)

### 3. Konfigurasi API Key
buat file `.env` di root directory dan masukkan API Key Gemini kamu

### ⚠️ Penting untuk Keamanan API Key

Sebelum kamu melakukan `git push` ke repository pribadi kamu, **WAJIB** untuk menyembunyikan file `.env` agar API Key kamu tidak tersebar ke publik.

### Cara Menyiapkan `.gitignore`:
1. Buat file baru bernama `.gitignore` di folder utama (root).
2. Masukkan teks berikut ke dalam file tersebut:
   ```text
   .env
   ```

Cuplikan Code
```bash
GEMINI_API_KEY=your_google_gemini_api_key_here
```
Dapatkan API Key di Google AI Studio.

### 4. Jalankan Aplikasi
```bash
go run main.go
```

Buka browser dan akses `http://localhost:8080.`


