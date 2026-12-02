package provider

import (
	"errors"
	"fmt"
	"net/http"
	"regexp"
	"strings"

	"github.com/gin-gonic/gin"
)

// forbiddenForwardHeaders 是从客户端请求转发到上游时必须剔除的头集合。
// 采用小写 key 做大小写无关匹配。
var forbiddenForwardHeaders = map[string]struct{}{
	// 逐跳 / 连接管理
	"connection":          {},
	"proxy-connection":    {},
	"keep-alive":          {},
	"proxy-authenticate":  {},
	"proxy-authorization": {},
	"te":                  {},
	"trailer":             {},
	"transfer-encoding":   {},
	"upgrade":             {},

	// 凭据：客户端携带的是网关自己的凭据，不能泄露给上游
	"authorization": {},
	"x-api-key":     {},
	"cookie":        {},
	"set-cookie":    {},

	// 传输：由网关重新计算或由传输层处理
	"host":            {},
	"content-length":  {},
	"accept-encoding": {},

	// 来源：客户端可伪造，且通常无需透传给模型厂商
	"x-forwarded-for": {},
	"x-real-ip":       {},
	"forwarded":       {},
}

// 自定义头额外的禁止项：这些头由网关统一设置，测试自定义头不应覆盖。
var forbiddenCustomHeaders = map[string]struct{}{
	"content-type": {},
}

var headerNamePattern = regexp.MustCompile(`^[A-Za-z0-9!#$%&'*+\-.^_` + "`" + `|~]+$`)

// applyClientHeaders 将客户端请求头复制到上游请求。
// 只剔除黑名单中的头，其余（含网关不认识的厂商会话头）原样保留。
// 调用方应在调用本函数之后写入鉴权头与 Content-Type，确保鉴权不可被覆盖。
func applyClientHeaders(c *gin.Context, req *http.Request) {
	for name, values := range c.Request.Header {
		if isForbiddenForwardHeader(name) {
			continue
		}
		req.Header[name] = append([]string(nil), values...)
	}
}

// isForbiddenForwardHeader 判断请求头是否在透传黑名单中。
func isForbiddenForwardHeader(name string) bool {
	_, ok := forbiddenForwardHeaders[strings.ToLower(strings.TrimSpace(name))]
	return ok
}

// ValidateCustomHeaders 校验测试界面提交的自定义请求头。
// 返回的错误可直接作为 400 响应消息。
func ValidateCustomHeaders(headers map[string]string) error {
	for name, value := range headers {
		trimmed := strings.TrimSpace(name)
		if trimmed == "" {
			return errors.New("自定义请求头名称不能为空")
		}
		if !headerNamePattern.MatchString(trimmed) {
			return fmt.Errorf("自定义请求头名称非法: %s", name)
		}
		lower := strings.ToLower(trimmed)
		if _, ok := forbiddenForwardHeaders[lower]; ok {
			return fmt.Errorf("自定义请求头不允许使用: %s", name)
		}
		if _, ok := forbiddenCustomHeaders[lower]; ok {
			return fmt.Errorf("自定义请求头不允许使用: %s", name)
		}
		if strings.ContainsAny(value, "\r\n") {
			return fmt.Errorf("自定义请求头值不允许包含换行: %s", name)
		}
	}
	return nil
}
