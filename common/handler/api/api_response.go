package api

import (
	"fmt"
	"micro_profile/common/dto"
	"micro_profile/common/helper"

	"github.com/gin-gonic/gin"
)

func ApiResponse(ctx *gin.Context, httpCode int, title, message string, err error, data any) {
	if err != nil {
		fmt.Println("error : ", err)
	}

	responseApi := dto.ApiResponse{
		Meta: dto.ApiResponseMeta{
			Title:   title,
			Message: message,
			Error:   err,
			Time:    helper.TimeRfc3339(),
		},
		Data: data,
	}

	ctx.AbortWithStatusJSON(httpCode, responseApi)
}
