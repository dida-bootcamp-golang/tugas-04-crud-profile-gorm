package usecase

import (
	"errors"
	"strings"

	dtoFeature "micro_profile/app/features/profile/utils/dto"

	dtoCommon "micro_profile/common/dto"

	"gorm.io/gorm"
)

func (u *UsecaseProfileStruct) GetProfiles() (meta dtoCommon.MetaUsecaseResponse, res []dtoFeature.ProfileResponse) {
	data, err := u.RepositoryPostgreProfile.FindProfiles("id asc")
	if err != nil {
		return dtoCommon.MetaUsecaseResponse{
			Title:   "failed",
			Message: "gagal mengambil data profile",
			Error:   err,
		}, res
	}

	return dtoCommon.MetaUsecaseResponse{
		Title:   "success",
		Message: "success",
	}, data
}

func (u *UsecaseProfileStruct) GetProfile(id int64) (meta dtoCommon.MetaUsecaseResponse, res dtoFeature.ProfileResponse) {
	data, err := u.RepositoryPostgreProfile.FirstProfile(gorm.Expr("id = ?", id))
	if err != nil {
		return notFoundOrFailed(err, "gagal mengambil data profile"), res
	}

	return dtoCommon.MetaUsecaseResponse{
		Title:   "success",
		Message: "success",
	}, data
}

func (u *UsecaseProfileStruct) CreateProfile(req dtoFeature.ProfileRequest) (meta dtoCommon.MetaUsecaseResponse, res dtoFeature.ProfileResponse) {
	req = normalize(req)

	// email tidak boleh dipakai profile lain
	exist, _ := u.RepositoryPostgreProfile.FirstProfile(gorm.Expr("email = ?", req.Email))
	if exist.Id > 0 {
		return dtoCommon.MetaUsecaseResponse{
			Title:   "failed",
			Message: "email sudah dipakai, silakan gunakan email lain",
			Error:   ErrEmailExist,
		}, res
	}

	data, err := u.RepositoryPostgreProfile.StoreProfile(req)
	if err != nil {
		return dtoCommon.MetaUsecaseResponse{
			Title:   "failed",
			Message: "gagal menyimpan profile",
			Error:   err,
		}, res
	}

	return dtoCommon.MetaUsecaseResponse{
		Title:   "success",
		Message: "success",
	}, data
}

func (u *UsecaseProfileStruct) UpdateProfile(id int64, req dtoFeature.ProfileRequest) (meta dtoCommon.MetaUsecaseResponse, res dtoFeature.ProfileResponse) {
	req = normalize(req)

	exist, _ := u.RepositoryPostgreProfile.FirstProfile(gorm.Expr("email = ? AND id <> ?", req.Email, id))
	if exist.Id > 0 {
		return dtoCommon.MetaUsecaseResponse{
			Title:   "failed",
			Message: "email sudah dipakai, silakan gunakan email lain",
			Error:   ErrEmailExist,
		}, res
	}

	data, err := u.RepositoryPostgreProfile.UpdateProfile(id, req)
	if err != nil {
		return notFoundOrFailed(err, "gagal mengubah profile"), res
	}

	return dtoCommon.MetaUsecaseResponse{
		Title:   "success",
		Message: "success",
	}, data
}

func (u *UsecaseProfileStruct) DeleteProfile(id int64) (meta dtoCommon.MetaUsecaseResponse) {
	err := u.RepositoryPostgreProfile.DeleteProfile(id)
	if err != nil {
		return notFoundOrFailed(err, "gagal menghapus profile")
	}

	return dtoCommon.MetaUsecaseResponse{
		Title:   "success",
		Message: "success",
	}
}

func normalize(req dtoFeature.ProfileRequest) dtoFeature.ProfileRequest {
	req.Name = strings.TrimSpace(req.Name)
	req.Email = strings.ToLower(strings.TrimSpace(req.Email))
	req.Phone = strings.TrimSpace(req.Phone)
	req.Address = strings.TrimSpace(req.Address)
	return req
}

func notFoundOrFailed(err error, message string) dtoCommon.MetaUsecaseResponse {
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return dtoCommon.MetaUsecaseResponse{
			Title:   "not found",
			Message: "profile tidak ditemukan",
			Error:   ErrProfileNotFound,
		}
	}

	return dtoCommon.MetaUsecaseResponse{
		Title:   "failed",
		Message: message,
		Error:   err,
	}
}
