package controller

import (
	"net/http"
	"strconv"

	"github.com/QuantumNous/new-api/model"
	"github.com/QuantumNous/new-api/service"
	"github.com/gin-gonic/gin"
)

// GetAllRoutingRules 获取所有路由规则
func GetAllRoutingRules(c *gin.Context) {
	rules, err := model.GetAllRoutingRules()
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
		"data":    rules,
	})
}

// GetRoutingRule 获取单个路由规则
func GetRoutingRule(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusOK, gin.H{
			"success": false,
			"message": "无效的规则ID",
		})
		return
	}

	rule, err := model.GetRoutingRuleById(id)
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
		"data":    rule,
	})
}

// CreateRoutingRule 创建路由规则
func CreateRoutingRule(c *gin.Context) {
	var rule model.RoutingRule
	err := c.ShouldBindJSON(&rule)
	if err != nil {
		c.JSON(http.StatusOK, gin.H{
			"success": false,
			"message": "参数错误: " + err.Error(),
		})
		return
	}

	err = model.CreateRoutingRule(&rule)
	if err != nil {
		c.JSON(http.StatusOK, gin.H{
			"success": false,
			"message": err.Error(),
		})
		return
	}

	// 刷新缓存
	_ = service.RefreshRoutingRulesCache()

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "",
		"data":    rule,
	})
}

// UpdateRoutingRule 更新路由规则
func UpdateRoutingRule(c *gin.Context) {
	var rule model.RoutingRule
	err := c.ShouldBindJSON(&rule)
	if err != nil {
		c.JSON(http.StatusOK, gin.H{
			"success": false,
			"message": "参数错误: " + err.Error(),
		})
		return
	}

	err = model.UpdateRoutingRule(&rule)
	if err != nil {
		c.JSON(http.StatusOK, gin.H{
			"success": false,
			"message": err.Error(),
		})
		return
	}

	// 刷新缓存
	_ = service.RefreshRoutingRulesCache()

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "",
		"data":    rule,
	})
}

// DeleteRoutingRule 删除路由规则
func DeleteRoutingRule(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusOK, gin.H{
			"success": false,
			"message": "无效的规则ID",
		})
		return
	}

	err = model.DeleteRoutingRule(id)
	if err != nil {
		c.JSON(http.StatusOK, gin.H{
			"success": false,
			"message": err.Error(),
		})
		return
	}

	// 刷新缓存
	_ = service.RefreshRoutingRulesCache()

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "",
	})
}

// SearchRoutingRules 搜索路由规则
func SearchRoutingRules(c *gin.Context) {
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
	rules, total, err := model.SearchRoutingRules(keyword, offset, pageSize)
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
			"list":  rules,
			"total": total,
			"page":  page,
		},
	})
}

// RefreshRoutingRulesCache 刷新路由规则缓存
func RefreshRoutingRulesCache(c *gin.Context) {
	err := service.RefreshRoutingRulesCache()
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
