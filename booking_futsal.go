package main

import "fmt"

func main() {
	var namaPemesan, namaBatal, menu, input string
	var pilihSlot, durasi, maksDurasi, terisi, jumlahBatal, n int
	var hargaPerJam, totalBayar, uangBayar, totalPendapatan = 1000000.0, 0.0, 0.0, 0.0
	var pemesan18, pemesan19, pemesan20 = "Tersedia", "Tersedia", "Tersedia"
	var batal, validAngka, selesaiBatal bool
	for menu != "5" {
		fmt.Print("\n=== Sistem Booking Lapangan Futsal ===\n1. Lihat Jadwal & Harga\n2. Pesan Lapangan\n3. Batalkan Pesanan\n4. Laporan\n5. Keluar\nPilih menu (1-5): ")
		n, _ = fmt.Scan(&menu)
		if n == 0 {
			menu = "5"
		}
		if menu == "1" {
			fmt.Printf("\nTarif sewa: Rp %.2f / jam\n1. Jam 18.00-19.00: %s\n2. Jam 19.00-20.00: %s\n3. Jam 20.00-21.00: %s\n", hargaPerJam, pemesan18, pemesan19, pemesan20)
		} else if menu == "2" {
			if terisi == 3 {
				fmt.Println("\nMaaf, seluruh jadwal sudah penuh.")
			} else {
				batal, namaPemesan, pilihSlot, durasi = false, "", 0, 0
				for (namaPemesan == "" || namaPemesan == "Tersedia") && !batal {
					fmt.Print("\n(Ketik 0 kapan saja untuk batal)\nNama pemesan (1 kata): ")
					n, _ = fmt.Scan(&namaPemesan)
					if n == 0 || namaPemesan == "0" {
						batal = true
					} else if namaPemesan == "Tersedia" {
						fmt.Println("Nama tidak boleh \"Tersedia\".")
					}
				}
				for pilihSlot == 0 && !batal {
					fmt.Printf("\n1. Jam 18.00-19.00: %s\n2. Jam 19.00-20.00: %s\n3. Jam 20.00-21.00: %s\nPilih jam mulai (1-3): ", pemesan18, pemesan19, pemesan20)
					n, _ = fmt.Scan(&input)
					if n == 0 || input == "0" {
						batal = true
					} else if (input == "1" && pemesan18 == "Tersedia") || (input == "2" && pemesan19 == "Tersedia") || (input == "3" && pemesan20 == "Tersedia") {
						pilihSlot = int(input[0] - '0')
					} else {
						fmt.Println("Pilihan tidak valid atau slot sudah dipesan.")
					}
				}
				maksDurasi = 1
				if pilihSlot == 1 && pemesan19 == "Tersedia" && pemesan20 == "Tersedia" {
					maksDurasi = 3
				} else if (pilihSlot == 1 && pemesan19 == "Tersedia") || (pilihSlot == 2 && pemesan20 == "Tersedia") {
					maksDurasi = 2
				}
				for durasi == 0 && !batal {
					fmt.Printf("Durasi maksimal %d jam. Masukkan durasi: ", maksDurasi)
					n, _ = fmt.Scan(&input)
					if n == 0 || input == "0" {
						batal = true
					} else if (input == "1" || input == "2" || input == "3") && int(input[0]-'0') <= maksDurasi {
						durasi = int(input[0] - '0')
					} else {
						fmt.Println("Durasi tidak valid atau melebihi jam tutup / jadwal terisi.")
					}
				}
				if !batal {
					totalBayar, uangBayar = hargaPerJam*float64(durasi), 0
					fmt.Printf("\n--- RINCIAN ---\nPemesan: %s | Waktu: %d.00-%d.00 | Total: Rp %.2f\n", namaPemesan, 17+pilihSlot, 17+pilihSlot+durasi, totalBayar)
					for uangBayar < totalBayar && !batal {
						fmt.Print("Uang bayar (tanpa titik/koma, 0 batal): Rp ")
						n, _ = fmt.Scan(&input)
						if n == 0 || input == "0" {
							batal = true
						} else {
							validAngka, uangBayar = len(input) > 0 && len(input) <= 12, 0
							for i := 0; i < len(input) && validAngka; i++ {
								if input[i] >= '0' && input[i] <= '9' {
									uangBayar = uangBayar*10 + float64(input[i]-'0')
								} else {
									validAngka = false
								}
							}
							if !validAngka {
								uangBayar = 0
								fmt.Println("Input harus angka bulat positif (maks 12 digit).")
							} else if uangBayar == 0 {
								batal = true
							} else if uangBayar < totalBayar {
								fmt.Println("Maaf, uang bayar kurang.")
							}
						}
					}
				}
				if batal {
					fmt.Println("Pemesanan dibatalkan.")
				} else {
					for i := pilihSlot; i < pilihSlot+durasi; i++ {
						if i == 1 {
							pemesan18 = namaPemesan
						} else if i == 2 {
							pemesan19 = namaPemesan
						} else {
							pemesan20 = namaPemesan
						}
					}
					terisi, totalPendapatan = terisi+durasi, totalPendapatan+totalBayar
					fmt.Printf("Pembayaran Berhasil! Kembalian: Rp %.2f\n", uangBayar-totalBayar)
				}
			}
		} else if menu == "3" {
			if terisi == 0 {
				fmt.Println("\nTidak ada pesanan yang dapat dibatalkan.")
			} else {
				selesaiBatal = false
				for !selesaiBatal {
					fmt.Printf("\n1. Jam 18.00-19.00: %s\n2. Jam 19.00-20.00: %s\n3. Jam 20.00-21.00: %s\nSlot dibatalkan (1-3, 0 kembali): ", pemesan18, pemesan19, pemesan20)
					n, _ = fmt.Scan(&input)
					if n == 0 || input == "0" {
						selesaiBatal = true
					} else if (input == "1" && pemesan18 != "Tersedia") || (input == "2" && pemesan19 != "Tersedia") || (input == "3" && pemesan20 != "Tersedia") {
						fmt.Print("Nama pemesan untuk verifikasi (0 kembali): ")
						n, _ = fmt.Scan(&namaBatal)
						if n == 0 || namaBatal == "0" {
							selesaiBatal = true
						} else if (input == "1" && pemesan18 == namaBatal) || (input == "2" && pemesan19 == namaBatal) || (input == "3" && pemesan20 == namaBatal) {
							if input == "1" {
								pemesan18 = "Tersedia"
							} else if input == "2" {
								pemesan19 = "Tersedia"
							} else {
								pemesan20 = "Tersedia"
							}
							terisi, totalPendapatan, jumlahBatal = terisi-1, totalPendapatan-hargaPerJam, jumlahBatal+1
							fmt.Printf("Slot %s dibatalkan. Refund: Rp %.2f\n", input, hargaPerJam)
							selesaiBatal = true
						} else {
							fmt.Println("Pembatalan gagal: nama tidak cocok.")
						}
					} else {
						fmt.Println("Nomor slot tidak valid atau slot masih kosong.")
					}
				}
			}
		} else if menu == "4" {
			fmt.Printf("\n=== LAPORAN ===\nJam terisi: %d | Kosong: %d | Batal: %d | Pendapatan: Rp %.2f\n", terisi, 3-terisi, jumlahBatal, totalPendapatan)
		} else if menu == "5" {
			fmt.Println("Terima kasih telah menggunakan layanan booking lapangan futsal kami!")
		} else {
			fmt.Println("Pilihan menu tidak valid (1-5).")
		}
	}
}
