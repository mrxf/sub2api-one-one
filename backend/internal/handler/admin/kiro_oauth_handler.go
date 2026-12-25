package admin

import (
	"errors"
	"fmt"
	"net/http"
	"strings"

	"github.com/Wei-Shaw/sub2api/internal/handler/dto"
	"github.com/Wei-Shaw/sub2api/internal/pkg/response"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
)

type KiroOAuthHandler struct {
	kiroOAuthService   *service.KiroOAuthService
	adminService       service.AdminService
	accountTestService *service.AccountTestService
}

func NewKiroOAuthHandler(
	kiroOAuthService *service.KiroOAuthService,
	adminService service.AdminService,
	accountTestService *service.AccountTestService,
) *KiroOAuthHandler {
	return &KiroOAuthHandler{
		kiroOAuthService:   kiroOAuthService,
		adminService:       adminService,
		accountTestService: accountTestService,
	}
}

type KiroGenerateAuthURLRequest struct {
	ProxyID  *int64 `json:"proxy_id"`
	Provider string `json:"provider"`
}

func (h *KiroOAuthHandler) GenerateAuthURL(c *gin.Context) {
	var req KiroGenerateAuthURLRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "请求无效: "+err.Error())
		return
	}
	result, err := h.kiroOAuthService.GenerateAuthURL(c.Request.Context(), &service.KiroGenerateAuthURLInput{
		ProxyID:  req.ProxyID,
		Provider: req.Provider,
	})
	if err != nil {
		response.BadRequest(c, "生成授权链接失败: "+err.Error())
		return
	}
	response.Success(c, result)
}

type KiroGenerateIDCAuthURLRequest struct {
	ProxyID  *int64 `json:"proxy_id"`
	StartURL string `json:"start_url"`
	Region   string `json:"region"`
}

func (h *KiroOAuthHandler) GenerateIDCAuthURL(c *gin.Context) {
	var req KiroGenerateIDCAuthURLRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "请求无效: "+err.Error())
		return
	}
	result, err := h.kiroOAuthService.GenerateIDCAuthURL(c.Request.Context(), &service.KiroGenerateIDCAuthURLInput{
		ProxyID:  req.ProxyID,
		StartURL: req.StartURL,
		Region:   req.Region,
	})
	if err != nil {
		response.BadRequest(c, "生成 IDC 授权链接失败: "+err.Error())
		return
	}
	response.Success(c, result)
}

type KiroExchangeCodeRequest struct {
	SessionID    string `json:"session_id" binding:"required"`
	State        string `json:"state" binding:"required"`
	Code         string `json:"code" binding:"required"`
	CallbackPath string `json:"callback_path"`
	LoginOption  string `json:"login_option"`
	ProxyID      *int64 `json:"proxy_id"`
}

func (h *KiroOAuthHandler) ExchangeCode(c *gin.Context) {
	var req KiroExchangeCodeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "请求无效: "+err.Error())
		return
	}
	tokenInfo, err := h.kiroOAuthService.ExchangeCode(c.Request.Context(), &service.KiroExchangeCodeInput{
		SessionID:    req.SessionID,
		State:        req.State,
		Code:         req.Code,
		CallbackPath: req.CallbackPath,
		LoginOption:  req.LoginOption,
		ProxyID:      req.ProxyID,
	})
	if err != nil {
		response.BadRequest(c, "Token 交换失败: "+err.Error())
		return
	}
	response.Success(c, tokenInfo)
}

type KiroRefreshTokenRequest struct {
	RefreshToken  string `json:"refresh_token" binding:"required"`
	AuthMethod    string `json:"auth_method"`
	Provider      string `json:"provider"`
	ClientID      string `json:"client_id"`
	ClientSecret  string `json:"client_secret"`
	StartURL      string `json:"start_url"`
	Region        string `json:"region"`
	ProfileArn    string `json:"profile_arn"`
	TokenEndpoint string `json:"token_endpoint"`
	IssuerURL     string `json:"issuer_url"`
	Scopes        string `json:"scopes"`
	ProxyID       *int64 `json:"proxy_id"`
}

func (h *KiroOAuthHandler) RefreshToken(c *gin.Context) {
	var req KiroRefreshTokenRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "请求无效: "+err.Error())
		return
	}
	tokenInfo, err := h.kiroOAuthService.RefreshToken(c.Request.Context(), &service.KiroRefreshTokenInput{
		RefreshToken:  req.RefreshToken,
		AuthMethod:    req.AuthMethod,
		Provider:      req.Provider,
		ClientID:      req.ClientID,
		ClientSecret:  req.ClientSecret,
		StartURL:      req.StartURL,
		Region:        req.Region,
		ProfileArn:    req.ProfileArn,
		TokenEndpoint: req.TokenEndpoint,
		IssuerURL:     req.IssuerURL,
		Scopes:        req.Scopes,
		ProxyID:       req.ProxyID,
	})
	if err != nil {
		response.BadRequest(c, "刷新 Kiro Token 失败: "+err.Error())
		return
	}
	response.Success(c, tokenInfo)
}

type KiroImportTokenRequest struct {
	TokenJSON              string `json:"token_json" binding:"required"`
	DeviceRegistrationJSON string `json:"device_registration_json"`
}

func (h *KiroOAuthHandler) ImportToken(c *gin.Context) {
	var req KiroImportTokenRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "请求无效: "+err.Error())
		return
	}
	items, err := h.kiroOAuthService.ParseImportedAccounts(&service.KiroImportTokenInput{
		TokenJSON:              req.TokenJSON,
		DeviceRegistrationJSON: req.DeviceRegistrationJSON,
	})
	if err != nil {
		response.BadRequest(c, "导入 Kiro Token 失败: "+err.Error())
		return
	}
	if len(items) == 0 || items[0].TokenInfo == nil {
		response.BadRequest(c, "未在 JSON 中解析到有效的 Kiro 账号")
		return
	}
	response.Success(c, items[0].TokenInfo)
}

func (h *KiroOAuthHandler) ParseImport(c *gin.Context) {
	var req KiroImportTokenRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "请求无效: "+err.Error())
		return
	}
	items, err := h.kiroOAuthService.ParseImportedAccounts(&service.KiroImportTokenInput{
		TokenJSON:              req.TokenJSON,
		DeviceRegistrationJSON: req.DeviceRegistrationJSON,
	})
	if err != nil {
		response.BadRequest(c, "解析 Kiro 导入数据失败: "+err.Error())
		return
	}
	response.Success(c, gin.H{
		"total":    len(items),
		"accounts": items,
	})
}

type KiroBatchImportAccountsRequest struct {
	TokenJSON               string   `json:"token_json" binding:"required"`
	DeviceRegistrationJSON  string   `json:"device_registration_json"`
	NamePrefix              string   `json:"name_prefix"`
	GroupIDs                []int64  `json:"group_ids"`
	ProxyID                 *int64   `json:"proxy_id"`
	Concurrency             int      `json:"concurrency"`
	Priority                int      `json:"priority"`
	RateMultiplier          *float64 `json:"rate_multiplier"`
	MixedScheduling         bool     `json:"mixed_scheduling"`
	SyncModels              bool     `json:"sync_models"`
	ConfirmMixedChannelRisk *bool    `json:"confirm_mixed_channel_risk"`
	PackageCostRMB          *float64 `json:"package_cost_rmb"`
	PackageCredits          *float64 `json:"package_credits"`
	RiskLossRate            *float64 `json:"risk_loss_rate"`
}

type KiroBatchImportItemResult struct {
	Index        int          `json:"index"`
	Name         string       `json:"name"`
	Success      bool         `json:"success"`
	Account      *dto.Account `json:"account,omitempty"`
	SyncedModels int          `json:"synced_models,omitempty"`
	Warning      string       `json:"warning,omitempty"`
	Error        string       `json:"error,omitempty"`
}

// ImportAccounts creates one or multiple Kiro accounts directly from kiro-account-manager / Kiro IDE / Kiro CLI JSON.
func (h *KiroOAuthHandler) ImportAccounts(c *gin.Context) {
	if h.adminService == nil {
		response.InternalError(c, "Admin service is not configured")
		return
	}
	var req KiroBatchImportAccountsRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "请求无效: "+err.Error())
		return
	}
	if req.PackageCostRMB != nil && *req.PackageCostRMB < 0 {
		response.BadRequest(c, "package_cost_rmb 必须 >= 0")
		return
	}
	if req.PackageCredits != nil && *req.PackageCredits < 0 {
		response.BadRequest(c, "package_credits 必须 >= 0")
		return
	}
	if req.RiskLossRate != nil && (*req.RiskLossRate < 0 || *req.RiskLossRate >= 1) {
		response.BadRequest(c, "risk_loss_rate 必须在 [0, 1) 范围内")
		return
	}
	items, err := h.kiroOAuthService.ParseImportedAccounts(&service.KiroImportTokenInput{
		TokenJSON:              req.TokenJSON,
		DeviceRegistrationJSON: req.DeviceRegistrationJSON,
	})
	if err != nil {
		response.BadRequest(c, "解析 Kiro 账号 JSON 失败: "+err.Error())
		return
	}
	concurrency := req.Concurrency
	if concurrency <= 0 {
		concurrency = 5
	}
	priority := req.Priority
	if priority <= 0 {
		priority = 1
	}

	ctx := c.Request.Context()
	skipMixedCheck := req.ConfirmMixedChannelRisk != nil && *req.ConfirmMixedChannelRisk
	if !skipMixedCheck && len(req.GroupIDs) > 0 {
		if mixedCheckErr := h.adminService.CheckMixedChannelRisk(ctx, 0, service.PlatformKiro, req.GroupIDs); mixedCheckErr != nil {
			var mixedErr *service.MixedChannelError
			if errors.As(mixedCheckErr, &mixedErr) {
				c.JSON(http.StatusConflict, gin.H{
					"error":   "mixed_channel_warning",
					"message": mixedErr.Error(),
					"details": gin.H{
						"group_id":         mixedErr.GroupID,
						"group_name":       mixedErr.GroupName,
						"current_platform": mixedErr.CurrentPlatform,
						"other_platform":   mixedErr.OtherPlatform,
					},
				})
				return
			}
		}
	}
	results := make([]KiroBatchImportItemResult, 0, len(items))
	createdCount := 0
	for idx, item := range items {
		name := strings.TrimSpace(item.Name)
		if prefix := strings.TrimSpace(req.NamePrefix); prefix != "" {
			if name != "" {
				name = prefix + "-" + name
			} else {
				name = fmt.Sprintf("%s-%d", prefix, idx+1)
			}
		}
		if name == "" {
			name = fmt.Sprintf("Kiro-%d", idx+1)
		}
		extra := item.Extra
		if extra == nil {
			extra = make(map[string]any)
		}
		if req.MixedScheduling {
			extra["mixed_scheduling"] = true
		}
		if req.PackageCostRMB != nil && *req.PackageCostRMB > 0 {
			extra[service.KiroExtraKeyPackageCostRMB] = *req.PackageCostRMB
		}
		if req.PackageCredits != nil && *req.PackageCredits > 0 {
			extra[service.KiroExtraKeyPackageCredits] = *req.PackageCredits
		}
		if req.RiskLossRate != nil {
			extra[service.KiroExtraKeyRiskLossRate] = *req.RiskLossRate
		}
		creds := item.Credentials
		if len(item.ModelMapping) > 0 {
			mappingAny := make(map[string]any, len(item.ModelMapping))
			for k, v := range item.ModelMapping {
				mappingAny[k] = v
			}
			creds["model_mapping"] = mappingAny
		}

		acc, createErr := h.adminService.CreateAccount(ctx, &service.CreateAccountInput{
			Name:                  name,
			Platform:              service.PlatformKiro,
			Type:                  service.AccountTypeOAuth,
			Credentials:           creds,
			Extra:                 extra,
			ProxyID:               req.ProxyID,
			Concurrency:           concurrency,
			Priority:              priority,
			GroupIDs:              req.GroupIDs,
			RateMultiplier:        req.RateMultiplier,
			SkipMixedChannelCheck: skipMixedCheck,
		})
		if createErr != nil {
			results = append(results, KiroBatchImportItemResult{
				Index:   idx,
				Name:    name,
				Success: false,
				Error:   createErr.Error(),
			})
			continue
		}
		createdCount++

		resItem := KiroBatchImportItemResult{
			Index:        idx,
			Name:         name,
			Success:      true,
			SyncedModels: len(item.ModelMapping),
		}
		if !item.SupportsRefreshToken {
			resItem.Warning = "该 IdC 客户端注册缺少 REFRESH_TOKEN 授权，AccessToken 过期后无法自动续期，建议重新通过无端口 redirectUri 授权。"
		}

		// Optionally refresh live model catalog from management.{region}.kiro.dev
		if req.SyncModels && h.accountTestService != nil {
			if catalog, syncErr := h.accountTestService.SyncUpstreamModelCatalog(ctx, acc); syncErr == nil && catalog != nil && len(catalog.Models) > 0 {
				mappingAny := make(map[string]any, len(catalog.Models))
				for _, modelName := range catalog.Models {
					target := modelName
					if meta, ok := catalog.Metadata[modelName]; ok && strings.TrimSpace(meta.ID) != "" {
						target = strings.TrimSpace(meta.ID)
					}
					mappingAny[modelName] = target
				}
				creds["model_mapping"] = mappingAny
				if updated, updErr := h.adminService.UpdateAccount(ctx, acc.ID, &service.UpdateAccountInput{
					Credentials: creds,
				}); updErr == nil && updated != nil {
					acc = updated
					resItem.SyncedModels = len(mappingAny)
				}
			}
		}

		resItem.Account = dto.AccountFromService(acc)
		results = append(results, resItem)
	}

	response.Success(c, gin.H{
		"total":   len(items),
		"created": createdCount,
		"failed":  len(items) - createdCount,
		"results": results,
	})
}
