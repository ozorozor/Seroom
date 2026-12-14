package middleware

import (
	"fmt"
	"regexp"
	"starter-service/database"
	"strconv"
)

type DatatablesResponse[T any] struct {
	RecordsTotal    int64 `json:"recordsTotal"`
	RecordsFiltered int64 `json:"recordsFiltered"`
	Data            []T   `json:"data"`
}

// validOrder: daftar kolom yang dipisah koma, masing-masing boleh diikuti ASC/DESC.
// Contoh valid: "nama", "nama ASC", "c.created_at DESC, nama"
var validOrder = regexp.MustCompile(`(?i)^\s*[a-z_][a-z0-9_]*(\.[a-z_][a-z0-9_]*)?(\s+(asc|desc))?(\s*,\s*[a-z_][a-z0-9_]*(\.[a-z_][a-z0-9_]*)?(\s+(asc|desc))?)*\s*$`)

// Datatables_struct — sama seperti DatatablesStructOrdered tanpa ORDER BY.
func Datatables_struct[T any](sRecursive, sTable, sFilter string, limit, offset int, filterArgs ...interface{}) (DatatablesResponse[T], error) {
	return DatatablesStructOrdered[T](sRecursive, sTable, "", sFilter, limit, offset, filterArgs...)
}

// DatatablesStructOrdered menjalankan query list + hitung total untuk datatable.
//
// ATURAN KEAMANAN (wajib):
//   - sRecursive dan sTable HARUS teks SQL tetap dari kode, JANGAN berisi input user.
//   - Input user (kata pencarian, id, dll) hanya boleh masuk lewat placeholder `?`
//     di sFilter, dengan nilainya dikirim di filterArgs. Contoh:
//
//     filter := `WHERE nama ILIKE ?`
//     res, err := middleware.DatatablesStructOrdered[Contoh](
//     "", `SELECT id_contoh, nama FROM contoh WHERE status_data = TRUE`,
//     "nama ASC", filter, limit, offset, "%"+search+"%")
//
//   - order hanya boleh nama kolom (+ ASC/DESC). Kalau berasal dari request,
//     cocokkan dulu dengan daftar kolom yang diizinkan (map/switch).
func DatatablesStructOrdered[T any](sRecursive, sTable, order, sFilter string, limit, offset int, filterArgs ...interface{}) (DatatablesResponse[T], error) {
	var resultData DatatablesResponse[T]

	// limit normalization (-1 = semua data)
	switch limit {
	case 10, 25, 50, -1:
	default:
		limit = 100
	}
	if offset < 0 {
		offset = 0
	}

	if order != "" && !validOrder.MatchString(order) {
		return resultData, fmt.Errorf("order tidak valid: hanya nama kolom dan ASC/DESC yang diizinkan")
	}

	cte := sRecursive

	// total records (tanpa filter, jadi tanpa args)
	var total int64
	stotalRecords := cte + `
		select count(*)
		from (` + sTable + `) as b
	`

	err := database.DB.Raw(stotalRecords).Scan(&total).Error
	if err != nil {
		return resultData, err
	}

	resultData.RecordsTotal = total

	// ambil data
	var data []T

	orderClause := ""
	if order != "" {
		orderClause = ` ORDER BY ` + order
	}

	pageClause := ` LIMIT ` + strconv.Itoa(limit) + ` OFFSET ` + strconv.Itoa(offset)
	if limit == -1 {
		pageClause = ``
	}

	query := cte + ` ` + sTable + ` ` + sFilter + orderClause + pageClause

	err = database.DB.Raw(query, filterArgs...).Scan(&data).Error
	if err != nil {
		return resultData, err
	}

	resultData.Data = data

	// total filtered
	var totalFiltered int64
	queryCount := cte + `
		select count(*)
		from (` + sTable + ` ` + sFilter + `) as b
	`

	err = database.DB.Raw(queryCount, filterArgs...).Scan(&totalFiltered).Error
	if err != nil {
		return resultData, err
	}

	resultData.RecordsFiltered = totalFiltered

	return resultData, nil
}
