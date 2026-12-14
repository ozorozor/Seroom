package master_models

import "encoding/json"

type ProdiForm struct {
	Kode string `json:"kode_prodi"`
	Nama string `json:"nama_program_studi"`
}

type Prodi struct {
	ID   string `json:"id_prodi" gorm:"column:id_prodi"`
	Kode string `json:"kode_prodi" gorm:"column:kode_prodi"`
	Nama string `json:"nama_program_studi" gorm:"column:nama_program_studi"`
}

type JenisKegiatanForm struct {
	Nama      string `json:"nama_jenis_kegiatan"`
	Deskripsi string `json:"deskripsi"`
}

type JenisKegiatan struct {
	ID        string `json:"id_jenis_kegiatan" gorm:"column:id_jenis_kegiatan"`
	Nama      string `json:"nama_jenis_kegiatan" gorm:"column:nama_jenis_kegiatan"`
	Deskripsi string `json:"deskripsi" gorm:"column:deskripsi"`
}

type RuangForm struct {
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

type Ruang struct {
	ID        string          `json:"id_ruang" gorm:"column:id_ruang"`
	Nama      string          `json:"nama_ruang" gorm:"column:nama_ruang"`
	Kode      string          `json:"kode_ruang" gorm:"column:kode_ruang"`
	Gedung    string          `json:"gedung" gorm:"column:gedung"`
	Lantai    *int            `json:"lantai" gorm:"column:lantai"`
	Kapasitas *int            `json:"kapasitas" gorm:"column:kapasitas"`
	Fasilitas json.RawMessage `json:"fasilitas" gorm:"column:fasilitas"`
	Deskripsi string          `json:"deskripsi" gorm:"column:deskripsi"`
	Status    string          `json:"status_ruang" gorm:"column:status_ruang"`
	IDProdi   string          `json:"id_prodi" gorm:"column:id_prodi"`
}
