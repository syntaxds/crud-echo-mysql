# CRUD Echo MySQL

Simple CRUD API using Echo framework and MySQL database.

## Setup

1. Buat database di phpMyAdmin:
   - Buka phpMyAdmin
   - Buat database baru: `crud_echo`

2. Setting database credentials:
   - Buka file `config/database.go`
   - Di bagian `dsn := "root:@tcp..."`
   - Ganti `root:` dengan `username:password` MySQL kamu
   - Kalau MySQL kamu pakai password, misal: `root:rahasia@tcp...`
   - Kalau tidak pakai password (default XAMPP), biarkan `root:@tcp...`

3. Install dependencies:
   ```bash
   go mod tidy
   ```

4. Jalankan aplikasi:
   ```bash
   go run main.go
   ```

5. Server berjalan di: `http://localhost:8081`

## API Endpoints

- GET `/products` - Lihat semua products
- GET `/products/:id` - Lihat product berdasarkan ID
- POST `/products` - Buat product baru
- PUT `/products/:id` - Update product
- DELETE `/products/:id` - Hapus product

## Database Schema

Tabel: `products`
- `id` (uint, primary key, auto increment)
- `name` (string)
- `price` (float64)
- `stock` (int)

Tabel akan otomatis dibuat saat aplikasi dijalankan (auto migrate).
