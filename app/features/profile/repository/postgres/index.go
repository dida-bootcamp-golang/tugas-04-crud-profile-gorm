package postgres

import (
	"micro_profile/app/features/profile/utils/dto"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type RepositoryProfileInterface interface {
	FindProfiles(order string) (data []dto.ProfileResponse, err error)
	FirstProfile(where clause.Expr) (data dto.ProfileResponse, err error)
	StoreProfile(req dto.ProfileRequest) (data dto.ProfileResponse, err error)
	UpdateProfile(id int64, req dto.ProfileRequest) (data dto.ProfileResponse, err error)
	DeleteProfile(id int64) (err error)
}

type RepositoryProfileStruct struct {
	DBProfile *gorm.DB
}

func NewRepositoryProfile(dbProfile *gorm.DB) RepositoryProfileInterface {
	return &RepositoryProfileStruct{
		DBProfile: dbProfile,
	}
}

// ditugaskan hanya untuk konek ke db dan menjalankan proses CRUD
