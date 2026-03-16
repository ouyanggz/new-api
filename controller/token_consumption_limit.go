package controller

import (
	"net/http"
	"strconv"

	"github.com/QuantumNous/new-api/model"
	"github.com/QuantumNous/new-api/service"
	"github.com/gin-gonic/gin"
)

// GetAllTokenConsumptionLimits 获取所有Token消耗限制配置
func GetAllTokenConsumptionLimits(c *gin.Context) {
	limits, err := model.GetAllTokenConsumptionLimits()
	if err != nil {
		c.JSON(http.StatusOK, gin.H{
			"success": false,
			"message": err.Error(),
		})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "",
		"data":    limits,
	})
}

// GetTokenConsumptionLimit 获取单个Token消耗限制配置
func GetTokenConsumptionLimit(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusOK, gin.H{
			"success": false,
			"message": "无效的配置ID",
		})
		return
	}

	limit, err := model.GetTokenConsumptionLimitById(id)
	if err != nil {
		c.JSON(http.StatusOK, gin.H{
			"success": false,
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "",
		"data":    limit,
	})
}

// CreateTokenConsumptionLimit 创建Token消耗限制配置
func CreateTokenConsumptionLimit(c *gin.Context) {
	var limit model.TokenConsumptionLimit
	err := c.ShouldBindJSON(&limit)
	if err != nil {
		c.JSON(http.StatusOK, gin.H{
			"success": false,
			"message": "参数错误: " + err.Error(),
		})
		return
	}

	err = model.CreateTokenConsumptionLimit(&limit)
	if err != nil {
		c.JSON(http.StatusOK, gin.H{
			"success": false,
			"message": err.Error(),
		})
		return
	}

	// 刷新缓存
	_ = service.RefreshTokenConsumptionLimitsCache()

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "",
		"data":    limit,
	})
}

// UpdateTokenConsumptionLimit 更新Token消耗限制配置
func UpdateTokenConsumptionLimit(c *gin.Context) {
	var limit model.TokenConsumptionLimit
	err := c.ShouldBindJSON(&limit)
	if err != nil {
		c.JSON(http.StatusOK, gin.H{
			"success": false,
			"message": "参数错误: " + err.Error(),
		})
		return
	}

	err = model.UpdateTokenConsumptionLimit(&limit)
	if err != nil {
		c.JSON(http.StatusOK, gin.H{
			"success": false,
			"message": err.Error(),
		})
		return
	}

	// 刷新缓存
	_ = service.RefreshTokenConsumptionLimitsCache()

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "",
		"data":    limit,
	})
}

// DeleteTokenConsumptionLimit 删除Token消耗限制配置
func DeleteTokenConsumptionLimit(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusOK, gin.H{
			"success": false,
			"message": "无效的配置ID",
		})
		return
	}

	err = model.DeleteTokenConsumptionLimit(id)
	if err != nil {
		c.JSON(http.StatusOK, gin.H{
			"success": false,
			"message": err.Error(),
		})
		return
	}

	// 刷新缓存
	_ = service.RefreshTokenConsumptionLimitsCache()

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "",
	})
}

// SearchTokenConsumptionLimits 搜索Token消耗限制配置
func SearchTokenConsumptionLimits(c *gin.Context) {
	keyword := c.Query("keyword")
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "10"))

	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 10
	}

	offset := (page - 1) * pageSize
	limits, total, err := model.SearchTokenConsumptionLimits(keyword, offset, pageSize)
	if err != nil {
		c.JSON(http.StatusOK, gin.H{
			"success": false,
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "",
		"data": gin.H{
			"list":  limits,
			"total": total,
			"page":  page,
		},
	})
}

// GetTokenConsumptionStats 获取Token消耗统计
func GetTokenConsumptionStats(c *gin.Context) {
	targetType, _ := strconv.Atoi(c.Query("target_type"))
	targetId, _ := strconv.Atoi(c.Query("target_id"))
	windowSeconds, _ := strconv.Atoi(c.DefaultQuery("window_seconds", "86400"))

	if targetType < 1 || targetType > 3 {
		c.JSON(http.StatusOK, gin.H{
			"success": false,
			"message": "无效的目标类型",
		})
		return
	}

	if targetId <= 0 {
		c.JSON(http.StatusOK, gin.H{
			"success": false,
			"message": "无效的目标ID",
		})
		return
	}

	stats, err := service.GetTokenConsumptionStats(targetType, targetId, windowSeconds)
	if err != nil {
		c.JSON(http.StatusOK, gin.H{
			"success": false,
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "",
		"data":    stats,
	})
}

// RefreshTokenConsumptionLimitsCache 刷新Token消耗限制缓存
func RefreshTokenConsumptionLimitsCache(c *gin.Context) {
	err := service.RefreshTokenConsumptionLimitsCache()
	if err != nil {
		c.JSON(http.StatusOK, gin.H{
			"success": false,
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "缓存刷新成功",
	})
}
