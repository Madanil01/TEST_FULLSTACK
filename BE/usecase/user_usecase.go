package usecase

import (
	"go-fiber-app/models"
	"go-fiber-app/repository"
)

type UserUsecase interface {
	GetAll() ([]models.User, error)
	GetByID(id uint) (models.User, error)
	Create(user *models.User) error
	Update(id uint, user *models.User) error
	Delete(id uint) error
}

type userUsecase struct {
	repo repository.UserRepository
}

func NewUserUsecase(repo repository.UserRepository) UserUsecase {
	return &userUsecase{repo: repo}
}

func (u *userUsecase) GetAll() ([]models.User, error) {
	return u.repo.FindAll()
}

func (u *userUsecase) GetByID(id uint) (models.User, error) {
	return u.repo.FindByID(id)
}

func (u *userUsecase) Create(user *models.User) error {
	return u.repo.Create(user)
}

func (u *userUsecase) Update(id uint, user *models.User) error {
	oldUser, err := u.repo.FindByID(id)
	if err != nil {
		return err
	}

	oldUser.Name = user.Name
	oldUser.Email = user.Email

	return u.repo.Update(&oldUser)
}

func (u *userUsecase) Delete(id uint) error {
	return u.repo.Delete(id)
}