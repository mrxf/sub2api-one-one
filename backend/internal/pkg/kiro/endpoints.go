package kiro

import (
	"fmt"
	"strings"
)

const (
	DefaultRegion = "us-east-1"

	// EndpointModeKRS uses Kiro's modern regional domains (runtime.{region}.kiro.dev / management.{region}.kiro.dev).
	EndpointModeKRS = "krs"
	// EndpointModeAuto tries KRS first and falls back to legacy Q endpoints on eligible transport/status errors.
	EndpointModeAuto = "auto"
	// EndpointModeQ forces legacy Amazon Q endpoints (q.{region}.amazonaws.com); required for AWS ksk_* API keys.
	EndpointModeQ = "q"

	// ControlPlaneServicePrefix is the Smithy RPC service name on management.{region}.kiro.dev.
	ControlPlaneServicePrefix       = "KiroControlPlaneBearerService"
	TargetListAvailableModels       = ControlPlaneServicePrefix + ".ListAvailableModels"
	TargetListAvailableProfiles     = ControlPlaneServicePrefix + ".ListAvailableProfiles"
	HeaderExternalIDPTokenTypeKey   = "TokenType"
	HeaderExternalIDPTokenTypeValue = "EXTERNAL_IDP"
)

// NormalizeRegion trims whitespace and defaults to us-east-1 when empty.
func NormalizeRegion(region string) string {
	r := strings.TrimSpace(region)
	if r == "" {
		return DefaultRegion
	}
	return r
}

// NormalizeEndpointMode normalizes group/config endpoint mode; empty/unknown defaults to KRS (modern 2026 Kiro runtime).
func NormalizeEndpointMode(mode string) string {
	switch strings.ToLower(strings.TrimSpace(mode)) {
	case EndpointModeQ, "legacy", "aws_q":
		return EndpointModeQ
	case EndpointModeAuto:
		return EndpointModeAuto
	default:
		return EndpointModeKRS
	}
}

// IsDirectAWSAPIKey reports whether an API key is a direct AWS Kiro/Q key (ksk_*) that must hit q.{region}.amazonaws.com.
func IsDirectAWSAPIKey(apiKey string) bool {
	return strings.HasPrefix(strings.TrimSpace(apiKey), "ksk_")
}

// BuildKRSRuntimeEndpoint builds https://runtime.{region}.kiro.dev/generateAssistantResponse.
func BuildKRSRuntimeEndpoint(region string) string {
	return fmt.Sprintf("https://runtime.%s.kiro.dev/generateAssistantResponse", NormalizeRegion(region))
}

// BuildKRSMcpEndpoint builds https://runtime.{region}.kiro.dev/mcp.
func BuildKRSMcpEndpoint(region string) string {
	return fmt.Sprintf("https://runtime.%s.kiro.dev/mcp", NormalizeRegion(region))
}

// BuildKiroManagementBaseURL builds https://management.{region}.kiro.dev.
func BuildKiroManagementBaseURL(region string) string {
	return fmt.Sprintf("https://management.%s.kiro.dev", NormalizeRegion(region))
}

// BuildKiroManagementRPCURL builds https://management.{region}.kiro.dev/ for Smithy RPC targets.
func BuildKiroManagementRPCURL(region string) string {
	return BuildKiroManagementBaseURL(region) + "/"
}

// BuildKiroManagementUsageEndpoint builds https://management.{region}.kiro.dev/getUsageLimits.
func BuildKiroManagementUsageEndpoint(region string) string {
	return BuildKiroManagementBaseURL(region) + "/getUsageLimits"
}

// BuildLegacyQRuntimeEndpoint builds https://q.{region}.amazonaws.com/generateAssistantResponse.
func BuildLegacyQRuntimeEndpoint(region string) string {
	return fmt.Sprintf("https://q.%s.amazonaws.com/generateAssistantResponse", NormalizeRegion(region))
}

// BuildLegacyQUsageEndpoint builds https://q.{region}.amazonaws.com/getUsageLimits.
func BuildLegacyQUsageEndpoint(region string) string {
	return fmt.Sprintf("https://q.%s.amazonaws.com/getUsageLimits", NormalizeRegion(region))
}

// BuildLegacyQListModelsEndpoint builds https://q.{region}.amazonaws.com/ListAvailableModels.
func BuildLegacyQListModelsEndpoint(region string) string {
	return fmt.Sprintf("https://q.%s.amazonaws.com/ListAvailableModels", NormalizeRegion(region))
}
