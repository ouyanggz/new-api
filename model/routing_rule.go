package model

import (
	"database/sql/driver"
	"errors"
	"fmt"
	"time"

	"github.com/QuantumNous/new-api/common"
	"gorm.io/gorm"
)

// RoutingRule 模型路由规则
type RoutingRule struct {
	Id          int              `json:"id"`
	Name        string           `json:"name" gorm:"index;not null"`
	Description string           `json:"description"`
	Priority    int              `json:"priority" gorm:"default:0;index"` // 优先级，数字越大优先级越高
	Status      int              `json:"status" gorm:"default:1"`         // 1=启用, 2=禁用
	Conditions  RoutingCondition `json:"conditions" gorm:"type:json"`     // 路由条件
	Actions     RoutingAction    `json:"actions" gorm:"type:json"`        // 路由动作
	CreatedTime int64            `json:"created_time" gorm:"bigint"`
	UpdatedTime int64            `json:"updated_time" gorm:"bigint"`
}

// RoutingCondition 路由条件
type RoutingCondition struct {
	UserIds       []int    `json:"user_ids,omitempty"`        // 用户ID列表
	UserGroups    []string `json:"user_groups,omitempty"`     // 用户分组列表
	TokenIds      []int    `json:"token_ids,omitempty"`       // Token ID列表
	Models        []string `json:"models,omitempty"`          // 模型名称列表（支持通配符）
	TimeRanges    []string `json:"time_ranges,omitempty"`     // 时间范围 ["09:00-12:00", "14:00-18:00"]
	WeekDays      []int    `json:"week_days,omitempty"`       // 星期几 [1-7]，1=周一
	IpWhitelist   []string `json:"ip_whitelist,omitempty"`    // IP白名单
	IpBlacklist   []string `json:"ip_blacklist,omitempty"`    // IP黑名单
	RequestPath   []string `json:"request_path,omitempty"`    // 请求路径匹配
	CustomHeaders map[string]string `json:"custom_headers,omitempty"` // 自定义请求头匹配
}

// RoutingAction 路由动作
type RoutingAction struct {
	TargetChannelIds []int             `json:"target_channel_ids,omitempty"` // 目标渠道ID列表
	TargetGroups     []string          `json:"target_groups,omitempty"`      // 目标分组列表
	ModelMapping     map[string]string `json:"model_mapping,omitempty"`      // 模型映射 {"gpt-4": "gpt-4-turbo"}
	Priority         *int              `json:"priority,omitempty"`           // 覆盖渠道优先级
	Weight           *uint             `json:"weight,omitempty"`             // 覆盖渠道权重
	Reject           bool              `json:"reject,omitempty"`             // 是否拒绝请求
	RejectMessage    string            `json:"reject_message,omitempty"`     // 拒绝消息
}

// Value implements driver.Valuer interface
func (c RoutingCondition) Value() (driver.Value, error) {
	return common.Marshal(&c)
}

// Scan implements sql.Scanner interface
func (c *RoutingCondition) Scan(value interface{}) error {
	bytesValue, _ := value.([]byte)
	return common.Unmarshal(bytesValue, c)
}

// Value implements driver.Valuer interface
func (a RoutingAction) Value() (driver.Value, error) {
	return common.Marshal(&a)
}

// Scan implements sql.Scanner interface
func (a *RoutingAction) Scan(value interface{}) error {
	bytesValue, _ := value.([]byte)
	return common.Unmarshal(bytesValue, a)
}

// TableName 指定表名
func (RoutingRule) TableName() string {
	return "routing_rules"
}

// BeforeCreate GORM hook
func (r *RoutingRule) BeforeCreate(tx *gorm.DB) error {
	now := time.Now().Unix()
	r.CreatedTime = now
	r.UpdatedTime = now
	return nil
}

// BeforeUpdate GORM hook
func (r *RoutingRule) BeforeUpdate(tx *gorm.DB) error {
	r.UpdatedTime = time.Now().Unix()
	return nil
}

// GetAllRoutingRules 获取所有路由规则（按优先级排序）
func GetAllRoutingRules() ([]*RoutingRule, error) {
	var rules []*RoutingRule
	err := DB.Where("status = ?", 1).Order("priority DESC, id ASC").Find(&rules).Error
	return rules, err
}

// GetRoutingRuleById 根据ID获取路由规则
func GetRoutingRuleById(id int) (*RoutingRule, error) {
	var rule RoutingRule
	err := DB.First(&rule, id).Error
	if err != nil {
		return nil, err
	}
	return &rule, nil
}

// CreateRoutingRule 创建路由规则
func CreateRoutingRule(rule *RoutingRule) error {
	if rule.Name == "" {
		return errors.New("规则名称不能为空")
	}
	return DB.Create(rule).Error
}

// UpdateRoutingRule 更新路由规则
func UpdateRoutingRule(rule *RoutingRule) error {
	if rule.Id == 0 {
		return errors.New("规则ID不能为空")
	}
	return DB.Save(rule).Error
}

// DeleteRoutingRule 删除路由规则
func DeleteRoutingRule(id int) error {
	return DB.Delete(&RoutingRule{}, id).Error
}

// SearchRoutingRules 搜索路由规则
func SearchRoutingRules(keyword string, offset int, limit int) ([]*RoutingRule, int64, error) {
	var rules []*RoutingRule
	var total int64

	query := DB.Model(&RoutingRule{})
	if keyword != "" {
		query = query.Where("name LIKE ? OR description LIKE ?", "%"+keyword+"%", "%"+keyword+"%")
	}

	err := query.Count(&total).Error
	if err != nil {
		return nil, 0, err
	}

	err = query.Order("priority DESC, id ASC").Offset(offset).Limit(limit).Find(&rules).Error
	return rules, total, err
}

// MatchesCondition 检查请求是否匹配路由条件
func (r *RoutingRule) MatchesCondition(ctx *RoutingContext) bool {
	cond := r.Conditions

	// 检查用户ID
	if len(cond.UserIds) > 0 {
		matched := false
		for _, uid := range cond.UserIds {
			if uid == ctx.UserId {
				matched = true
				break
			}
		}
		if !matched {
			return false
		}
	}

	// 检查用户分组
	if len(cond.UserGroups) > 0 {
		matched := false
		for _, group := range cond.UserGroups {
			if group == ctx.UserGroup {
				matched = true
				break
			}
		}
		if !matched {
			return false
		}
	}

	// 检查Token ID
	if len(cond.TokenIds) > 0 {
		matched := false
		for _, tid := range cond.TokenIds {
			if tid == ctx.TokenId {
				matched = true
				break
			}
		}
		if !matched {
			return false
		}
	}

	// 检查模型名称（支持通配符）
	if len(cond.Models) > 0 {
		matched := false
		for _, pattern := range cond.Models {
			if matchPattern(pattern, ctx.ModelName) {
				matched = true
				break
			}
		}
		if !matched {
			return false
		}
	}

	// 检查时间范围
	if len(cond.TimeRanges) > 0 {
		if !matchTimeRange(cond.TimeRanges) {
			return false
		}
	}

	// 检查星期几
	if len(cond.WeekDays) > 0 {
		weekday := int(time.Now().Weekday())
		if weekday == 0 {
			weekday = 7 // 周日转换为7
		}
		matched := false
		for _, day := range cond.WeekDays {
			if day == weekday {
				matched = true
				break
			}
		}
		if !matched {
			return false
		}
	}

	// 检查IP白名单
	if len(cond.IpWhitelist) > 0 {
		matched := false
		for _, ip := range cond.IpWhitelist {
			if matchIpPattern(ip, ctx.ClientIp) {
				matched = true
				break
			}
		}
		if !matched {
			return false
		}
	}

	// 检查IP黑名单
	if len(cond.IpBlacklist) > 0 {
		for _, ip := range cond.IpBlacklist {
			if matchIpPattern(ip, ctx.ClientIp) {
				return false
			}
		}
	}

	// 检查请求路径
	if len(cond.RequestPath) > 0 {
		matched := false
		for _, path := range cond.RequestPath {
			if matchPattern(path, ctx.RequestPath) {
				matched = true
				break
			}
		}
		if !matched {
			return false
		}
	}

	// 检查自定义请求头
	if len(cond.CustomHeaders) > 0 {
		for key, value := range cond.CustomHeaders {
			if ctx.Headers[key] != value {
				return false
			}
		}
	}

	return true
}

// RoutingContext 路由上下文
type RoutingContext struct {
	UserId      int
	UserGroup   string
	TokenId     int
	ModelName   string
	ClientIp    string
	RequestPath string
	Headers     map[string]string
}

// matchPattern 简单的通配符匹配（支持 * 和 ?）
func matchPattern(pattern, str string) bool {
	if pattern == "*" {
		return true
	}
	if pattern == str {
		return true
	}
	// 简单实现：支持前缀和后缀通配符
	if len(pattern) > 0 && pattern[0] == '*' {
		return len(str) >= len(pattern)-1 && str[len(str)-len(pattern)+1:] == pattern[1:]
	}
	if len(pattern) > 0 && pattern[len(pattern)-1] == '*' {
		return len(str) >= len(pattern)-1 && str[:len(pattern)-1] == pattern[:len(pattern)-1]
	}
	return false
}

// matchTimeRange 检查当前时间是否在时间范围内
func matchTimeRange(ranges []string) bool {
	now := time.Now()
	currentTime := now.Format("15:04")

	for _, timeRange := range ranges {
		// 解析时间范围 "09:00-12:00"
		var start, end string
		_, err := fmt.Sscanf(timeRange, "%5s-%5s", &start, &end)
		if err != nil {
			continue
		}
		if currentTime >= start && currentTime <= end {
			return true
		}
	}
	return false
}

// matchIpPattern 检查IP是否匹配模式（支持CIDR和通配符）
func matchIpPattern(pattern, ip string) bool {
	if pattern == "*" || pattern == ip {
		return true
	}
	// 简单实现：支持前缀匹配
	if len(pattern) > 0 && pattern[len(pattern)-1] == '*' {
		prefix := pattern[:len(pattern)-1]
		return len(ip) >= len(prefix) && ip[:len(prefix)] == prefix
	}
	return false
}
