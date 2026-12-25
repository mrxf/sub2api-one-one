package kiro

import (
	"encoding/base64"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"
)

func buildMockClientSecretJWT(t *testing.T, startURL string, withRefreshGrant bool) string {
	t.Helper()
	serializedObj := map[string]any{
		"initiateLoginUri": startURL,
	}
	if withRefreshGrant {
		serializedObj["enabledGrants"] = map[string]any{
			"AUTH_CODE":     map[string]any{},
			"REFRESH_TOKEN": map[string]any{},
		}
	} else {
		serializedObj["enabledGrants"] = nil
	}
	serializedBytes, err := json.Marshal(serializedObj)
	require.NoError(t, err)
	payloadBytes, err := json.Marshal(map[string]any{
		"serialized": string(serializedBytes),
	})
	require.NoError(t, err)
	header := base64.RawURLEncoding.EncodeToString([]byte(`{"alg":"HS256"}`))
	payload := base64.RawURLEncoding.EncodeToString(payloadBytes)
	return header + "." + payload + ".sig"
}

func TestParseKiroAccountImportSupportsAccountManagerBatchExport(t *testing.T) {
	enterpriseSecret := buildMockClientSecretJWT(t, "https://d-90660ceab3.awsapps.com/start/", true)
	noRefreshSecret := buildMockClientSecretJWT(t, "https://view.awsapps.com/start/", false)

	exportJSON := `[
		{
			"id": "acc-1",
			"email": "dev@example.com",
			"label": "My GitHub Free",
			"status": "active",
			"addedAt": "2026/12/24 09:25:47",
			"accessToken": "aoa_mock_access",
			"refreshToken": "aor_mock_refresh",
			"expiresAt": "2026/12/24 10:25:47",
			"provider": "GitHub",
			"authMethod": "social",
			"profileArn": "arn:aws:codewhisperer:us-east-1:123456789012:profile/TEST",
			"machineId": "4432a9d224f09096d30816ff29d47c2d0fd4f212ab1ff457593eb5637e01bd76",
			"availableModelsCache": {
				"cachedAt": 1766540000,
				"response": {
					"models": [
						{"modelId": "auto"},
						{"modelId": "claude-sonnet-4.5"},
						{"modelId": "deepseek-3.2"}
					]
				}
			},
			"proxyConfig": {
				"enabled": true,
				"protocol": "socks5",
				"host": "127.0.0.1",
				"port": 1080
			}
		},
		{
			"id": "acc-2",
			"userId": "corp-user-01",
			"label": "Enterprise SSO",
			"refreshToken": "idc_refresh_only",
			"clientId": "idc_client_id",
			"clientSecret": "` + enterpriseSecret + `",
			"region": "eu-central-1",
			"authMethod": "IdC"
		},
		{
			"id": "acc-3",
			"email": "builder@example.com",
			"accessToken": "idc_access_only",
			"refreshToken": "idc_refresh",
			"clientId": "q_cli_client_id",
			"clientSecret": "` + noRefreshSecret + `"
		}
	]`

	records, err := ParseKiroAccountImport(exportJSON, "")
	require.NoError(t, err)
	require.Len(t, records, 3)

	// Account 1: Social GitHub with slash expiresAt, machineId, proxyConfig, and cached models
	require.Equal(t, ProviderGithub, records[0].TokenData.Provider)
	require.Equal(t, "social", records[0].TokenData.AuthMethod)
	require.Equal(t, "My GitHub Free", records[0].Label)
	require.Equal(t, "4432a9d224f09096d30816ff29d47c2d0fd4f212ab1ff457593eb5637e01bd76", records[0].MachineID)
	require.Equal(t, "socks5://127.0.0.1:1080", records[0].ProxyURL)
	require.Len(t, records[0].AvailableModels, 3)
	require.NotEmpty(t, records[0].TokenData.ExpiresAt)
	require.True(t, records[0].SupportsRefreshToken)

	// Account 2: Enterprise IdC inferred from JWT initiateLoginUri (with trailing slash stripped!) and refresh-only
	require.Equal(t, ProviderEnterprise, records[1].TokenData.Provider)
	require.Equal(t, "idc", records[1].TokenData.AuthMethod)
	require.Equal(t, "https://d-90660ceab3.awsapps.com/start", records[1].TokenData.StartURL)
	require.Equal(t, CalculateClientIDHash("https://d-90660ceab3.awsapps.com/start"), records[1].TokenData.ClientIDHash)
	require.Equal(t, "eu-central-1", records[1].TokenData.Region)
	require.True(t, records[1].SupportsRefreshToken)

	// Account 3: BuilderId inferred from JWT initiateLoginUri, missing REFRESH_TOKEN grant flagged
	require.Equal(t, ProviderBuilderId, records[2].TokenData.Provider)
	require.Equal(t, "idc", records[2].TokenData.AuthMethod)
	require.False(t, records[2].SupportsRefreshToken)
}

func TestStripLoopbackPortForIDCRegistration(t *testing.T) {
	require.Equal(t, "http://127.0.0.1/oauth/callback", StripLoopbackPortForIDCRegistration("http://127.0.0.1:9876/oauth/callback"))
	require.Equal(t, "http://localhost/oauth/callback", StripLoopbackPortForIDCRegistration("http://localhost:49152/oauth/callback"))
	require.Equal(t, "https://sub2api.example.com:8443/oauth/callback", StripLoopbackPortForIDCRegistration("https://sub2api.example.com:8443/oauth/callback"))
}
