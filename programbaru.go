package main

import "fmt"

func main() {
	var jenis, jamMasuk, menitMasuk, jamKeluar, menitKeluar, durasiJam, durasiMenit, durasi, transaksi int
	var nama, lagi string
	var tarif, biaya, total, diskon, potongan float64

	total = 0
	transaksi = 0

	for {
		fmt.Println("================================")
		fmt.Println("         SISTEM PARKIR")
		fmt.Println("================================")
		fmt.Println("1 = Sepeda")
		fmt.Println("2 = Motor")
		fmt.Println("3 = Mobil")
		fmt.Println("4 = Truk")
		fmt.Println("5 = Bus")

		fmt.Print("Pilih kendaraan: ")
		fmt.Scan(&jenis)

		for jenis < 1 || jenis > 5 {
			fmt.Println("Pilihan salah! Masukkan angka 1-5.")
			fmt.Print("Pilih kendaraan: ")
			fmt.Scan(&jenis)
		}

		if jenis == 1 {
			nama = "Sepeda"
			tarif = 1000
		} else if jenis == 2 {
			nama = "Motor"
			tarif = 2000
		} else if jenis == 3 {
			nama = "Mobil"
			tarif = 5000
		} else if jenis == 4 {
			nama = "Truk"
			tarif = 8000
		} else {
			nama = "Bus"
			tarif = 10000
		}

		// JAM MASUK
		fmt.Println("\n--- JAM MASUK ---")
		fmt.Print("Masukkan jam (0-23): ")
		fmt.Scan(&jamMasuk)

		for jamMasuk < 0 || jamMasuk > 23 {
			fmt.Println("Jam salah! Input ulang.")
			fmt.Print("Masukkan jam (0-23): ")
			fmt.Scan(&jamMasuk)
		}

		fmt.Print("Masukkan menit (0-59): ")
		fmt.Scan(&menitMasuk)

		for menitMasuk < 0 || menitMasuk > 59 {
			fmt.Println("Menit salah! Input ulang.")
			fmt.Print("Masukkan menit (0-59): ")
			fmt.Scan(&menitMasuk)
		}

		// JAM KELUAR
		fmt.Println("\n--- JAM KELUAR ---")
		fmt.Print("Masukkan jam (0-23): ")
		fmt.Scan(&jamKeluar)

		for jamKeluar < 0 || jamKeluar > 23 {
			fmt.Println("Jam salah! Input ulang.")
			fmt.Print("Masukkan jam (0-23): ")
			fmt.Scan(&jamKeluar)
		}

		fmt.Print("Masukkan menit (0-59): ")
		fmt.Scan(&menitKeluar)

		for menitKeluar < 0 || menitKeluar > 59 {
			fmt.Println("Menit salah! Input ulang.")
			fmt.Print("Masukkan menit (0-59): ")
			fmt.Scan(&menitKeluar)
		}

		// HITUNG DURASI
		durasiJam = jamKeluar - jamMasuk
		durasiMenit = menitKeluar - menitMasuk

		if durasiJam < 0 {
			durasiJam = durasiJam + 24
		}

		if durasiMenit < 0 {
			durasiJam = durasiJam - 1
			durasiMenit = durasiMenit + 60
		}

		if durasiJam == 0 && durasiMenit == 0 {
			durasiJam = 1
		}

		durasi = durasiJam

		// HITUNG BIAYA
		biaya = tarif * float64(durasi)

		// SISTEM DISKON
		diskon = 0

		if durasi >= 12 {
			diskon = 0.20
		} else if durasi >= 8 {
			diskon = 0.15
		} else if durasi >= 5 {
			diskon = 0.10
		}

		potongan = biaya * diskon
		biaya = biaya - potongan

		total = total + biaya
		transaksi = transaksi + 1

		// STRUK PARKIR
		// STRUK PARKIR
		fmt.Println("\n================================")
		fmt.Println("          STRUK PARKIR")
		fmt.Println("================================")
		fmt.Println("No Transaksi :", transaksi)
		fmt.Println("--------------------------------")
		fmt.Println("Jenis        :", nama)

		fmt.Println("Jam Masuk    :", jamMasuk, ":", menitMasuk)
		fmt.Println("Jam Keluar   :", jamKeluar, ":", menitKeluar)

		fmt.Println("Durasi       :", durasiJam, "jam", durasiMenit, "menit")

		fmt.Println("--------------------------------")
		fmt.Println("Tarif/Jam    : Rp", tarif)
		fmt.Println("Subtotal     : Rp", tarif*float64(durasi))
		fmt.Println("Diskon       :", diskon*100, "%")
		fmt.Println("Potongan     : Rp", potongan)

		fmt.Println("--------------------------------")
		fmt.Println("TOTAL BAYAR  : Rp", biaya)
		fmt.Println("Status       : LUNAS")
		fmt.Println("================================")
		fmt.Println("   TERIMA KASIH TELAH PARKIR")
		fmt.Println("      HATI-HATI DI JALAN")
		fmt.Println("================================")

		// TRANSAKSI BERIKUTNYA
		fmt.Print("\nKendaraan lagi? (y/n): ")
		fmt.Scan(&lagi)

		for lagi != "y" && lagi != "n" {
			fmt.Println("Input salah! Masukkan y atau n.")
			fmt.Print("Kendaraan lagi? (y/n): ")
			fmt.Scan(&lagi)
		}

		if lagi == "n" {
			break
		}
	}

	// LAPORAN PENDAPATAN
	fmt.Println("\n================================")
	fmt.Println("       LAPORAN PENDAPATAN")
	fmt.Println("================================")
	fmt.Println("Jumlah transaksi :", transaksi)
	fmt.Println("Total pendapatan : Rp", total)
	fmt.Println("================================")
}
