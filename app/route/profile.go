package route

import (
	"micro_profile/app/features/profile/handler"
	"micro_profile/app/features/profile/repository/postgres"
	"micro_profile/app/features/profile/usecase"

	"micro_profile/common/config/postgre"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type Dependency struct {
	DbProfile *gorm.DB
}

func setup() (Dependency, error) {
	return Dependency{
		DbProfile: postgre.ClientPostgre,
	}, nil
}

func DomainProfile(ginEngine *gin.Engine) {
	dep, err := setup()
	if err != nil {
		panic(err)
	}

	// -- profile
	repositoryPostgreProfile := postgres.NewRepositoryProfile(dep.DbProfile)
	usecaseProfile := usecase.NewUsecaseProfile(repositoryPostgreProfile)
	handlerProfile := handler.NewHandlerProfile(usecaseProfile)

	v1 := ginEngine.Group("/api/v1")
	v1.GET("/profiles", handlerProfile.GetProfiles)
	v1.POST("/profiles", handlerProfile.CreateProfile)
	v1.GET("/profiles/:id", handlerProfile.GetProfile)
	v1.PUT("/profiles/:id", handlerProfile.UpdateProfile)
	v1.DELETE("/profiles/:id", handlerProfile.DeleteProfile)
}
