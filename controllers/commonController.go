package controllers

import "expense-tracker/services"

type CommonController struct {
	service *services.CommonService
}

func NewCommonController(service *services.CommonService) *CommonController {
	return &CommonController{service: service}
}