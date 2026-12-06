package handler

import (
	"micro_profile/app/features/profile/usecase"

	"github.com/gin-gonic/gin"
)

type HandlerProfileInterface interface {
	GetProfiles(c *gin.Context)
	GetProfile(c *gin.Context)
	CreateProfile(c *gin.Context)
	UpdateProfile(c *gin.Context)
	DeleteProfile(c *gin.Context)
}

type HandlerProfileStruct struct {
	UsecaseProfile usecase.UsecaseProfileInterface
}

func NewHandlerProfile(
	UsecaseProfile usecase.UsecaseProfileInterface,
) HandlerProfileInterface {
	return &HandlerProfileStruct{
		UsecaseProfile: UsecaseProfile,
	}
}
