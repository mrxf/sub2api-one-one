package kiro

import (
	"crypto/sha1"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/url"
	"strconv"
	"strings"
)

// ImportedAccountRecord represents a normalized Kiro account imported from
// kiro-account-manager (single or batch array), Kiro IDE, or Kiro CLI JSON files.
type ImportedAccountRecord struct {
	TokenData            TokenData              `json:"tokenData"`
	Label                string                 `json:"label,omitempty"`
	Email                string                 `json:"email,omitempty"`
	UserID               string                 `json:"userId,omitempty"`
	MachineID            string                 `json:"machineId,omitempty"`
	Status               string                 `json:"status,omitempty"`
	Enabled              bool                   `json:"enabled"`
	ProxyURL             string                 `json:"proxyUrl,omitempty"`
	UsageData            map[string]any         `json:"usageData,omitempty"`
	AvailableModelsCache map[string]any         `json:"availableModelsCache,omitempty"`
	AvailableModels      []AvailableModelEntry  `json:"availableModels,omitempty"`
	SupportsRefreshToken bool                   `json:"supportsRefreshToken"`
}

type accountManagerProxyConfig struct {
	Enabled  bool   `json:"enabled"`
	Protocol string `json:"protocol"`
	Host     string `json:"host"`
	Port     int    `json:"port"`
	Username string `json:"username,omitempty"`
	Password string `json:"password,omitempty"`
}

func (p *accountManagerProxyConfig) toProxyURL() string {
	if p == nil || !p.Enabled {
		return ""
	}
	host := strings.TrimSpace(p.Host)
	if host == "" || p.Port <= 0 {
		return ""
	}
	scheme := "http"
	if strings.EqualFold(strings.TrimSpace(p.Protocol), "socks5") || strings.EqualFold(strings.TrimSpace(p.Protocol), "socks5h") {
		scheme = "socks5"
	}
	u := &url.URL{
		Scheme: scheme,
		Host:   fmt.Sprintf("%s:%d", host, p.Port),
	}
	user := strings.TrimSpace(p.Username)
	if user != "" {
		if p.Password != "" {
			u.User = url.UserPassword(user, p.Password)
		} else {
			u.User = url.User(user)
		}
	}
	return u.String()
}

// NormalizeStartURL strips whitespace and trailing slashes to match Kiro IDE/CLI canonical form.
func NormalizeStartURL(startURL string) string {
	return strings.TrimRight(strings.TrimSpace(startURL), "/")
}

// CalculateClientIDHash computes Kiro IDE/CLI's sha1(JSON.stringify({"startUrl": normalized})).
func CalculateClientIDHash(startURL string) string {
	normalized := NormalizeStartURL(startURL)
	if normalized == "" {
		return ""
	}
	encoded, err := json.Marshal(struct {
		StartURL string `json:"startUrl"`
	}{StartURL: normalized})
	if err != nil {
		return ""
	}
	sum := sha1.Sum(encoded)
	return hex.EncodeToString(sum[:])
}

// ExtractStartURLFromClientSecret extracts initiateLoginUri from an AWS SSO OIDC clientSecret JWT payload.
func ExtractStartURLFromClientSecret(clientSecret string) string {
	serialized, ok := decodeClientSecretSerialized(clientSecret)
	if !ok {
		return ""
	}
	uri, _ := serialized["initiateLoginUri"].(string)
	return NormalizeStartURL(uri)
}

// ClientSupportsRefreshToken inspects an AWS SSO OIDC clientSecret JWT to verify enabledGrants.REFRESH_TOKEN exists.
// Non-JWT secrets conservatively return true.
func ClientSupportsRefreshToken(clientSecret string) bool {
	serialized, ok := decodeClientSecretSerialized(clientSecret)
	if !ok {
		return true
	}
	grants, hasGrantsKey := serialized["enabledGrants"]
	if !hasGrantsKey {
		return true
	}
	grantsMap, ok := grants.(map[string]any)
	if !ok || grantsMap == nil {
		return false
	}
	_, hasRefresh := grantsMap["REFRESH_TOKEN"]
	return hasRefresh
}

func decodeClientSecretSerialized(clientSecret string) (map[string]any, bool) {
	parts := strings.Split(strings.TrimSpace(clientSecret), ".")
	if len(parts) < 2 {
		return nil, false
	}
	decoded, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		// Fallback to padded URL/Std base64 if needed
		decoded, err = base64.URLEncoding.DecodeString(parts[1])
		if err != nil {
			return nil, false
		}
	}
	var payload map[string]any
	if err := json.Unmarshal(decoded, &payload); err != nil {
		return nil, false
	}
	serializedStr, ok := payload["serialized"].(string)
	if !ok || strings.TrimSpace(serializedStr) == "" {
		return nil, false
	}
	var serialized map[string]any
	if err := json.Unmarshal([]byte(serializedStr), &serialized); err != nil {
		return nil, false
	}
	return serialized, true
}

// CanonicalKiroProvider normalizes provider aliases from kiro-account-manager, Kiro IDE, and Kiro CLI.
func CanonicalKiroProvider(rawProvider, authMethod, startURL, clientSecret, tokenEndpoint string) string {
	am := CanonicalKiroAuthMethod(authMethod, clientSecret, tokenEndpoint)
	if am == "external_idp" {
		return ProviderExternalIdp
	}
	switch strings.ToLower(strings.TrimSpace(rawProvider)) {
	case "google":
		return ProviderGoogle
	case "github":
		return ProviderGithub
	case "builderid", "builder_id", "aws-builder-id":
		return ProviderBuilderId
	case "enterprise", "iam_sso", "internal":
		return ProviderEnterprise
	case "externalidp", "external_idp", "microsoft", "entra", "azuread":
		return ProviderExternalIdp
	}
	if am == "idc" {
		effectiveStartURL := NormalizeStartURL(startURL)
		if effectiveStartURL == "" {
			effectiveStartURL = ExtractStartURLFromClientSecret(clientSecret)
		}
		if effectiveStartURL != "" && effectiveStartURL != BuilderIDStartURL {
			return ProviderEnterprise
		}
		return ProviderBuilderId
	}
	return ""
}

// CanonicalKiroAuthMethod normalizes authMethod values ("IdC", "idc", "social", "external_idp").
func CanonicalKiroAuthMethod(rawAuthMethod, clientSecret, tokenEndpoint string) string {
	switch strings.ToLower(strings.TrimSpace(rawAuthMethod)) {
	case "idc", "aws_idc", "sso":
		return "idc"
	case "external_idp", "externalidp":
		return "external_idp"
	case "social", "oauth":
		return "social"
	}
	if strings.TrimSpace(tokenEndpoint) != "" {
		return "external_idp"
	}
	if strings.TrimSpace(clientSecret) != "" {
		return "idc"
	}
	return "social"
}

// ParseKiroAccountImport parses single or batch Kiro account JSON from:
// 1. kiro-account-manager exports (JSON array `[...]` or single account object `{...}`, camelCase / snake_case)
// 2. Kiro IDE `kiro-auth-token.json` (+ optional `deviceRegistrationJSON` `{clientId, clientSecret}`)
// 3. Kiro CLI `auth_kv` token objects (`access_token`, `refresh_token`, `expires_at`, `region`, `start_url`, `oauth_flow`)
func ParseKiroAccountImport(rawJSON string, deviceRegistrationJSON string) ([]ImportedAccountRecord, error) {
	trimmed := strings.TrimSpace(rawJSON)
	if trimmed == "" {
		return nil, fmt.Errorf("kiro import JSON is empty")
	}

	var rawItems []map[string]any
	if strings.HasPrefix(trimmed, "[") {
		if err := json.Unmarshal([]byte(trimmed), &rawItems); err != nil {
			return nil, fmt.Errorf("failed to parse kiro account array JSON: %w", err)
		}
	} else {
		var single map[string]any
		if err := json.Unmarshal([]byte(trimmed), &single); err != nil {
			return nil, fmt.Errorf("failed to parse kiro account JSON: %w", err)
		}
		// Also support wrapper {"accounts": [...]}
		if arr, ok := single["accounts"].([]any); ok && len(arr) > 0 {
			for _, item := range arr {
				if m, ok := item.(map[string]any); ok {
					rawItems = append(rawItems, m)
				}
			}
		} else {
			rawItems = []map[string]any{single}
		}
	}

	if len(rawItems) == 0 {
		return nil, fmt.Errorf("no kiro accounts found in JSON")
	}

	var reg deviceRegistration
	if strings.TrimSpace(deviceRegistrationJSON) != "" {
		if err := json.Unmarshal([]byte(deviceRegistrationJSON), &reg); err != nil {
			return nil, fmt.Errorf("failed to parse device registration JSON: %w", err)
		}
	}

	records := make([]ImportedAccountRecord, 0, len(rawItems))
	for idx, item := range rawItems {
		rec, err := parseSingleKiroAccountMap(item, reg)
		if err != nil {
			return nil, fmt.Errorf("account[%d]: %w", idx, err)
		}
		records = append(records, *rec)
	}
	return records, nil
}

func parseSingleKiroAccountMap(m map[string]any, reg deviceRegistration) (*ImportedAccountRecord, error) {
	getStr := func(keys ...string) string {
		for _, k := range keys {
			if v, ok := m[k]; ok && v != nil {
				switch val := v.(type) {
				case string:
					if s := strings.TrimSpace(val); s != "" {
						return s
					}
				case float64:
					return strconv.FormatInt(int64(val), 10)
				}
			}
		}
		return ""
	}

	accessToken := getStr("accessToken", "access_token")
	refreshToken := getStr("refreshToken", "refresh_token")
	if accessToken == "" && refreshToken == "" {
		return nil, fmt.Errorf("both accessToken and refreshToken are empty")
	}

	clientID := getStr("clientId", "client_id")
	clientSecret := getStr("clientSecret", "client_secret")
	clientIDHash := getStr("clientIdHash", "client_id_hash")
	if (clientID == "" || clientSecret == "") && (reg.ClientID != "" || reg.ClientSecret != "") {
		if clientID == "" {
			clientID = strings.TrimSpace(reg.ClientID)
		}
		if clientSecret == "" {
			clientSecret = strings.TrimSpace(reg.ClientSecret)
		}
	}

	tokenEndpoint := getStr("tokenEndpoint", "token_endpoint")
	issuerURL := getStr("issuerUrl", "issuer_url")
	scopes := getStr("scopes")
	rawAuthMethod := getStr("authMethod", "auth_method", "oauth_flow")
	if strings.EqualFold(rawAuthMethod, "PKCE") && (clientID != "" || clientSecret != "") {
		rawAuthMethod = "idc"
	}
	authMethod := CanonicalKiroAuthMethod(rawAuthMethod, clientSecret, tokenEndpoint)

	startURL := NormalizeStartURL(getStr("startUrl", "start_url"))
	if startURL == "" && clientSecret != "" {
		startURL = ExtractStartURLFromClientSecret(clientSecret)
	}

	provider := CanonicalKiroProvider(getStr("provider"), authMethod, startURL, clientSecret, tokenEndpoint)
	if !IsValidKiroProvider(provider) {
		return nil, fmt.Errorf("unsupported or missing kiro provider %q (must be one of Google/Github/BuilderId/Enterprise/ExternalIdp)", getStr("provider"))
	}

	if authMethod == "idc" {
		if startURL == "" && provider == ProviderBuilderId {
			startURL = BuilderIDStartURL
		}
		if clientIDHash == "" && startURL != "" {
			clientIDHash = CalculateClientIDHash(startURL)
		}
	}
	if authMethod == "external_idp" {
		if refreshToken == "" || clientID == "" || tokenEndpoint == "" {
			return nil, fmt.Errorf("kiro external_idp import requires refreshToken, clientId, and tokenEndpoint")
		}
	}

	region := NormalizeRegion(getStr("region"))
	profileArn := getStr("profileArn", "profile_arn")
	email := getStr("email")
	userID := getStr("userId", "user_id")
	label := getStr("label", "name")
	if label == "" {
		switch {
		case email != "":
			label = email
		case userID != "":
			label = userID
		default:
			label = "Kiro-" + provider
		}
	}

	expiresAt := getStr("expiresAt", "expires_at")
	if expiresAt != "" {
		normalized, err := normalizeKiroExpiresAt(expiresAt)
		if err != nil {
			return nil, fmt.Errorf("failed to parse expiresAt %q: %w", expiresAt, err)
		}
		expiresAt = normalized
	}

	machineID := getStr("machineId", "machine_id")
	if normalizedMachineID, ok := NormalizeMachineID(machineID); ok {
		machineID = normalizedMachineID
	} else {
		machineID = ""
	}

	enabled := true
	if rawEnabled, ok := m["enabled"].(bool); ok {
		enabled = rawEnabled
	}

	var proxyURL string
	if rawProxy, ok := m["proxyConfig"].(map[string]any); ok {
		if encoded, err := json.Marshal(rawProxy); err == nil {
			var cfg accountManagerProxyConfig
			if json.Unmarshal(encoded, &cfg) == nil {
				proxyURL = cfg.toProxyURL()
			}
		}
	} else if rawProxyURL := getStr("proxyUrl", "proxy_url"); rawProxyURL != "" {
		proxyURL = rawProxyURL
	}

	var usageData map[string]any
	if u, ok := m["usageData"].(map[string]any); ok {
		usageData = u
	} else if u, ok := m["usage_data"].(map[string]any); ok {
		usageData = u
	}

	var availableModelsCache map[string]any
	var availableModels []AvailableModelEntry
	if cacheObj, ok := m["availableModelsCache"].(map[string]any); ok {
		availableModelsCache = cacheObj
	} else if cacheObj, ok := m["available_models_cache"].(map[string]any); ok {
		availableModelsCache = cacheObj
	}
	if availableModelsCache != nil {
		if respObj, ok := availableModelsCache["response"]; ok {
			if rawResp, err := json.Marshal(respObj); err == nil {
				_, entries, _ := NewModelEffortProfileFromRawJSON(rawResp)
				availableModels = entries
			}
		}
	}

	supportsRefresh := true
	if authMethod == "idc" && clientSecret != "" {
		supportsRefresh = ClientSupportsRefreshToken(clientSecret)
	}

	return &ImportedAccountRecord{
		TokenData: TokenData{
			AccessToken:   accessToken,
			RefreshToken:  refreshToken,
			ProfileArn:    profileArn,
			ExpiresAt:     expiresAt,
			AuthMethod:    authMethod,
			Provider:      provider,
			ClientID:      clientID,
			ClientSecret:  clientSecret,
			ClientIDHash:  clientIDHash,
			Email:         email,
			StartURL:      startURL,
			Region:        region,
			TokenEndpoint: tokenEndpoint,
			IssuerURL:     issuerURL,
			Scopes:        scopes,
		},
		Label:                label,
		Email:                email,
		UserID:               userID,
		MachineID:            machineID,
		Status:               getStr("status"),
		Enabled:              enabled,
		ProxyURL:             proxyURL,
		UsageData:            usageData,
		AvailableModelsCache: availableModelsCache,
		AvailableModels:      availableModels,
		SupportsRefreshToken: supportsRefresh,
	}, nil
}
