package main

import (
	"academic-reminder/config"
	"academic-reminder/database"
	"academic-reminder/models"
	"log"
	"time"
)

func parseDate(dateStr string) time.Time {
	t, err := time.Parse("2006-01-02", dateStr)
	if err != nil {
		log.Fatalf("Error parsing date %s: %v", dateStr, err)
	}
	// Default time is 08:00 AM WIB (which is 01:00 UTC)
	return t.Add(8 * time.Hour)
}

func main() {
	config.LoadConfig()

	database.ConnectDB()

	// 1. Ensure Group "Kalender Pusat" exists
	group := models.Group{
		Name:   "Kalender Pusat",
		ChatID: "0", // Default dummy ID, can be updated later
	}
	if err := database.DB.Where("name = ?", group.Name).FirstOrCreate(&group).Error; err != nil {
		log.Fatal(err)
	}

	// 2. Ensure Subject "Akademik" exists
	subject := models.Subject{
		Name: "Agenda Akademik",
		Code: "AKD",
	}
	if err := database.DB.Where("code = ?", subject.Code).FirstOrCreate(&subject).Error; err != nil {
		log.Fatal(err)
	}

	// 3. Define the events
	type event struct {
		Title string
		Date  string
	}

	events := []event{
		// SEMESTER GANJIL 2025/2026
		{"Awal Perkuliahan Semester Ganjil TA 2025/2026", "2025-08-19"},
		{"Sidang Kelulusan/Yudisium II Tingkat Pusat", "2025-10-07"},
		{"Daftar Ulang Mahasiswa Mengulang Hasil Yudisium II", "2025-10-08"},
		{"Pelaksanaan Ujian Tengah Semester (UTS) Ganjil", "2025-10-06"},
		{"Batas Akhir Pengisian Nilai UTS Semester Ganjil", "2025-10-18"},
		{"Minggu untuk Kuliah Pengganti", "2025-12-01"},
		{"Akhir Perkuliahan Semester Ganjil TA 2025/2026", "2025-12-05"},
		{"Pelaksanaan Ujian Akhir Semester (UAS) Ganjil", "2025-12-08"},
		{"Libur Natal Tahun 2025", "2025-12-25"},
		{"Batas Akhir Pengisian Nilai UAS Semester Ganjil", "2026-01-06"},
		{"Sidang Evaluasi Nilai Semester Ganjil Tingkat Jurusan", "2026-01-09"},
		{"Penyerahan Buku Besar Nilai ke Sub Bagian Akademik", "2026-01-13"},
		{"Sidang Evaluasi Nilai Semester Ganjil Tingkat Pusat", "2026-01-15"},
		{"Sidang Kelulusan/Yudisium III Tingkat Pusat", "2026-01-15"},
		{"Pengumuman Hasil Sidang Evaluasi Nilai Semester Ganjil", "2026-01-20"},

		// SEMESTER GENAP 2025/2026
		{"Masa Penyusunan Jadwal Kuliah Semester Genap", "2025-12-15"},
		{"Masa Pemutakhiran RPS Semester Genap", "2026-01-21"},
		{"Masa Pengajuan Cuti Akademik Semester Genap", "2026-01-20"},
		{"Daftar Ulang Semester Genap", "2026-01-26"},
		{"Awal Perkuliahan Semester Genap", "2026-02-09"},
		{"Libur Idul Fitri 1447 Hijriyah", "2026-03-16"},
		{"Pelaksanaan Ujian Tengah Semester (UTS) Genap", "2026-04-13"},
		{"Batas Akhir Pengisian Nilai UTS Semester Genap", "2026-04-25"},
		{"Sidang Terbuka Senat / Dies Natalis", "2026-04-28"},
		{"Minggu untuk Kuliah Pengganti Genap", "2026-06-08"},
		{"Akhir Perkuliahan Semester Genap", "2026-06-13"},
		{"Pelaksanaan Ujian Akhir Semester (UAS) Genap", "2026-06-15"},
		{"Batas Akhir Pengisian Nilai UAS Semester Genap", "2026-07-04"},
		{"Sidang Evaluasi Nilai Semester Genap Tingkat Jurusan", "2026-07-07"},
		{"Penyerahan Buku Besar Nilai Semester Genap", "2026-07-09"},
		{"Sidang Evaluasi Nilai Semester Genap Tingkat Pusat", "2026-07-14"},
		{"Pengumuman Hasil Evaluasi Nilai Semester Genap", "2026-07-16"},
		{"Batas Akhir Ujian Sidang Tugas Akhir (TA)", "2026-07-25"},
		{"Sidang Kelulusan/Yudisium I Tingkat Pusat", "2026-07-30"},
		{"Pengumuman Hasil Yudisium TA 2025/2026", "2026-08-04"},
		{"Audit Mutu Internal", "2026-07-08"},
		{"Wisuda Mahasiswa TA 2025/2026", "2026-09-05"},

		// SEMESTER ANTARA 2025/2026
		{"Pendaftaran Semester Antara", "2026-07-17"},
		{"Pembayaran Semester Antara", "2026-07-17"},
		{"Awal Perkuliahan Semester Antara", "2026-07-27"},
		{"Akhir Perkuliahan Semester Antara", "2026-08-21"},
		{"Batas Akhir Pengisian Nilai Semester Antara", "2026-08-24"},
		{"Penyerahan Buku Besar Semester Antara", "2026-08-26"},
		{"Pengumuman Hasil Evaluasi Nilai Semester Antara", "2026-08-28"},
	}

	count := 0
	for _, e := range events {
		task := models.Task{
			Title:       e.Title,
			Description: "Agenda Kalender Akademik Resmi",
			Deadline:    parseDate(e.Date),
			GroupID:     group.ID,
			SubjectID:   subject.ID,
		}
		
		// Insert if not exists
		if err := database.DB.Where("title = ? AND group_id = ?", task.Title, task.GroupID).FirstOrCreate(&task).Error; err == nil {
			count++
		}
	}

	log.Printf("Berhasil memproses %d agenda akademik ke dalam database!", len(events))
}
