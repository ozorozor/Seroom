package auth_models

type LoginForm struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

type UserForm struct {
	Username    string `json:"username"`
	Password    string `json:"password"`
	NamaLengkap string `json:"nama_lengkap"`
	Email       string `json:"email"`
	NoHP        string `json:"no_hp"`
	Role        string `json:"role"`
}

type User struct {
	ID          string `json:"id_user" gorm:"column:id_user"`
	Username    string `json:"username" gorm:"column:username"`
	NamaLengkap string `json:"nama_lengkap" gorm:"column:nama_lengkap"`
	Email       string `json:"email" gorm:"column:email"`
	NoHP        string `json:"no_hp" gorm:"column:no_hp"`
	Role        string `json:"role" gorm:"column:role"`
}

type Claims struct {
	UserID   string `json:"user_id"`
	Username string `json:"username"`
	Role     string `json:"role"`
	Expires  int64  `json:"expires"`
}
