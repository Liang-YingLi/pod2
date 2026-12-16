package controller

import (
	"github.com/gin-gonic/gin"

	"pod2/internal/pkg/apperr"
	"pod2/internal/server/http/webui/device/v1/vo"
)

func (d *DeviceController) GetFALocation(c *gin.Context) (*vo.FALocationVO, error) {
	fALocation, err := d.Service.GetRepairAreas()
	if err != nil {
		return nil, apperr.Internal(err)
	}

	faLocationRequests := vo.FALocationVO{
		FALocation1: fALocation[0].RepairLocation,
		FALocation2: fALocation[1].RepairLocation,
	}

	return &faLocationRequests, nil
}
