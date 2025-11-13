func GetAllUsers() ([]models.User, error) {
    rows, err := db.Query("SELECT id, name, email FROM users")
}
