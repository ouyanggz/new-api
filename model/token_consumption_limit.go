package model

import (
	"database/sql/driver"
	"errors"
	"time"

	"github.com/QuantumNous/new-api/common"
	"gorm.io/gorm"
)

// TokenConsumptionLimit Token消耗限制配置
type TokenConsumptionLimit struct {
	Id              int                      `json:"id"`
	Name            string                   `json:"name" gorm:"index;not null"`
	Description     string                   `json:"description"`
	Status          int                      `json:"status" gorm:"default:1"` // 1=启用, 2=禁用
	TargetType      int                      `json:"target_type"`             // 1=用户, 2=Token, 3=用户组
	TargetIds       string                   `json:"target_ids" gorm:"type:text"` // 目标ID列表，逗号分隔
	TimeWindow      int                      `json:"time_window"`             // 时间窗口（秒），如86400表示1天
	TokenLimit      int64                    `json:"token_limit"`             // Token限制数量
	Action          TokenLimitAction         `json:"action" gorm:"type:json"` // 限流动作
	CreatedTime     int64                    `json:"created_time" gorm:"bigint"`
	UpdatedTime     int64                    `json:"updated_time" gorm:"bigint"`
}

// TokenLimitAction 限流动作
type TokenLimitAction struct {
	Type            int     `json:"type"`                       // 1=拒绝请求, 2=降低优先级, 3=限制速率, 4=切换渠道
	RejectMessage   string  `json:"reject_message,omitempty"`   // 拒绝消息
	RateLimit       *int    `json:"rate_limit,omitempty"`       // 速率限制（请求/分钟）
	FallbackGroup   string  `json:"fallback_group,omitempty"`   // 降级分组
	FallbackChannel []int   `json:"fallback_channel,omitempty"` // 降级渠道ID列表
	NotifyAdmin     bool    `json:"notify_admin,omitempty"`     // 是否通知管理员
}

// Value implements driver.Valuer interface
func (a TokenLimitAction) Value() (driver.Value, error) {
	return common.Marshal(&a)
}

// Scan implements sql.Scanner interface
func (a *TokenLimitAction) Scan(value interface{}) error {
	bytesValue, _ := value.([]byte)
	return common.Unmarshal(bytesValue, a)
}

// TableName 指定表名
func (TokenConsumptionLimit) TableName() string {
	return "token_consumption_limits"
}

// BeforeCreate GORM hook
func (t *TokenConsumptionLimit) BeforeCreate(tx *gorm.DB) error {
	now := time.Now().Unix()
	t.CreatedTime = now
	t.UpdatedTime = now
	return nil
}

// BeforeUpdate GORM hook
func (t *TokenConsumptionLimit) BeforeUpdate(tx *gorm.DB) error {
	t.UpdatedTime = time.Now().Unix()
	return nil
}

// GetAllTokenConsumptionLimits 获取所有Token消耗限制配置
func GetAllTokenConsumptionLimits() ([]*TokenConsumptionLimit, error) {
	var limits []*TokenConsumptionLimit
	err := DB.Where("status = ?", 1).Find(&limits).Error
	return limits, err
}

// GetTokenConsumptionLimitById 根据ID获取Token消耗限制配置
func GetTokenConsumptionLimitById(id int) (*TokenConsumptionLimit, error) {
	var limit TokenConsumptionLimit
	err := DB.First(&limit, id).Error
	if err != nil {
		return nil, err
	}
	return &limit, nil
}

// CreateTokenConsumptionLimit 创建Token消耗限制配置
func CreateTokenConsumptionLimit(limit *TokenConsumptionLimit) error {
	if limit.Name == "" {
		return errors.New("配置名称不能为空")
	}
	if limit.TokenLimit <= 0 {
		return errors.New("Token限制必须大于0")
	}
	if limit.TimeWindow <= 0 {
		return errors.New("时间窗口必须大于0")
	}
	return DB.Create(limit).Error
}

// UpdateTokenConsumptionLimit 更新Token消耗限制配置
func UpdateTokenConsumptionLimit(limit *TokenConsumptionLimit) error {
	if limit.Id == 0 {
		return errors.New("配置ID不能为空")
	}
	return DB.Save(limit).Error
}

// DeleteTokenConsumptionLimit 删除Token消耗限制配置
func DeleteTokenConsumptionLimit(id int) error {
	return DB.Delete(&TokenConsumptionLimit{}, id).Error
}

// SearchTokenConsumptionLimits 搜索Token消耗限制配置
func SearchTokenConsumptionLimits(keyword string, offset int, limit int) ([]*TokenConsumptionLimit, int64, error) {
	var limits []*TokenConsumptionLimit
	var total int64

	query := DB.Model(&TokenConsumptionLimit{})
	if keyword != "" {
		query = query.Where("name LIKE ? OR description LIKE ?", "%"+keyword+"%", "%"+keyword+"%")
	}

	err := query.Count(&total).Error
	if err != nil {
		return nil, 0, err
	}

	err = query.Order("id DESC").Offset(offset).Limit(limit).Find(&limits).Error
	return limits, total, err
}

// GetTokenConsumptionInWindow 获取指定时间窗口内的Token消耗量
func GetTokenConsumptionInWindow(targetType int, targetId int, windowSeconds int) (int64, error) {
	var totalTokens int64
	startTime := time.Now().Unix() - int64(windowSeconds)

	query := LOG_DB.Model(&Log{}).
		Where("created_at >= ?", startTime).
		Where("type = ?", LogTypeConsume)

	switch targetType {
	case 1: // 用户
		query = query.Where("user_id = ?", targetId)
	case 2: // Token
		query = query.Where("token_id = ?", targetId)
	case 3: // 用户组
		// 需要先获取该组的所有用户
		var users []*User
		err := DB.Where("group = ?", targetId).Find(&users).Error
		if err != nil {
			return 0, err
		}
		userIds := make([]int, len(users))
		for i, u := range users {
			userIds[i] = u.Id
		}
		if len(userIds) > 0 {
			query = query.Where("user_id IN ?", userIds)
		}
	}

	err := query.Select("COALESCE(SUM(prompt_tokens + completion_tokens), 0)").Scan(&totalTokens).Error
	return totalTokens, err
}

// GetUserTokenConsumptionInWindow 获取用户在指定时间窗口内的Token消耗量
func GetUserTokenConsumptionInWindow(userId int, windowSeconds int) (int64, error) {
	return GetTokenConsumptionInWindow(1, userId, windowSeconds)
}

// GetTokenKeyConsumptionInWindow 获取Token在指定时间窗口内的Token消耗量
func GetTokenKeyConsumptionInWindow(tokenId int, windowSeconds int) (int64, error) {
	return GetTokenConsumptionInWindow(2, tokenId, windowSeconds)
}
