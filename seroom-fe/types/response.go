package types

import "encoding/json"

// Response — bentuk balasan JSON standar: {success, message, data}
type Response struct {
	Success bool        `json:"success"`
	Message string      `json:"message"`
	Data    interface{} `json:"data"`
}

// ResponseGeneric — Response dengan tipe data tertentu.
type ResponseGeneric[T any] struct {
	Success bool   `json:"success"`
	Message string `json:"message"`
	Data    T      `json:"data"`
}

type User struct {
	ID          string `json:"id_user"`
	Username    string `json:"username"`
	NamaLengkap string `json:"nama_lengkap"`
	Email       string `json:"email"`
	NoHP        string `json:"no_hp"`
	Role        string `json:"role"`
}

type LoginData struct {
	Token string `json:"token"`
	User  User   `json:"user"`
}

type ServiceData struct {
	Success bool            `json:"success"`
	Message string          `json:"message"`
	Data    json.RawMessage `json:"data"`
}

type Schedule struct {
	ID                string `json:"id_jadwal_kegiatan"`
	IDRuang           string `json:"id_ruang"`
	NamaRuang         string `json:"nama_ruang"`
	NamaKegiatan      string `json:"nama_kegiatan"`
	NamaJenisKegiatan string `json:"nama_jenis_kegiatan"`
	Peminjam          string `json:"peminjam"`
	IDUserPeminjam    string `json:"id_user_peminjam"`
	WaktuMulai        string `json:"waktu_mulai"`
	WaktuSelesai      string `json:"waktu_selesai"`
	Status            string `json:"status_jadwal"`
	AlasanPembatalan  string `json:"alasan_pembatalan"`
}

type DashboardRoom struct {
	ID                string `json:"id_ruang"`
	NamaRuang         string `json:"nama_ruang"`
	Gedung            string `json:"gedung"`
	Lantai            *int   `json:"lantai"`
	NamaKegiatan      string `json:"nama_kegiatan"`
	NamaJenisKegiatan string `json:"nama_jenis_kegiatan"`
	Peminjam          string `json:"peminjam"`
	WaktuMulai        string `json:"waktu_mulai"`
	WaktuSelesai      string `json:"waktu_selesai"`
	StatusSekarang    string `json:"status_sekarang"`
}

type Prodi struct {
	ID   string `json:"id_prodi"`
	Kode string `json:"kode_prodi"`
	Nama string `json:"nama_program_studi"`
}

type JenisKegiatan struct {
	ID        string `json:"id_jenis_kegiatan"`
	Nama      string `json:"nama_jenis_kegiatan"`
	Deskripsi string `json:"deskripsi"`
}

type Ruang struct {
	ID        string          `json:"id_ruang"`
	Nama      string          `json:"nama_ruang"`
	Kode      string          `json:"kode_ruang"`
	Gedung    string          `json:"gedung"`
	Lantai    *int            `json:"lantai"`
	Kapasitas *int            `json:"kapasitas"`
	Fasilitas json.RawMessage `json:"fasilitas"`
	Deskripsi string          `json:"deskripsi"`
	Status    string          `json:"status_ruang"`
	IDProdi   string          `json:"id_prodi"`
}
