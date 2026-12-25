package service

import (
	"context"
	"math"
	"sort"
	"strings"
	"time"

	dbent "github.com/Wei-Shaw/sub2api/ent"
	"github.com/Wei-Shaw/sub2api/ent/account"
	"github.com/Wei-Shaw/sub2api/ent/group"
	"github.com/Wei-Shaw/sub2api/ent/usersubscription"
)

const (
	PoolHealthLevelHealthy  = "healthy"
	PoolHealthLevelWarning  = "warning"
	PoolHealthLevelCritical = "critical"

	PoolAlertNoHealthyAccounts     = "no_healthy_accounts"
	PoolAlertPlatformDegraded      = "platform_pool_degraded"
	PoolAlertHighSeatRatio         = "high_seat_ratio"
	PoolAlertHighWeeklyUtilization = "high_weekly_utilization"
	PoolAlertHighFiveHourThrottle  = "high_five_hour_throttle"
	PoolAlertHighHeavySeatShare    = "high_heavy_seat_share"
)

type SubscriptionPoolHealthSummary struct {
	TotalGroups              int     `json:"total_groups"`
	ManagedGroups            int     `json:"managed_groups"`
	ActiveSeats              int     `json:"active_seats"`
	HeavySeats               int     `json:"heavy_seats"`
	ThrottledFiveHourSeats   int     `json:"throttled_five_hour_seats"`
	TotalCommittedWeeklyUSD  float64 `json:"total_committed_weekly_usd"`
	TotalActualWeeklyUsedUSD float64 `json:"total_actual_weekly_used_usd"`
	AvgWeeklyUtilizationPct  float64 `json:"avg_weekly_utilization_pct"`
	TotalHealthyAccounts     int     `json:"total_healthy_accounts"`
	WarningGroups            int     `json:"warning_groups"`
	CriticalGroups           int     `json:"critical_groups"`
}

type SubscriptionPoolPlatformHealth struct {
	Platform              string  `json:"platform"`
	TotalAccounts         int     `json:"total_accounts"`
	HealthyAccounts       int     `json:"healthy_accounts"`
	RateLimitedAccounts   int     `json:"rate_limited_accounts"`
	ErrorAccounts         int     `json:"error_accounts"`
	ActualFiveHourUsedUSD float64 `json:"actual_five_hour_used_usd"`
	ActualWeeklyUsedUSD   float64 `json:"actual_weekly_used_usd"`
	WeeklySharePct        float64 `json:"weekly_share_pct"`
}

type SubscriptionPoolGroupHealth struct {
	GroupID                 int64                            `json:"group_id"`
	GroupName               string                           `json:"group_name"`
	Platform                string                           `json:"platform"`
	HideUSDQuota            bool                             `json:"hide_usd_quota"`
	FiveHourLimitUSD        *float64                         `json:"five_hour_limit_usd,omitempty"`
	WeeklyLimitUSD          *float64                         `json:"weekly_limit_usd,omitempty"`
	ActiveSeats             int                              `json:"active_seats"`
	ActiveFiveHourSeats     int                              `json:"active_five_hour_seats"`
	HeavySeats              int                              `json:"heavy_seats"`
	ThrottledFiveHourSeats  int                              `json:"throttled_five_hour_seats"`
	CommittedWeeklyUSD      float64                          `json:"committed_weekly_usd"`
	ActualWeeklyUsedUSD     float64                          `json:"actual_weekly_used_usd"`
	AvgWeeklyUtilizationPct float64                          `json:"avg_weekly_utilization_pct"`
	ActualFiveHourUsedUSD   float64                          `json:"actual_five_hour_used_usd"`
	TotalAccounts           int                              `json:"total_accounts"`
	HealthyAccounts         int                              `json:"healthy_accounts"`
	RateLimitedAccounts     int                              `json:"rate_limited_accounts"`
	ErrorAccounts           int                              `json:"error_accounts"`
	SeatsPerHealthyAccount  float64                          `json:"seats_per_healthy_account"`
	PlatformBreakdown       []SubscriptionPoolPlatformHealth `json:"platform_breakdown,omitempty"`
	HealthLevel             string                           `json:"health_level"`
	AlertReasons            []string                         `json:"alert_reasons"`
}

type SubscriptionPoolHealthReport struct {
	GeneratedAt time.Time                     `json:"generated_at"`
	Summary     SubscriptionPoolHealthSummary `json:"summary"`
	Groups      []SubscriptionPoolGroupHealth `json:"groups"`
}

type poolAccountSnapshot struct {
	Platform               string
	Status                 string
	Schedulable            bool
	RateLimitResetAt       *time.Time
	OverloadUntil          *time.Time
	TempUnschedulableUntil *time.Time
	ExpiresAt              *time.Time
	AutoPauseOnExpired     bool
}

type poolGroupHealthInput struct {
	Group         *Group
	Subscriptions []UserSubscription
	Accounts      []poolAccountSnapshot
}

// GetSubscriptionPoolHealth aggregates seat utilization and shared pool health across
// all active subscription groups for admin capacity & risk monitoring.
func (s *SubscriptionService) GetSubscriptionPoolHealth(ctx context.Context) (*SubscriptionPoolHealthReport, error) {
	now := s.now()
	if s.entClient == nil {
		return &SubscriptionPoolHealthReport{
			GeneratedAt: now,
			Groups:      []SubscriptionPoolGroupHealth{},
		}, nil
	}

	entGroups, err := s.entClient.Group.Query().
		Where(
			group.SubscriptionTypeEQ(SubscriptionTypeSubscription),
			group.StatusEQ(StatusActive),
		).
		WithAccountGroups(func(agq *dbent.AccountGroupQuery) {
			agq.WithAccount(func(aq *dbent.AccountQuery) {
				aq.Where(
					account.OwnerUserIDIsNil(),
					account.ParentAccountIDIsNil(),
					account.SaleStatusEQ(AccountSaleStatusNone),
				)
			})
		}).
		All(ctx)
	if err != nil {
		return nil, err
	}

	if len(entGroups) == 0 {
		return &SubscriptionPoolHealthReport{
			GeneratedAt: now,
			Groups:      []SubscriptionPoolGroupHealth{},
		}, nil
	}

	groupIDs := make([]int64, 0, len(entGroups))
	for _, g := range entGroups {
		groupIDs = append(groupIDs, g.ID)
	}

	entSubs, err := s.entClient.UserSubscription.Query().
		Where(
			usersubscription.GroupIDIn(groupIDs...),
			usersubscription.StatusEQ(SubscriptionStatusActive),
			usersubscription.ExpiresAtGT(now),
		).
		All(ctx)
	if err != nil {
		return nil, err
	}

	subsByGroup := make(map[int64][]UserSubscription, len(groupIDs))
	for _, sub := range entSubs {
		subsByGroup[sub.GroupID] = append(subsByGroup[sub.GroupID], UserSubscription{
			ID:                  sub.ID,
			UserID:              sub.UserID,
			GroupID:             sub.GroupID,
			StartsAt:            sub.StartsAt,
			ExpiresAt:           sub.ExpiresAt,
			Status:              sub.Status,
			FiveHourWindowStart: sub.FiveHourWindowStart,
			DailyWindowStart:    sub.DailyWindowStart,
			WeeklyWindowStart:   sub.WeeklyWindowStart,
			MonthlyWindowStart:  sub.MonthlyWindowStart,
			FiveHourUsageUSD:    sub.FiveHourUsageUsd,
			DailyUsageUSD:       sub.DailyUsageUsd,
			WeeklyUsageUSD:      sub.WeeklyUsageUsd,
			MonthlyUsageUSD:     sub.MonthlyUsageUsd,
			PlatformUsage:       sub.PlatformUsage,
		})
	}

	inputs := make([]poolGroupHealthInput, 0, len(entGroups))
	for _, g := range entGroups {
		svcGroup := &Group{
			ID:                g.ID,
			Name:              g.Name,
			Platform:          g.Platform,
			SubscriptionType:  g.SubscriptionType,
			FiveHourLimitUSD:  g.FiveHourLimitUsd,
			DailyLimitUSD:     g.DailyLimitUsd,
			WeeklyLimitUSD:    g.WeeklyLimitUsd,
			MonthlyLimitUSD:   g.MonthlyLimitUsd,
			HideUSDQuota:      g.HideUsdQuota,
			PlatformSubLimits: g.PlatformSubLimits,
		}
		seenAccounts := make(map[int64]struct{})
		accounts := make([]poolAccountSnapshot, 0, len(g.Edges.AccountGroups))
		for _, ag := range g.Edges.AccountGroups {
			acc := ag.Edges.Account
			if acc == nil {
				continue
			}
			if _, ok := seenAccounts[acc.ID]; ok {
				continue
			}
			seenAccounts[acc.ID] = struct{}{}
			accounts = append(accounts, poolAccountSnapshot{
				Platform:               acc.Platform,
				Status:                 acc.Status,
				Schedulable:            acc.Schedulable,
				RateLimitResetAt:       acc.RateLimitResetAt,
				OverloadUntil:          acc.OverloadUntil,
				TempUnschedulableUntil: acc.TempUnschedulableUntil,
				ExpiresAt:              acc.ExpiresAt,
				AutoPauseOnExpired:     acc.AutoPauseOnExpired,
			})
		}
		inputs = append(inputs, poolGroupHealthInput{
			Group:         svcGroup,
			Subscriptions: subsByGroup[g.ID],
			Accounts:      accounts,
		})
	}

	return buildSubscriptionPoolHealthReport(inputs, now), nil
}

func poolPlatformSortOrder(p string) int {
	switch p {
	case PlatformAnthropic:
		return 0
	case PlatformOpenAI:
		return 1
	case PlatformGemini:
		return 2
	case PlatformAntigravity:
		return 3
	case PlatformKiro:
		return 4
	default:
		return 10
	}
}

func buildSubscriptionPoolHealthReport(inputs []poolGroupHealthInput, now time.Time) *SubscriptionPoolHealthReport {
	report := &SubscriptionPoolHealthReport{
		GeneratedAt: now,
		Groups:      make([]SubscriptionPoolGroupHealth, 0, len(inputs)),
	}

	for _, in := range inputs {
		if in.Group == nil {
			continue
		}
		item := SubscriptionPoolGroupHealth{
			GroupID:          in.Group.ID,
			GroupName:        in.Group.Name,
			Platform:         in.Group.Platform,
			HideUSDQuota:     in.Group.HideUSDQuota,
			FiveHourLimitUSD: in.Group.FiveHourLimitUSD,
			WeeklyLimitUSD:   in.Group.WeeklyLimitUSD,
			ActiveSeats:      len(in.Subscriptions),
			TotalAccounts:    len(in.Accounts),
			AlertReasons:     []string{},
		}

		distinctAccountPlatforms := make(map[string]struct{}, 2)
		for _, acc := range in.Accounts {
			p := strings.TrimSpace(acc.Platform)
			if p == "" {
				p = in.Group.Platform
			}
			distinctAccountPlatforms[p] = struct{}{}
		}
		showPlatformBreakdown := in.Group.Platform == PlatformComposite || len(distinctAccountPlatforms) > 1

		platformStats := make(map[string]*SubscriptionPoolPlatformHealth)
		ensurePlatform := func(p string) *SubscriptionPoolPlatformHealth {
			if p == "" {
				p = in.Group.Platform
			}
			st, ok := platformStats[p]
			if !ok {
				st = &SubscriptionPoolPlatformHealth{Platform: p}
				platformStats[p] = st
			}
			return st
		}

		// 1. 聚合席位用量与负载
		subs := make([]UserSubscription, len(in.Subscriptions))
		copy(subs, in.Subscriptions)
		normalizeExpiredWindowsAt(subs, now)

		for i := range subs {
			sub := &subs[i]
			if sub.FiveHourWindowStart != nil {
				item.ActiveFiveHourSeats++
				item.ActualFiveHourUsedUSD += sub.FiveHourUsageUSD
				if in.Group.HasFiveHourLimit() && sub.FiveHourUsageUSD >= *in.Group.FiveHourLimitUSD*0.9 {
					item.ThrottledFiveHourSeats++
				}
			}
			item.ActualWeeklyUsedUSD += sub.WeeklyUsageUSD
			if in.Group.HasWeeklyLimit() && sub.WeeklyUsageUSD >= *in.Group.WeeklyLimitUSD*0.8 {
				item.HeavySeats++
			}
			for fam, pu := range sub.PlatformUsage {
				if fam == "" {
					continue
				}
				if pu.FiveHourUsageUSD <= 0 && pu.WeeklyUsageUSD <= 0 {
					continue
				}
				st := ensurePlatform(fam)
				if sub.FiveHourWindowStart != nil {
					st.ActualFiveHourUsedUSD += pu.FiveHourUsageUSD
				}
				st.ActualWeeklyUsedUSD += pu.WeeklyUsageUSD
			}
		}

		if in.Group.HasWeeklyLimit() && item.ActiveSeats > 0 {
			item.CommittedWeeklyUSD = round2(*in.Group.WeeklyLimitUSD * float64(item.ActiveSeats))
			if item.CommittedWeeklyUSD > 0 {
				item.AvgWeeklyUtilizationPct = round1(math.Min(100, (item.ActualWeeklyUsedUSD/item.CommittedWeeklyUSD)*100))
			}
		}
		item.ActualWeeklyUsedUSD = round2(item.ActualWeeklyUsedUSD)
		item.ActualFiveHourUsedUSD = round2(item.ActualFiveHourUsedUSD)

		// 2. 分类公共号池账号健康度（同时按平台拆解，防止组合分组或混合分组中单平台断供被掩盖）
		for _, acc := range in.Accounts {
			var pStat *SubscriptionPoolPlatformHealth
			if showPlatformBreakdown {
				pStat = ensurePlatform(acc.Platform)
				pStat.TotalAccounts++
			}
			if acc.Status != StatusActive || !acc.Schedulable {
				item.ErrorAccounts++
				if pStat != nil {
					pStat.ErrorAccounts++
				}
				continue
			}
			if acc.ExpiresAt != nil && acc.AutoPauseOnExpired && !acc.ExpiresAt.After(now) {
				item.ErrorAccounts++
				if pStat != nil {
					pStat.ErrorAccounts++
				}
				continue
			}
			isCooling := (acc.RateLimitResetAt != nil && acc.RateLimitResetAt.After(now)) ||
				(acc.OverloadUntil != nil && acc.OverloadUntil.After(now)) ||
				(acc.TempUnschedulableUntil != nil && acc.TempUnschedulableUntil.After(now))
			if isCooling {
				item.RateLimitedAccounts++
				if pStat != nil {
					pStat.RateLimitedAccounts++
				}
				continue
			}
			item.HealthyAccounts++
			if pStat != nil {
				pStat.HealthyAccounts++
			}
		}

		if showPlatformBreakdown && len(platformStats) > 0 {
			totalPlatformWeekly := 0.0
			for _, st := range platformStats {
				totalPlatformWeekly += st.ActualWeeklyUsedUSD
			}
			breakdown := make([]SubscriptionPoolPlatformHealth, 0, len(platformStats))
			for _, st := range platformStats {
				st.ActualFiveHourUsedUSD = round2(st.ActualFiveHourUsedUSD)
				st.ActualWeeklyUsedUSD = round2(st.ActualWeeklyUsedUSD)
				if totalPlatformWeekly > 0 {
					st.WeeklySharePct = round1((st.ActualWeeklyUsedUSD / totalPlatformWeekly) * 100)
				}
				breakdown = append(breakdown, *st)
			}
			sort.Slice(breakdown, func(i, j int) bool {
				oi, oj := poolPlatformSortOrder(breakdown[i].Platform), poolPlatformSortOrder(breakdown[j].Platform)
				if oi != oj {
					return oi < oj
				}
				return breakdown[i].Platform < breakdown[j].Platform
			})
			item.PlatformBreakdown = breakdown
		}

		if item.HealthyAccounts > 0 && item.ActiveSeats > 0 {
			item.SeatsPerHealthyAccount = round2(float64(item.ActiveSeats) / float64(item.HealthyAccounts))
		}

		item.HealthLevel, item.AlertReasons = evaluatePoolHealthLevel(item)
		report.Groups = append(report.Groups, item)

		// 3. 汇总全局 KPI
		report.Summary.TotalGroups++
		if item.HideUSDQuota {
			report.Summary.ManagedGroups++
		}
		report.Summary.ActiveSeats += item.ActiveSeats
		report.Summary.HeavySeats += item.HeavySeats
		report.Summary.ThrottledFiveHourSeats += item.ThrottledFiveHourSeats
		report.Summary.TotalCommittedWeeklyUSD += item.CommittedWeeklyUSD
		report.Summary.TotalActualWeeklyUsedUSD += item.ActualWeeklyUsedUSD
		report.Summary.TotalHealthyAccounts += item.HealthyAccounts
		switch item.HealthLevel {
		case PoolHealthLevelCritical:
			report.Summary.CriticalGroups++
		case PoolHealthLevelWarning:
			report.Summary.WarningGroups++
		}
	}

	report.Summary.TotalCommittedWeeklyUSD = round2(report.Summary.TotalCommittedWeeklyUSD)
	report.Summary.TotalActualWeeklyUsedUSD = round2(report.Summary.TotalActualWeeklyUsedUSD)
	if report.Summary.TotalCommittedWeeklyUSD > 0 {
		report.Summary.AvgWeeklyUtilizationPct = round1(math.Min(100, (report.Summary.TotalActualWeeklyUsedUSD/report.Summary.TotalCommittedWeeklyUSD)*100))
	}

	// 按风险严重度 > 托管模式优先 > 活跃席位降序排列
	severityRank := func(level string) int {
		switch level {
		case PoolHealthLevelCritical:
			return 0
		case PoolHealthLevelWarning:
			return 1
		default:
			return 2
		}
	}
	sort.Slice(report.Groups, func(i, j int) bool {
		ri, rj := severityRank(report.Groups[i].HealthLevel), severityRank(report.Groups[j].HealthLevel)
		if ri != rj {
			return ri < rj
		}
		if report.Groups[i].HideUSDQuota != report.Groups[j].HideUSDQuota {
			return report.Groups[i].HideUSDQuota
		}
		if report.Groups[i].ActiveSeats != report.Groups[j].ActiveSeats {
			return report.Groups[i].ActiveSeats > report.Groups[j].ActiveSeats
		}
		return report.Groups[i].GroupID < report.Groups[j].GroupID
	})

	return report
}

func evaluatePoolHealthLevel(item SubscriptionPoolGroupHealth) (string, []string) {
	if item.ActiveSeats == 0 {
		return PoolHealthLevelHealthy, []string{}
	}

	level := PoolHealthLevelHealthy
	reasons := make([]string, 0, 3)

	promote := func(next string) {
		if next == PoolHealthLevelCritical {
			level = PoolHealthLevelCritical
		} else if next == PoolHealthLevelWarning && level == PoolHealthLevelHealthy {
			level = PoolHealthLevelWarning
		}
	}

	if item.HealthyAccounts == 0 {
		promote(PoolHealthLevelCritical)
		reasons = append(reasons, PoolAlertNoHealthyAccounts)
	} else if item.SeatsPerHealthyAccount >= 4.0 {
		promote(PoolHealthLevelCritical)
		reasons = append(reasons, PoolAlertHighSeatRatio)
	} else if item.SeatsPerHealthyAccount >= 2.5 {
		promote(PoolHealthLevelWarning)
		reasons = append(reasons, PoolAlertHighSeatRatio)
	}

	// 组合分组防盲区：即便总健康号不为 0，只要任一已绑定的子平台池（如 Claude 池）全部失效，立刻告警。
	if item.Platform == PlatformComposite && item.HealthyAccounts > 0 {
		degradedCritical := false
		degradedWarning := false
		for _, p := range item.PlatformBreakdown {
			if p.TotalAccounts > 0 && p.HealthyAccounts == 0 {
				if p.RateLimitedAccounts == 0 {
					degradedCritical = true
				} else {
					degradedWarning = true
				}
			}
		}
		if degradedCritical {
			promote(PoolHealthLevelCritical)
			reasons = append(reasons, PoolAlertPlatformDegraded)
		} else if degradedWarning {
			promote(PoolHealthLevelWarning)
			reasons = append(reasons, PoolAlertPlatformDegraded)
		}
	}

	if item.AvgWeeklyUtilizationPct >= 85 {
		promote(PoolHealthLevelCritical)
		reasons = append(reasons, PoolAlertHighWeeklyUtilization)
	} else if item.AvgWeeklyUtilizationPct >= 70 {
		promote(PoolHealthLevelWarning)
		reasons = append(reasons, PoolAlertHighWeeklyUtilization)
	}

	if item.ThrottledFiveHourSeats > 0 && float64(item.ThrottledFiveHourSeats)/float64(item.ActiveSeats) >= 0.3 {
		promote(PoolHealthLevelWarning)
		reasons = append(reasons, PoolAlertHighFiveHourThrottle)
	}

	if item.HeavySeats > 0 && float64(item.HeavySeats)/float64(item.ActiveSeats) >= 0.4 {
		promote(PoolHealthLevelWarning)
		reasons = append(reasons, PoolAlertHighHeavySeatShare)
	}

	return level, reasons
}

func round2(v float64) float64 {
	return math.Round(v*100) / 100
}

func round1(v float64) float64 {
	return math.Round(v*10) / 10
}
