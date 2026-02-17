package models

// User represents a user in the system.Its the same schema as the users table in the database.
type User struct {
	ID        int64
	Name      string
	Email     string
	Password  string
	CreatedAt string
}

func (u *User) String() string {
	return u.Name + " " + u.Email
}

// To hash the password
func (u *User) HashPassword() {
	// Dummy implementation for hashing
	u.Password = "hashed_" + u.Password
}

// CheckPassword checks if the provided password matches the stored password
func (u *User) CheckPassword(password string) bool {
	// Dummy implementation for checking password
	return u.Password == "hashed_"+password
}
