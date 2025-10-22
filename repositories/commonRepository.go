package repositories

import "gorm.io/gorm"
type CommonRepo interface{}

type CommonRepository struct {
	DB *gorm.DB
}

func NewCommonRepository(db *gorm.DB) CommonRepo {
	return &CommonRepository{
		DB: db,
	}
}
