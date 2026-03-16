package middleware

import (
	"net/http"

	"github.com/QuantumNous/new-api/i18n"
	"github.com/QuantumNous/new-api/service"
	"github.com/gin-gonic/gin"
)

// TokenConsumptionLimitCheck Token消耗限制检查中间件
func TokenConsumptionLimitCheck() func(c *gin.Context) {
	return func(c *gin.Context) {
		// 检查Token消耗限制
		err := service.CheckTokenConsumptionLimit(c)
		if err != nil {
			abortWithOpenAiMessage(c, http.StatusTooManyRequests, i18n.T(c, "token_consumption_limit_exceeded")+": "+err.Error())
			return
		}
		c.Next()
	}
}
