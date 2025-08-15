package users

import "music-catalogue/internal/models/users"

func (r *Repository) CreateUser(model users.User) error {
	return r.db.Create(&model).Error
}

func (r *Repository) GetUser(email, username string, id uint) (*users.User, error) {
	user := &users.User{}
	resp := r.db.Where("email = ?", email).Or("username = ?", username).Or("id = ?", id).First(&user)
	if resp.Error != nil {
		return nil, resp.Error
	}
	return user, nil
}
