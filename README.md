<h1>
My Bakery
</h1>

### Tech

- `Goravel` : frameowork utama untuk generate web app
- `Tailwindcss` : frameowork css
- `font bunny` : untuk font di app ini
  link : https://fonts.bunny.net/

- `mysql` (mariadb) : database ,
- `jwt` : untuk Athentikasi
  extension : https://github.com/goravel/mysql

### Guard

- `users` : user default
- `admins` : admin yang mengelola user

### Status For Flask message

- success: message jiak berhasil ;
- warning: message jika ada peringatam ;
- error: message jika terjadi suatu error ;
- info: mesage ketikan ada suatu informasi;

### Admin

```bash
# route
/admin

```

- `code_rendem` : code untuk user register ke admin
  Admin bisa mengubahnya ,
  Hanya gunakan saat user register ke admin , untuk mendapatkan id admin

### Other commadn

```bash
# Database
# migrate database jika kosong
./artisan migrate

```

### Poblem

- redirect : documentasinya sedikit doang jadi gak tau penyebabnya apa
  selalu menerima code 500 apa yang salah
- route name : belum tau bagaiman mengguanakn di handle dan html , di docs sangat sedikti info
