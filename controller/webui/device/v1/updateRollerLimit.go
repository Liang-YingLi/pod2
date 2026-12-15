package controller

import (
	"github.com/gin-gonic/gin"
	"net/http"
	"pod2/db/dao/basedao"
	"strconv"
)

type updateRollerLimitRequest struct { //限制任务类型的最大任务数量
	ReqCode       string `json:"reqCode"`
	ReqTime       string `json:"reqTime"`
	BufferVulcan  string `json:"bufferVulcan"`
	BufferUmbriel string `json:"bufferUmbriel"`
	LifterVulcan  string `json:"lifterVulcan"`
	LifterUmbriel string `json:"lifterUmbriel"`
}

func (d *DeviceController) UpdateRollerLimit(c *gin.Context) {
	var requestParam updateRollerLimitRequest
	if err := c.ShouldBindJSON(&requestParam); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// 处理bufferVulcan
	var bufferVulcan int
	var errBufferDown error
	if requestParam.BufferVulcan != "" {
		bufferVulcan, errBufferDown = strconv.Atoi(requestParam.BufferVulcan)
		if err := basedao.NewRollerDao().UpdateBufferVulcanTaskLimitNum(int(bufferVulcan)); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		if errBufferDown != nil {
			// 如果转换失败，返回错误信息
			c.JSON(http.StatusBadRequest, gin.H{"error": "BufferVulcan must be a number"})
			return
		}
	}

	//处理bufferUmbriel
	var bufferUmbriel int
	var errBufferUmbriel error
	if requestParam.BufferUmbriel != "" {
		bufferUmbriel, errBufferUmbriel = strconv.Atoi(requestParam.BufferUmbriel)
		if err := basedao.NewRollerDao().UpdateBufferUmbrielTaskLimitNum(int(bufferUmbriel)); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		if errBufferUmbriel != nil {
			// 如果转换失败，返回错误信息
			c.JSON(http.StatusBadRequest, gin.H{"error": "BufferUmbriel must be a number"})
			return
		}
	}

	// 处理lifterVulcan
	var lifterVulcan int
	var errLifterDown error
	if requestParam.LifterVulcan != "" {
		lifterVulcan, errLifterDown = strconv.Atoi(requestParam.LifterVulcan)
		if err := basedao.NewRollerDao().UpdateLifterVulcanTaskLimitNum(lifterVulcan); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		if errLifterDown != nil {
			// 如果转换失败，返回错误信息
			c.JSON(http.StatusBadRequest, gin.H{"error": "LifterVulcan must be a number"})
			return
		}
	}

	//处理lifterUmbriel
	var lifterUmbriel int
	var errLifterUmbriel error
	if requestParam.LifterUmbriel != "" {
		lifterUmbriel, errLifterUmbriel = strconv.Atoi(requestParam.LifterUmbriel)
		if err := basedao.NewRollerDao().UpdateLifterUmbrielTaskLimitNum(int(lifterUmbriel)); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		if errLifterUmbriel != nil {
			// 如果转换失败，返回错误信息
			c.JSON(http.StatusBadRequest, gin.H{"error": "LifterUmbriel must be a number"})
			return
		}
	}

	// 指针类型数据，c.json会自动序列化处理
	c.JSON(http.StatusOK, gin.H{
		"reqCode": requestParam.ReqCode,
		"code":    "0",
		"message": "success",
		"data":    "",
	})
}
