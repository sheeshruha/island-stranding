# Permainan Sederhana : Island Stranding
Island Stranding merupakan sebuah permainan sederhana berbasis CLI (Command Line Interface) yang diprogram menggunakan Go sebagai bentuk pemenuhan tugas akhir Semester 1 untuk Mata Kuliah Berpikir Komputasional dan Pengenalan Pemrograman

# Anggota Kelompok
Abiyyu Setya Mulya - 110022600080
Alfridho Rachmandani Fathan -

# Deskripsi Program
Island Stranding merupakan sebuah permainan sederhana berbasis CLI (Command Line Interface) yang diprogram menggunakan Go. 
Tujuan pemain dalam permainan ini adalah bertahan hidup selama 5 hari dengan memperhatikan status darah dan makanan per harinya. 

# Penjelasan Singkat
Dalam permainan ini terdapat 2 jenis karakter yang bisa dimainkan, yaitu bermain sebagai Hunter atau sebagai Scientist, dengan masing-masing karakter memiliki keunggulan tersendiri.

Hunter sangat ahli berburu, untuk itu kami membuat Hunter unggul dalam pencarian makanan

Scientist mempunyai teknologi untuk pemulihan darah lebih banyak, untuk itu kami membuat Scientist unggul dalam pemulihan darah

Permainan mempunyai 2 Ending berdasarkan status darah dan makanan pemain setelah hari ke-5

# Pseudo-Code
	program IslandStranding

	kamus
	nama, karakter : string
	darah : float32
	makanan, pilihan, hari : int

	algoritma
	output("Masukkan namamu: ")
	input(nama)
	output()

	output("Hunter mengumpulkan makanan lebih banyak")
	output("Scientist punya teknologi pemulihan darah lebih banyak")
	output()

	output("Pilih karaktermu (H = Hunter, S = Scientist): ")
	input(karakter)

	darah <- 100.0
	makanan <- 5

	output("=== Island Stranding ===")

	output("Nama: ", nama)
	output("Karakter: ", karakter)
	output("Darah: ", darah)
	output("Makanan: ", makanan)

	for hari <- 1 to 5 do
		output("Hari ke-", hari)
		output("1. Cari Makanan")
		output("2. Istirahat")

		output("Pilihan: ")
		input(pilihan)
	
		if pilihan <- 1 then
			if karakter <- H then
				makanan <- makanan + 2
			else
				makanan <- makanan + 1

		darah <- darah - 20
		output("Kamu mencari makanan")

		else if pilihan <- 2 then
			if karakter <- S then
				darah <- darah + 20
			else 
				darah <- darah + 10
		
		output("Kamu beristirahat")
	
		else  
			output("Pilihan tidak valid")
			return
		endif
	
		makanan <- makanan - 1
	
		output("Makanan: ", makanan)
		output("Darah: ", darah)
	
		if darah <= 0 and makanan <= 0 then
			output("GAME OVER")
			return
		endif
	endfor

	if darah >= 80 and makanan >= 3 then
		output("Kamu Bertahan Hidup!")
	else 
		output("Kamu Tidak Bertahan Hidup!")
	endif

	endprogram

