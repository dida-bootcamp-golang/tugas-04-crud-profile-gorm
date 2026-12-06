package usecase

import (
	"errors"

	postgreRepo "micro_profile/app/features/profile/repository/postgres"
	dtoFeature "micro_profile/app/features/profile/utils/dto"

	dtoCommon "micro_profile/common/dto"
)

var (
	ErrProfileNotFound = errors.New("profile not found")
	ErrEmailExist      = errors.New("email already exist")
)

type UsecaseProfileInterface interface {
	GetProfiles() (meta dtoCommon.MetaUsecaseResponse, res []dtoFeature.ProfileResponse)
	GetProfile(id int64) (meta dtoCommon.MetaUsecaseResponse, res dtoFeature.ProfileResponse)
	CreateProfile(req dtoFeature.ProfileRequest) (meta dtoCommon.MetaUsecaseResponse, res dtoFeature.ProfileResponse)
	UpdateProfile(id int64, req dtoFeature.ProfileRequest) (meta dtoCommon.MetaUsecaseResponse, res dtoFeature.ProfileResponse)
	DeleteProfile(id int64) (meta dtoCommon.MetaUsecaseResponse)
}

type UsecaseProfileStruct struct {
	RepositoryPostgreProfile postgreRepo.RepositoryProfileInterface
}

func NewUsecaseProfile(RepositoryPostgreProfile postgreRepo.RepositoryProfileInterface) UsecaseProfileInterface {
	return &UsecaseProfileStruct{
		RepositoryPostgreProfile: RepositoryPostgreProfile,
	}
}

// hanya boleh memanggil repository dan menjalankan proses bisnis, tidak boleh ada query atau logic http
