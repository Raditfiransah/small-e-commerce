Langkah:
1. Daftar akun biasa (lewat UI /register atau API):
curl -sX POST localhost:8080/api/v1/auth/register \
  -H 'Content-Type: application/json' \
  -d '{"email":"admin@example.com","name":"Admin","password":"password123"}'
  
2. Ubah role langsung di database:
docker compose exec -T postgres psql -U orderflow -d user_db -c "UPDATE users SET role = 'ADMIN' WHERE email = 'admin@example.com';"
Ganti orderflow jika POSTGRES_USER di .env berbeda.

3. Logout lalu login ulang (role ditanam di JWT saat login, jadi token lama masih CUSTOMER):
curl -sX POST localhost:8080/api/v1/auth/login \
  -H 'Content-Type: application/json' \
  -d '{"email":"admin@example.com","password":"password123"}'