package postgres

import (
	"micro_profile/app/features/profile/utils/dto"
	"micro_profile/internal/model/postgres"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

func toResponse(m postgres.Profile) dto.ProfileResponse {
	return dto.ProfileResponse{
		Id:        m.Id,
		Name:      m.Name,
		Email:     m.Email,
		Phone:     m.Phone,
		Address:   m.Address,
		Gender:    m.Gender,
		CreatedAt: m.CreatedAt,
		UpdatedAt: m.UpdatedAt,
	}
}

func (r *RepositoryProfileStruct) FindProfiles(order string) (data []dto.ProfileResponse, err error) {
	var modelTable []postgres.Profile

	excute := r.DBProfile.Model(&postgres.Profile{}).Order(order).Find(&modelTable)
	if excute.Error != nil {
		err = excute.Error
		return
	}

	data = []dto.ProfileResponse{}
	for _, ls := range modelTable {
		data = append(data, toResponse(ls))
	}

	return
}

func (r *RepositoryProfileStruct) FirstProfile(where clause.Expr) (data dto.ProfileResponse, err error) {
	var modelTable postgres.Profile

	excute := r.DBProfile.Model(&postgres.Profile{}).Where(where).First(&modelTable)
	if excute.Error != nil {
		err = excute.Error
		return
	}

	data = toResponse(modelTable)
	return
}

func (r *RepositoryProfileStruct) StoreProfile(req dto.ProfileRequest) (data dto.ProfileResponse, err error) {
	store := postgres.Profile{
		Name:    req.Name,
		Email:   req.Email,
		Phone:   req.Phone,
		Address: req.Address,
		Gender:  req.Gender,
	}

	excute := r.DBProfile.Create(&store)
	if excute.Error != nil {
		err = excute.Error
		return
	}

	data = toResponse(store)
	return
}

func (r *RepositoryProfileStruct) UpdateProfile(id int64, req dto.ProfileRequest) (data dto.ProfileResponse, err error) {
	var modelTable postgres.Profile

	// pakai map supaya field yang dikirim kosong (phone, address) tetap ikut ter-update
	excute := r.DBProfile.Model(&modelTable).Clauses(clause.Returning{}).Where("id = ?", id).Updates(map[string]any{
		"name":    req.Name,
		"email":   req.Email,
		"phone":   req.Phone,
		"address": req.Address,
		"gender":  req.Gender,
	})
	if excute.Error != nil {
		err = excute.Error
		return
	}
	if excute.RowsAffected == 0 {
		err = gorm.ErrRecordNotFound
		return
	}

	data = toResponse(modelTable)
	return
}

func (r *RepositoryProfileStruct) DeleteProfile(id int64) (err error) {
	excute := r.DBProfile.Where("id = ?", id).Delete(&postgres.Profile{})
	if excute.Error != nil {
		err = excute.Error
		return
	}
	if excute.RowsAffected == 0 {
		err = gorm.ErrRecordNotFound
	}

	return
}
