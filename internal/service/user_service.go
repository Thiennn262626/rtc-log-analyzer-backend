package service

import "webrtc-log-analyzer/internal/repo"

type UserService interface {
}

type userService struct {
	userRepo repo.UserRepo
}

func NewUserService(userRepo repo.UserRepo) UserService {
	return &userService{
		userRepo: userRepo,
	}
}
