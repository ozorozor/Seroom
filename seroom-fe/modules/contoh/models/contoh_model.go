package contoh_models

// Model = tempat struct form dan fungsi yang memanggil service (backend),
// lewat middleware.CallServiceAPI. Frontend TIDAK mengakses database langsung.

// ContohForm — TODO (magang): sesuaikan field dengan form di view.
// Tag `validate` dipakai middleware.ValidateForm.
type ContohForm struct {
	ID   string `form:"id" json:"id" validate:"omitempty,uuid"`
	Nama string `form:"nama" json:"nama" validate:"required,max=100"`
}

// TODO (magang): contoh fungsi model
//
// func GetListContoh(c *fiber.Ctx) (types.Response, int) {
// 	res, err := middleware.CallServiceAPI(c, http.MethodGet, "/contoh/", nil, nil)
// 	...
// }
