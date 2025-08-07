## Operasi yang bisa dipake buat slice

```
fruits[0:2]	[apple, grape]	semua elemen mulai indeks ke-0, hingga sebelum indeks ke-2
fruits[0:4]	[apple, grape, banana, melon]	semua elemen mulai indeks ke-0, hingga sebelum indeks ke-4
fruits[0:0]	[]	menghasilkan slice kosong, karena tidak ada elemen sebelum indeks ke-0
fruits[4:4]	[]	menghasilkan slice kosong, karena tidak ada elemen yang dimulai dari indeks ke-4
fruits[4:0]	[]	error, pada penulisan fruits[a,b] nilai a harus lebih besar atau sama dengan b
fruits[:]	[apple, grape, banana, melon]	semua elemen
fruits[2:]	[banana, melon]	semua elemen mulai indeks ke-2
fruits[:2]	[apple, grape]	semua elemen hingga sebelum indeks ke-2
```

1. Slice itu tipe data reference, jadi jika element diinisialisasi ke child dan element pada parent dirubah maka elemen pada child ikut berubah