# API Endpoints

Dokumentasi endpoint per service untuk OrderFlow.

## Keterangan Umum

- Base URL lokal: `http://localhost:<port>`
- Prefix endpoint bisnis: `/api/v1`
- Autentikasi: header `Authorization: Bearer <access_token>` (JWT)
- Endpoint internal: header `X-Internal-Token: <token>`; hanya untuk service-to-service dan tidak diekspos melalui Traefik
- Role: `CUSTOMER`, `ADMIN`, `SUPER_ADMIN`
- Health check semua service: `GET /health`

---

## 1. auth-service

Port: `8008` — menangani registrasi, login, refresh token, dan validasi JWT.

| Method | Path | Auth | Untuk apa |
|---|---|---|---|
| POST | `/api/v1/auth/register` | Publik | Mendaftarkan user baru (email, name, password), lalu membuat kredensial di user-service. |
| POST | `/api/v1/auth/login` | Publik | Login dengan email & password, mengembalikan access token + refresh token. |
| POST | `/api/v1/auth/refresh` | Publik (refresh token) | Menukar refresh token dengan pasangan access token baru. |
| GET | `/api/v1/auth/validate` | Bearer token | Memvalidasi access token dan mengembalikan `user_id` serta `role`. |
| GET | `/health` | Publik | Cek status service. |

---

## 2. user-service

Port: `8007` — menyimpan data user dan kredensial; dipanggil auth-service secara internal.

| Method | Path | Auth | Untuk apa |
|---|---|---|---|
| POST | `/api/v1/users/register` | Publik | Membuat user baru dengan role default CUSTOMER. |
| POST | `/internal/users` | Internal token | Membuat user dengan role tertentu (termasuk admin); dipakai auth-service. |
| GET | `/internal/users/by-email/:email` | Internal token | Mengambil kredensial user (hash password + role) berdasarkan email untuk login. |
| GET | `/internal/users/:id/credentials` | Internal token | Mengambil kredensial user berdasarkan ID untuk refresh/validasi token. |
| GET | `/api/v1/users/:id` | JWT + owner | Mengambil profil user; hanya pemilik ID yang boleh akses. |
| GET | `/health` | Publik | Cek status service. |

---

## 3. catalog-service

Port: `8004` — katalog produk (data non-stok) untuk ditampilkan ke pembeli.

| Method | Path | Auth | Untuk apa |
|---|---|---|---|
| POST | `/api/v1/products` | JWT + ADMIN/SUPER_ADMIN | Menambah produk baru ke katalog (nama, deskripsi, harga, gambar, kategori, varian). |
| PUT | `/api/v1/products/:id` | JWT + ADMIN/SUPER_ADMIN | Memperbarui produk katalog dan variannya secara transaksional. |
| GET | `/api/v1/products` | JWT | Menampilkan daftar produk dengan paginasi `?limit=&offset=`. |
| GET | `/api/v1/products/:id` | JWT | Menampilkan detail satu produk beserta variannya. |
| GET | `/health` | Publik | Cek status service. |

---

## 4. inventory-service

Port: `8002` — mengelola stok produk & varian, serta konsumen event `order.created`.

| Method | Path | Auth | Untuk apa |
|---|---|---|---|
| POST | `/api/v1/products` | JWT + ADMIN/SUPER_ADMIN | Membuat produk beserta stok awalnya di inventory. |
| POST | `/api/v1/products/sync` | JWT + ADMIN/SUPER_ADMIN | Upsert produk dan varian dari katalog berdasarkan `catalog_product_id`/`catalog_variant_id`; stok yang ada dipertahankan. |
| GET | `/api/v1/products` | JWT | Menampilkan daftar produk, varian, dan stok dengan paginasi. |
| GET | `/api/v1/products/:id` | JWT | Menampilkan detail produk, varian, dan stoknya. |
| GET | `/internal/products/:id/price` | Internal token | Mengambil harga produk untuk order-service; tidak diekspos melalui Traefik. |
| GET | `/internal/items/price` | Internal token | Mengambil harga berdasarkan `product_id` dan `variant_id`; menolak produk bervarian tanpa `variant_id`. |
| POST | `/api/v1/products/:id/variants` | JWT + ADMIN/SUPER_ADMIN | Menambah varian (SKU, ukuran, warna, harga, stok) pada produk. |
| GET | `/api/v1/variants/:variant_id` | JWT | Menampilkan detail satu varian beserta stoknya. |
| PATCH | `/api/v1/products/:id/stock` | JWT + ADMIN/SUPER_ADMIN | Menyesuaikan stok produk via `quantity_delta` (bisa tambah/kurangi); ditolak untuk produk bervarian. |
| PATCH | `/api/v1/variants/:variant_id/stock` | JWT + ADMIN/SUPER_ADMIN | Menyesuaikan stok varian via `quantity_delta`. |
| POST | `/api/v1/products/:id/allocate-stock` | JWT + ADMIN/SUPER_ADMIN | Memindahkan `unallocated_stock` (stok lama sebelum produk punya varian) ke varian tertentu. |
| GET | `/health` | Publik | Cek status service. |

---

## 5. cart-service

Port: `8005` — keranjang belanja per customer.

| Method | Path | Auth | Untuk apa |
|---|---|---|---|
| GET | `/api/v1/carts/:customer_id` | JWT + owner | Menampilkan isi keranjang milik customer. |
| PUT | `/api/v1/carts/:customer_id/items/:product_id` | JWT + owner | Menambah/mengubah quantity item produk/varian di keranjang (upsert); kirim `variant_id` bila produk bervarian. |
| DELETE | `/api/v1/carts/:customer_id` | JWT + owner | Mengosongkan seluruh keranjang customer. |
| GET | `/health` | Publik | Cek status service. |

---

## 6. order-service

Port: `8001` — membuat dan membaca pesanan; berkomunikasi async dengan inventory dan payment.

| Method | Path | Auth | Untuk apa |
|---|---|---|---|
| POST | `/api/v1/orders` | JWT | Membuat order baru; customer otomatis memakai ID dari token, admin boleh menentukan `customer_id`. |
| GET | `/api/v1/orders` | JWT | Menampilkan daftar order; admin melihat semua, customer hanya miliknya. |
| GET | `/api/v1/orders/:id` | JWT + owner/admin | Menampilkan detail order; customer hanya boleh melihat order miliknya. |
| GET | `/api/v1/orders/:id/status` | JWT + owner/admin | Mengambil status order (`PENDING`, `STOCK_RESERVED`, `COMPLETED`, `FAILED`, `REFUND_REQUESTED`, `REFUNDED`, `CANCELLED`, `EXPIRED`). |
| POST | `/api/v1/orders/:id/refund-request` | JWT + owner | Mengajukan refund untuk order `COMPLETED`; mengubah status menjadi `REFUND_REQUESTED`. |
| POST | `/api/v1/orders/:id/cancel` | JWT + owner/admin | Membatalkan order `PENDING`/`STOCK_RESERVED` dan melepas stok yang direservasi. |
| POST | `/api/v1/orders/:id/return-received` | JWT + ADMIN/SUPER_ADMIN | Menandai barang refund sudah diterima sehingga stok dilepas (untuk refund tanpa restock langsung). |
| GET | `/internal/orders/:id/payment-context` | Internal token | Mengambil customer, total, currency, dan status order untuk payment-service. |
| GET | `/health` | Publik | Cek status service. |

---

## 7. payment-service

Port: `8006` — mencatat pembayaran order dan refund.

| Method | Path | Auth | Untuk apa |
|---|---|---|---|
| POST | `/api/v1/payments` | JWT customer | Membuat pembayaran untuk order `STOCK_RESERVED` (mendukung `idempotency_key`); amount/customer/currency diambil dari order, bukan dari client. `simulate_failure: true` mensimulasikan pembayaran ditolak (HTTP 402) dan memicu pembatalan order + pelepasan stok. |
| GET | `/api/v1/payments?order_id=` | JWT + owner/admin | Menampilkan pembayaran berdasarkan order; customer hanya boleh melihat miliknya. |
| GET | `/api/v1/payments/:id` | JWT + owner/admin | Menampilkan detail pembayaran; customer hanya boleh melihat miliknya. |
| POST | `/api/v1/payments/:id/refund` | JWT + ADMIN/SUPER_ADMIN | Refund hanya boleh dilakukan bila order berstatus `REFUND_REQUESTED`. Body `{"restock_items": true}` mengembalikan barang ke stok saat refund; `false` menunda restock sampai `/orders/:id/return-received`. |
| GET | `/health` | Publik | Cek status service. |

---

## 8. notification-service

Port: `8003` — mencatat notifikasi dari event `order.status.updated`.

| Method | Path | Auth | Untuk apa |
|---|---|---|---|
| GET | `/api/v1/notifications` | JWT + ADMIN/SUPER_ADMIN | Menampilkan daftar notifikasi dengan paginasi. |
| GET | `/api/v1/notifications/:id` | JWT + ADMIN/SUPER_ADMIN | Menampilkan detail satu notifikasi. |
| GET | `/health` | Publik | Cek status service. |
