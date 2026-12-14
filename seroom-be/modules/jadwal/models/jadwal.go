package jadwal_models

type BookingForm struct {
	IDRuang         string `json:"id_ruang"`
	IDJenisKegiatan string `json:"id_jenis_kegiatan"`
	NamaKegiatan    string `json:"nama_kegiatan"`
	JumlahPeserta   *int   `json:"jumlah_peserta"`
	Deskripsi       string `json:"deskripsi"`
	Peminjam        string `json:"peminjam"`
	NoHPPeminjam    string `json:"no_hp_peminjam"`
	JenisPeminjam   string `json:"jenis_peminjam"`
	IDProdi         string `json:"id_prodi"`
	WaktuMulai      string `json:"waktu_mulai"`
	WaktuSelesai    string `json:"waktu_selesai"`
}

type CancelForm struct {
	Alasan string `json:"alasan_pembatalan"`
}

type Jadwal struct {
	ID                string `json:"id_jadwal_kegiatan" gorm:"column:id_jadwal_kegiatan"`
	IDRuang           string `json:"id_ruang" gorm:"column:id_ruang"`
	NamaRuang         string `json:"nama_ruang" gorm:"column:nama_ruang"`
	IDJenisKegiatan   string `json:"id_jenis_kegiatan" gorm:"column:id_jenis_kegiatan"`
	NamaJenisKegiatan string `json:"nama_jenis_kegiatan" gorm:"column:nama_jenis_kegiatan"`
	NamaKegiatan      string `json:"nama_kegiatan" gorm:"column:nama_kegiatan"`
	JumlahPeserta     *int   `json:"jumlah_peserta" gorm:"column:jumlah_peserta"`
	Deskripsi         string `json:"deskripsi" gorm:"column:deskripsi"`
	Peminjam          string `json:"peminjam" gorm:"column:peminjam"`
	NoHPPeminjam      string `json:"no_hp_peminjam" gorm:"column:no_hp_peminjam"`
	JenisPeminjam     string `json:"jenis_peminjam" gorm:"column:jenis_peminjam"`
	IDUserPeminjam    string `json:"id_user_peminjam" gorm:"column:id_user_peminjam"`
	IDProdi           string `json:"id_prodi" gorm:"column:id_prodi"`
	WaktuMulai        string `json:"waktu_mulai" gorm:"column:waktu_mulai"`
	WaktuSelesai      string `json:"waktu_selesai" gorm:"column:waktu_selesai"`
	Status            string `json:"status_jadwal" gorm:"column:status_jadwal"`
	AlasanPembatalan  string `json:"alasan_pembatalan" gorm:"column:alasan_pembatalan"`
}

type DashboardRoom struct {
	ID                string `json:"id_ruang" gorm:"column:id_ruang"`
	NamaRuang         string `json:"nama_ruang" gorm:"column:nama_ruang"`
	Gedung            string `json:"gedung" gorm:"column:gedung"`
	Lantai            *int   `json:"lantai" gorm:"column:lantai"`
	NamaKegiatan      string `json:"nama_kegiatan" gorm:"column:nama_kegiatan"`
	NamaJenisKegiatan string `json:"nama_jenis_kegiatan" gorm:"column:nama_jenis_kegiatan"`
	Peminjam          string `json:"peminjam" gorm:"column:peminjam"`
	WaktuMulai        string `json:"waktu_mulai" gorm:"column:waktu_mulai"`
	WaktuSelesai      string `json:"waktu_selesai" gorm:"column:waktu_selesai"`
	StatusSekarang    string `json:"status_sekarang" gorm:"column:status_sekarang"`
}
