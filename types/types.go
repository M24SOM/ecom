package types

type UserStore interface {
	GetUserByEmail(email string) (*User, error)
	GetUserByID(id int64) (*User, error)
	CreateUser(user *User) error
	loginUser(email, password string) (*User, error)
}

type User struct {
	ID           int64  `json:"id"`
	FirstName    string `json:"first_name"`
	LastName     string `json:"last_name"`
	Email        string `json:"email"`
	Password string `json:"-"`
	CreatedAt    string `json:"created_at"`
}

type RegisterUserPayload struct {
	FirstName string `json:"first_name"`
	LastName  string `json:"last_name"`
	Email     string `json:"email"`
	Password  string `json:"password"`

}

type LoginUserPayload struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}