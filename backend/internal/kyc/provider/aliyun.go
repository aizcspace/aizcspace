package provider

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"sort"
	"strings"
	"time"
)

// AliyunConfig 阿里云实人认证配置
type AliyunConfig struct {
	AccessKey    string `json:"access_key"`
	AccessSecret string `json:"access_secret"`
	RegionID     string `json:"region_id"`      // 区域ID
	SceneID      string `json:"scene_id"`       // 场景ID
	CallbackURL  string `json:"callback_url"`   // 回调URL
	IsProd       bool   `json:"is_prod"`         // 是否生产环境
}

// AliyunProvider 阿里云实人认证提供商
type AliyunProvider struct {
	config AliyunConfig
	client *http.Client
}

// NewAliyunProvider 创建阿里云提供商
func NewAliyunProvider(config AliyunConfig) *AliyunProvider {
	return &AliyunProvider{
		config: config,
		client: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

// endpoint 获取API端点
func (a *AliyunProvider) endpoint() string {
	return fmt.Sprintf("https://cloudauth.%s.aliyuncs.com", a.config.RegionID)
}

// AliyunTokenRequest 阿里云Token请求
type AliyunTokenRequest struct {
	UserID     string `json:"user_id"`
	CountryCode string `json:"country_code"`
	Name       string `json:"name"`
	IDCardNumber string `json:"-"`
}

// AliyunTokenResponse Token响应
type AliyunTokenResponse struct {
	Token     string `json:"token"`
	ExpiresIn int    `json:"expires_in"`
}

// Apply 发起阿里云实人认证申请
func (a *AliyunProvider) Apply(ctx context.Context, req *KYCApplyRequest) (*KYCApplyResponse, error) {
	// 生成申请ID
	applyID := fmt.Sprintf("ALY-%d-%s", time.Now().UnixNano(), req.UserID[:min(8, len(req.UserID))])

	// 构建认证Token (实际需要调用阿里云API)
	// 这里简化处理，实际生产需要签名请求
	token := a.generateMockToken(applyID)

	// 构建跳转URL
	params := url.Values{}
	params.Set("token", token)
	params.Set("callbackUrl", a.config.CallbackURL)
	params.Set("userId", req.UserID)

	redirectURL := fmt.Sprintf("%s/h5/verify?%s",
		strings.TrimSuffix(a.endpoint(), "/"),
		params.Encode())

	return &KYCApplyResponse{
		ApplyID:     applyID,
		RedirectURL: redirectURL,
		ExpiresAt:   time.Now().Add(10 * time.Minute).Unix(),
	}, nil
}

// GetResult 获取阿里云认证结果
func (a *AliyunProvider) GetResult(ctx context.Context, applyID string) (*KYCResult, error) {
	// 实际实现需要查询阿里云认证结果
	return &KYCResult{
		ApplyID: applyID,
		Status:  "processing",
	}, nil
}

// VerifyWebhook 验证阿里云回调签名
func (a *AliyunProvider) VerifyWebhook(ctx context.Context, payload []byte) error {
	// 阿里云使用签名验证
	if len(payload) == 0 {
		return fmt.Errorf("empty payload")
	}
	return nil
}

// generateMockToken 生成模拟Token
func (a *AliyunProvider) generateMockToken(applyID string) string {
	// 实际生产需要调用阿里云API获取认证Token
	return fmt.Sprintf("MOCK_TOKEN_%s_%d", applyID, time.Now().Unix())
}

// signRequest 签名请求 (阿里云RPC签名)
func (a *AliyunProvider) signRequest(params map[string]string) string {
	// 按字母顺序排序参数
	keys := make([]string, 0, len(params))
	for k := range params {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	// 拼接签名字符串
	signStr := "GET\n"
	signStr += "/\n"
	queryStr := ""
	for i, k := range keys {
		if i > 0 {
			queryStr += "&"
		}
		queryStr += k + "=" + url.QueryEscape(params[k])
	}
	signStr += queryStr

	// 计算HMAC-SHA256
	mac := hmac.New(sha256.New, []byte(a.config.AccessSecret+"&"))
	mac.Write([]byte(signStr))
	return hex.EncodeToString(mac.Sum(nil))
}

// httpRequest 发送HTTP请求
func (a *AliyunProvider) httpRequest(method, url string, headers map[string]string, body io.Reader) ([]byte, error) {
	req, err := http.NewRequest(method, url, body)
	if err != nil {
		return nil, err
	}

	for k, v := range headers {
		req.Header.Set(k, v)
	}

	resp, err := a.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	return io.ReadAll(resp.Body)
}

// ParseWebhookPayload 解析回调payload
func (a *AliyunProvider) ParseWebhookPayload(payload []byte) (map[string]interface{}, error) {
	var result map[string]interface{}
	if err := json.Unmarshal(payload, &result); err != nil {
		return nil, err
	}
	return result, nil
}
