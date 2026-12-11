package pages

import (
	"fmt"
	"sort"
	"strings"

	"self-host-launchpad/internal/constants/json_models"
)

type homeAppEntry struct {
	ID  string
	App json_models.AppModel
}

func sortedHomeApps(apps map[string]json_models.AppModel) []homeAppEntry {
	entries := make([]homeAppEntry, 0, len(apps))
	for id, app := range apps {
		entries = append(entries, homeAppEntry{ID: id, App: app})
	}
	sort.Slice(entries, func(i, j int) bool {
		leftOrder := entries[i].App.SortOrder
		rightOrder := entries[j].App.SortOrder
		if leftOrder != rightOrder {
			if leftOrder == 0 {
				return false
			}
			if rightOrder == 0 {
				return true
			}
			return leftOrder < rightOrder
		}
		left := strings.ToLower(strings.TrimSpace(entries[i].App.Name))
		right := strings.ToLower(strings.TrimSpace(entries[j].App.Name))
		if left == right {
			return entries[i].ID < entries[j].ID
		}
		return left < right
	})
	return entries
}

func appURL(magicDNSBaseURL, port string) string {
	return "https://" + strings.TrimSpace(magicDNSBaseURL) + ":" + strings.TrimSpace(port)
}

func cardAnimationDelay(index int) string {
	return fmt.Sprintf("--card-delay: %dms", index*70)
}
