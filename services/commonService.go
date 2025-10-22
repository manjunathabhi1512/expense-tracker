package services

import "expense-tracker/repositories"

type CommonService struct {
	repo *repositories.CommonRepository
}

func NewCommonService(repo *repositories.CommonRepository) *CommonService {
	return &CommonService{repo: repo}
}