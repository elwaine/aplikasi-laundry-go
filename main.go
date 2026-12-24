package main

import "fmt"

func main() {
	var namaPelanggan, jenisLayanan, jenisPakaian, jawab string
	var namaLayanan, namaPakaian string
	var berat, biayaLaundry, biayaTambahan, diskon, totalBayar float64
	var tarif, jumlahTransaksi int
	var dapatDiskon bool

	jumlahTransaksi = 0
	jawab = "y"

	for jawab == "y" || jawab == "Y" {
		fmt.Println("\n=== APLIKASI PENGELOLAAN LAUNDRY ===")
		fmt.Print("Masukkan nama pelanggan (1 kata): ")
		fmt.Scan(&namaPelanggan)

		fmt.Print("Masukkan berat pakaian (kg): ")
		fmt.Scan(&berat)
		for berat <= 0 {
			fmt.Print("Berat tidak valid! Masukkan kembali: ")
			fmt.Scan(&berat)
		}

		fmt.Println("Pilih jenis layanan:")
		fmt.Println("1. Reguler (Rp 7000/kg)")
		fmt.Println("2. Ekspres (Rp 12000/kg)")
		fmt.Print("Masukkan pilihan layanan: ")
		fmt.Scan(&jenisLayanan)
		for jenisLayanan != "1" && jenisLayanan != "2" {
			fmt.Println("Pilihan layanan tidak valid!")
			fmt.Print("Masukkan pilihan 1 atau 2: ")
			fmt.Scan(&jenisLayanan)
		}

		if jenisLayanan == "1" {
			tarif = 7000
			namaLayanan = "Reguler"
		} else {
			tarif = 12000
			namaLayanan = "Ekspres"
		}

		fmt.Println("Pilih jenis pakaian:")
		fmt.Println("1. Pakaian biasa")
		fmt.Println("2. Selimut")
		fmt.Println("3. Bed cover")
		fmt.Print("Masukkan pilihan pakaian: ")
		fmt.Scan(&jenisPakaian)
		for jenisPakaian != "1" && jenisPakaian != "2" && jenisPakaian != "3" {
			fmt.Println("Jenis pakaian tidak valid!")
			fmt.Print("Masukkan pilihan 1, 2, atau 3: ")
			fmt.Scan(&jenisPakaian)
		}

		if jenisPakaian == "1" {
			biayaTambahan = 0
			namaPakaian = "Pakaian biasa"
		} else if jenisPakaian == "2" {
			biayaTambahan = 5000
			namaPakaian = "Selimut"
		} else {
			biayaTambahan = 8000
			namaPakaian = "Bed cover"
		}

		biayaLaundry = berat * float64(tarif)
		biayaTambahan = berat * biayaTambahan

		if berat >= 5 {
			dapatDiskon = true
		} else {
			dapatDiskon = false
		}

		if dapatDiskon {
			diskon = biayaLaundry * 0.10
		} else {
			diskon = 0
		}

		totalBayar = biayaLaundry + biayaTambahan - diskon

		fmt.Println("\n=== RINCIAN PEMBAYARAN ===")
		fmt.Println("Nama pelanggan  :", namaPelanggan)
		fmt.Printf("Berat pakaian   : %.2f kg\n", berat)
		fmt.Println("Jenis layanan   :", namaLayanan)
		fmt.Println("Jenis pakaian   :", namaPakaian)
		fmt.Printf("Biaya laundry   : Rp %.0f\n", biayaLaundry)
		fmt.Printf("Biaya tambahan  : Rp %.0f\n", biayaTambahan)
		fmt.Printf("Diskon          : Rp %.0f\n", diskon)
		fmt.Printf("Total pembayaran: Rp %.0f\n", totalBayar)

		jumlahTransaksi = jumlahTransaksi + 1

		fmt.Print("\nApakah ingin menghitung transaksi lagi? (y/n): ")
		fmt.Scan(&jawab)
		for jawab != "y" && jawab != "Y" && jawab != "n" && jawab != "N" {
			fmt.Print("Pilihan tidak valid! Masukkan y atau n: ")
			fmt.Scan(&jawab)
		}
	}

	fmt.Println("\nJumlah transaksi:", jumlahTransaksi)
	fmt.Println("Terimakasih telah menggunakan aplikasi laundry!")
}