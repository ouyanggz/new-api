package service

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"sync"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/constant"
	"github.com/QuantumNous/new-api/logger"
	"github.com/QuantumNous/new-api/model"
	"github.com/gin-gonic/gin"
)

var (
	tokenConsumptionLimitsCache     []*model.TokenConsumptionLimit
	tokenConsumptionLimitsCacheLock sync.RWMutex
)

// InitTokenConsumptionLimitsCache 初始化Token消耗限制缓存
func InitTokenConsumptionLimitsCache() error {
	limits, err := model.GetAllTokenConsumptionLimits()
	if err != nil {
		return err
	}
	tokenConsumptionLimitsCacheLock.Lock()
	tokenConsumptionLimitsCache = limits
	tokenConsumptionLimitsCacheLock.Unlock()
	return nil
}

// RefreshTokenConsumptionLimitsCache 刷新Token消耗限制缓存
func RefreshTokenConsumptionLimitsCache() error {
	return InitTokenConsumptionLimitsCache()
}

// GetTokenConsumptionLimitsFromCache 从缓存获取Token消耗限制
func GetTokenConsumptionLimitsFromCache() []*model.TokenConsumptionLimit {
	tokenConsumptionLimitsCacheLock.RLock()
	defer tokenConsumptionLimitsCacheLock.RUnlock()
	return tokenConsumptionLimitsCache
}

// CheckTokenConsumptionLimit 检查Token消耗限制
func CheckTokenConsumptionLimit(c *gin.Context) error {
	userId := c.GetInt("id")
	tokenId := common.GetContextKeyInt(c, constant.ContextKeyTokenId)
	userGroup := common.GetContextKeyString(c, constant.ContextKeyUserGroup)

	limits := GetTokenConsumptionLimitsFromCache()
	if len(limits) == 0 {
		return nil // 没有配置限制
	}

	for _, limit := range limits {
		// 检查是否匹配目标
		if !matchesTarget(limit, userId, tokenId, userGroup) {
			continue
		}

		// 获取时间窗口内的消耗量
		var consumption int64
		var err error

		switch limit.TargetType {
		case 1: // 用户
			consumption, err = model.GetUserTokenConsumptionInWindow(userId, limit.TimeWindow)
		case 2: // Token
			consumption, err = model.GetTokenKeyConsumptionInWindow(tokenId, limit.TimeWindow)
		case 3: // 用户组
			// 用户组的消耗量检查在matchesTarget中已经处理
			continue
		}

		if err != nil {
			logger.LogError(c, "Failed to get token consumption: "+err.Error())
			continue
		}

		// 检查是否超过限制
		if consumption >= limit.TokenLimit {
			logger.LogInfo(c, fmt.Sprintf("Token consumption limit exceeded: %s (consumed: %d, limit: %d)", limit.Name, consumption, limit.TokenLimit))

			// 执行限流动作
			return applyTokenLimitAction(c, limit, consumption)
		}
	}

	return nil
}

// matchesTarget 检查是否匹配目标
func matchesTarget(limit *model.TokenConsumptionLimit, userId int, tokenId int, userGroup string) bool {
	if limit.TargetIds == "" {
		return false
	}

	targetIds := strings.Split(limit.TargetIds, ",")
	for i := range targetIds {
		targetIds[i] = strings.TrimSpace(targetIds[i])
	}

	switch limit.TargetType {
	case 1: // 用户
		userIdStr := strconv.Itoa(userId)
		for _, id := range targetIds {
			if id == userIdStr || id == "*" {
				return true
			}
		}
	case 2: // Token
		tokenIdStr := strconv.Itoa(tokenId)
		for _, id := range targetIds {
			if id == tokenIdStr || id == "*" {
				return true
			}
		}
	case 3: // 用户组
		for _, group := range targetIds {
			if group == userGroup || group == "*" {
				return true
			}
		}
	}

	return false
}

// applyTokenLimitAction 应用限流动作
func applyTokenLimitAction(c *gin.Context, limit *model.TokenConsumptionLimit, consumption int64) error {
	action := limit.Action

	// 记录限流事件
	common.SetContextKey(c, "token_limit_triggered", limit.Name)
	common.SetContextKey(c, "token_consumption", consumption)

	switch action.Type {
	case 1: // 拒绝请求
		message := action.RejectMessage
		if message == "" {
			message = fmt.Sprintf("Token consumption limit exceeded: %s (consumed: %d, limit: %d)",
				limit.Name, consumption, limit.TokenLimit)
		}
		return errors.New(message)

	case 2: // 降低优先级
		// 设置降级标记，在渠道选择时使用
		if action.FallbackGroup != "" {
			common.SetContextKey(c, constant.ContextKeyUsingGroup, action.FallbackGroup)
			logger.LogInfo(c, fmt.Sprintf("Token limit triggered, fallback to group: %s", action.FallbackGroup))
		}
		return nil

	case 3: // 限制速率
		if action.RateLimit != nil && *action.RateLimit > 0 {
			// 设置速率限制标记
			common.SetContextKey(c, "rate_limit_per_minute", *action.RateLimit)
			logger.LogInfo(c, fmt.Sprintf("Token limit triggered, rate limit: %d req/min", *action.RateLimit))
		}
		return nil

	case 4: // 切换渠道
		if len(action.FallbackChannel) > 0 {
			// 设置降级渠道列表
			common.SetContextKey(c, "fallback_channels", action.FallbackChannel)
			logger.LogInfo(c, fmt.Sprintf("Token limit triggered, fallback to channels: %v", action.FallbackChannel))
		}
		return nil

	default:
		return nil
	}
}

// GetTokenConsumptionStats 获取Token消耗统计
func GetTokenConsumptionStats(targetType int, targetId int, windowSeconds int) (map[string]interface{}, error) {
	consumption, err := model.GetTokenConsumptionInWindow(targetType, targetId, windowSeconds)
	if err != nil {
		return nil, err
	}

	// 获取适用的限制配置
	limits := GetTokenConsumptionLimitsFromCache()
	var applicableLimits []*model.TokenConsumptionLimit
	targetIdStr := strconv.Itoa(targetId)

	for _, limit := range limits {
		if limit.TargetType == targetType && limit.TimeWindow == windowSeconds {
			targetIds := strings.Split(limit.TargetIds, ",")
			for _, id := range targetIds {
				id = strings.TrimSpace(id)
				if id == targetIdStr || id == "*" {
					applicableLimits = append(applicableLimits, limit)
					break
				}
			}
		}
	}

	stats := map[string]interface{}{
		"consumption":        consumption,
		"window_seconds":     windowSeconds,
		"applicable_limits":  applicableLimits,
		"limit_exceeded":     false,
		"remaining_tokens":   int64(0),
	}

	// 检查是否超限
	for _, limit := range applicableLimits {
		if consumption >= limit.TokenLimit {
			stats["limit_exceeded"] = true
			stats["exceeded_limit"] = limit
			break
		} else {
			remaining := limit.TokenLimit - consumption
			if stats["remaining_tokens"].(int64) == 0 || remaining < stats["remaining_tokens"].(int64) {
				stats["remaining_tokens"] = remaining
			}
		}
	}

	return stats, nil
}
