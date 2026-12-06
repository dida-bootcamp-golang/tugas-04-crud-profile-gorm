package handler

import (
	"errors"
	"net/http"
	"strconv"

	"micro_profile/app/features/profile/usecase"
	"micro_profile/app/features/profile/utils/dto"

	"micro_profile/common/handler/api"

	"github.com/gin-gonic/gin"
)

func (h *HandlerProfileStruct) GetProfiles(c *gin.Context) {
	// call usecase
	meta, data := h.UsecaseProfile.GetProfiles()
	if meta.Error != nil {
		api.ApiResponse(c, statusCode(meta.Error), meta.Title, meta.Message, meta.Error, nil)
		return
	}

	api.ApiResponse(c, http.StatusOK, "success", "get profiles success", nil, data)
}

func (h *HandlerProfileStruct) GetProfile(c *gin.Context) {
	// handling path parameter
	id, ok := paramID(c)
	if !ok {
		return
	}

	meta, data := h.UsecaseProfile.GetProfile(id)
	if meta.Error != nil {
		api.ApiResponse(c, statusCode(meta.Error), meta.Title, meta.Message, meta.Error, nil)
		return
	}

	api.ApiResponse(c, http.StatusOK, "success", "get profile success", nil, data)
}

func (h *HandlerProfileStruct) CreateProfile(c *gin.Context) {
	// handling request body + validation (binding tag di dto)
	var req dto.ProfileRequest
	err := c.ShouldBindJSON(&req)
	if err != nil {
		api.ApiResponse(c, http.StatusBadRequest, "bad request", "failed request data", err, nil)
		return
	}

	meta, data := h.UsecaseProfile.CreateProfile(req)
	if meta.Error != nil {
		api.ApiResponse(c, statusCode(meta.Error), meta.Title, meta.Message, meta.Error, nil)
		return
	}

	api.ApiResponse(c, http.StatusCreated, "success", "create profile success", nil, data)
}

func (h *HandlerProfileStruct) UpdateProfile(c *gin.Context) {
	id, ok := paramID(c)
	if !ok {
		return
	}

	var req dto.ProfileRequest
	err := c.ShouldBindJSON(&req)
	if err != nil {
		api.ApiResponse(c, http.StatusBadRequest, "bad request", "failed request data", err, nil)
		return
	}

	meta, data := h.UsecaseProfile.UpdateProfile(id, req)
	if meta.Error != nil {
		api.ApiResponse(c, statusCode(meta.Error), meta.Title, meta.Message, meta.Error, nil)
		return
	}

	api.ApiResponse(c, http.StatusOK, "success", "update profile success", nil, data)
}

func (h *HandlerProfileStruct) DeleteProfile(c *gin.Context) {
	id, ok := paramID(c)
	if !ok {
		return
	}

	meta := h.UsecaseProfile.DeleteProfile(id)
	if meta.Error != nil {
		api.ApiResponse(c, statusCode(meta.Error), meta.Title, meta.Message, meta.Error, nil)
		return
	}

	api.ApiResponse(c, http.StatusOK, "success", "delete profile success", nil, nil)
}

// id harus angka positif, kalau tidak langsung balikin 400
func paramID(c *gin.Context) (int64, bool) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id <= 0 {
		api.ApiResponse(c, http.StatusBadRequest, "bad request", "id harus berupa angka", errors.New("invalid id"), nil)
		return 0, false
	}
	return id, true
}

func statusCode(err error) int {
	switch {
	case errors.Is(err, usecase.ErrProfileNotFound):
		return http.StatusNotFound
	case errors.Is(err, usecase.ErrEmailExist):
		return http.StatusConflict
	default:
		return http.StatusInternalServerError
	}
}
