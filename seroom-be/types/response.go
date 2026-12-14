package types

// Response — bentuk balasan JSON standar: {success, message, data}
type Response[T any] struct {
	Success bool        `json:"success"`
	Message string      `json:"message"`
	Data    interface{} `json:"data"`
}
