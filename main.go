package main

import (
	"fmt"
)

func main() {

	var (
		nama, karakter         string
		darah                  float32
		makanan, pilihan, hari int
	)

	fmt.Print("Masukkan namamu: ")
	fmt.Scanln(&nama)
	fmt.Println()

	fmt.Println("Hunter mengumpulkan makanan lebih banyak")
	fmt.Println("Scientist punya teknologi pemulihan darah lebih banyak")
	fmt.Println()

	fmt.Print("Pilih karaktermu (H = Hunter, S = Scientist): ")
	fmt.Scan(&karakter)

	darah = 100.0
	makanan = 5

	fmt.Println("\n=== Island Stranding ===")

	fmt.Println("Nama:", nama)
	fmt.Println("Karakter:", karakter)
	fmt.Println("Darah:", darah)
	fmt.Println("Makanan:", makanan)

	for hari = 1; hari <= 5; hari++ {

		fmt.Println("\nHari ke-", hari)
		fmt.Println("1. Cari Makanan")
		fmt.Println("2. Istirahat")

		fmt.Print("Pilihan: ")
		fmt.Scan(&pilihan)

		if pilihan == 1 {

			if karakter == "H" {
				makanan = makanan + 2
			} else {
				makanan = makanan + 1
			}

			darah = darah - 20
			fmt.Println("Kamu mencari makanan.")

		} else if pilihan == 2 {

			if karakter == "S" {
				darah = darah + 20
			} else {
				darah = darah + 10
			}

			fmt.Println("Kamu beristirahat.")

		} else {
			fmt.Println("Pilihan tidak valid.")
			return
		}

		makanan = makanan - 1

		fmt.Println("\nMakanan:", makanan)
		fmt.Println("darah :", darah)

		if darah <= 0 || makanan <= 0 {
			fmt.Println("GAME OVER")
			return
		}
	}

	if darah >= 80 && makanan >= 3 {
		fmt.Println("Kamu Bertahan Hidup!")
	} else {
		fmt.Println("Kamu Tidak Bertahan Hidup!")
	}
}
