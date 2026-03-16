package service

import (
	"errors"
	"sync"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/constant"
	"github.com/QuantumNous/new-api/logger"
	"github.com/QuantumNous/new-api/model"
	"github.com/gin-gonic/gin"
)

var (
	routingRulesCache     []*model.RoutingRule
	routingRulesCacheLock sync.RWMutex
)

// InitRoutingRulesCache 初始化路由规则缓存
func InitRoutingRulesCache() error {
	rules, err := model.GetAllRoutingRules()
	if err != nil {
		return err
	}
	routingRulesCacheLock.Lock()
	routingRulesCache = rules
	routingRulesCacheLock.Unlock()
	return nil
}

// RefreshRoutingRulesCache 刷新路由规则缓存
func RefreshRoutingRulesCache() error {
	return InitRoutingRulesCache()
}

// GetRoutingRulesFromCache 从缓存获取路由规则
func GetRoutingRulesFromCache() []*model.RoutingRule {
	routingRulesCacheLock.RLock()
	defer routingRulesCacheLock.RUnlock()
	return routingRulesCache
}

// ApplyRoutingRules 应用路由规则
func ApplyRoutingRules(c *gin.Context, modelName string) (*model.RoutingRule, error) {
	// 构建路由上下文
	ctx := &model.RoutingContext{
		UserId:      c.GetInt("id"),
		UserGroup:   common.GetContextKeyString(c, constant.ContextKeyUserGroup),
		TokenId:     common.GetContextKeyInt(c, constant.ContextKeyTokenId),
		ModelName:   modelName,
		ClientIp:    c.ClientIP(),
		RequestPath: c.Request.URL.Path,
		Headers:     make(map[string]string),
	}

	// 提取常用请求头
	for _, key := range []string{"User-Agent", "Referer", "X-Forwarded-For"} {
		if value := c.GetHeader(key); value != "" {
			ctx.Headers[key] = value
		}
	}

	// 获取路由规则（按优先级排序）
	rules := GetRoutingRulesFromCache()
	if len(rules) == 0 {
		return nil, nil // 没有规则，使用默认路由
	}

	// 匹配第一个符合条件的规则
	for _, rule := range rules {
		if rule.MatchesCondition(ctx) {
			logger.LogDebug(c, "Matched routing rule: %s (priority: %d)", rule.Name, rule.Priority)
			return rule, nil
		}
	}

	return nil, nil // 没有匹配的规则
}

// ApplyRoutingAction 应用路由动作
func ApplyRoutingAction(c *gin.Context, rule *model.RoutingRule, param *RetryParam) (*model.Channel, string, error) {
	if rule == nil {
		return nil, "", nil
	}

	action := rule.Actions

	// 检查是否拒绝请求
	if action.Reject {
		message := action.RejectMessage
		if message == "" {
			message = "Request rejected by routing rule: " + rule.Name
		}
		return nil, "", errors.New(message)
	}

	// 应用模型映射
	if len(action.ModelMapping) > 0 {
		if mappedModel, ok := action.ModelMapping[param.ModelName]; ok {
			logger.LogDebug(c, "Model mapped: %s -> %s", param.ModelName, mappedModel)
			param.ModelName = mappedModel
		}
	}

	// 如果指定了目标渠道，从目标渠道中选择
	if len(action.TargetChannelIds) > 0 {
		channel, err := selectChannelFromIds(c, action.TargetChannelIds, param.ModelName, param.GetRetry())
		if err != nil {
			return nil, "", err
		}
		if channel != nil {
			// 应用优先级和权重覆盖
			if action.Priority != nil {
				priority := int64(*action.Priority)
				channel.Priority = &priority
			}
			if action.Weight != nil {
				channel.Weight = action.Weight
			}
			return channel, param.TokenGroup, nil
		}
	}

	// 如果指定了目标分组，从目标分组中选择
	if len(action.TargetGroups) > 0 {
		for _, group := range action.TargetGroups {
			channel, err := model.GetRandomSatisfiedChannel(group, param.ModelName, param.GetRetry())
			if err == nil && channel != nil {
				logger.LogDebug(c, "Selected channel from routing target group: %s", group)
				return channel, group, nil
			}
		}
	}

	return nil, "", nil
}

// selectChannelFromIds 从指定的渠道ID列表中选择一个可用渠道
func selectChannelFromIds(c *gin.Context, channelIds []int, modelName string, retry int) (*model.Channel, error) {
	var availableChannels []*model.Channel

	for _, id := range channelIds {
		channel, err := model.CacheGetChannel(id)
		if err != nil {
			continue
		}
		if channel == nil || channel.Status != common.ChannelStatusEnabled {
			continue
		}
		// 检查渠道是否支持该模型
		if !model.IsChannelEnabledForGroupModel(channel.Group, modelName, channel.Id) {
			continue
		}
		availableChannels = append(availableChannels, channel)
	}

	if len(availableChannels) == 0 {
		return nil, errors.New("no available channel in routing target channels")
	}

	// 根据权重选择渠道
	return selectChannelByWeight(availableChannels), nil
}

// selectChannelByWeight 根据权重选择渠道
func selectChannelByWeight(channels []*model.Channel) *model.Channel {
	if len(channels) == 0 {
		return nil
	}
	if len(channels) == 1 {
		return channels[0]
	}

	// 计算总权重
	totalWeight := uint(0)
	for _, ch := range channels {
		weight := uint(1)
		if ch.Weight != nil && *ch.Weight > 0 {
			weight = *ch.Weight
		}
		totalWeight += weight
	}

	// 随机选择
	if totalWeight == 0 {
		return channels[0]
	}

	randWeight := uint(common.GetRandomInt(int(totalWeight)))
	currentWeight := uint(0)
	for _, ch := range channels {
		weight := uint(1)
		if ch.Weight != nil && *ch.Weight > 0 {
			weight = *ch.Weight
		}
		currentWeight += weight
		if randWeight < currentWeight {
			return ch
		}
	}

	return channels[0]
}
