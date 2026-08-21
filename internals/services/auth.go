package services

import (
	"errors"

	"QueueLess/internals/utils"
)

func (s *Services) AdminLogin(email,password,secretkey string) (string, error) {
	admin,err:=s.repo.GetAdminByEmail(email)
	if err!=nil{
		return "",errors.New("invalid email or password")
	}

	if err:=utils.CheckPasswordHash(password,admin.Password);err!=nil{
		return "",errors.New("invalid email or password")
	}

	token,err:=utils.GenrateJWT(int64(admin.ID),secretkey)
	if err!=nil{
		return "",errors.New("failed to generate token")
	}

	return token,nil
}