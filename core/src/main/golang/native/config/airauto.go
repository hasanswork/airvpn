package config

import (
	"regexp"
	"sort"

	"github.com/metacubex/mihomo/config"
)

// Air VPN: every profile gets one extra group that measures the Singapore, Japan and USA
// servers and always uses the fastest one that answers. It re-tests every few minutes and
// moves off a server as soon as it stops answering, so nobody has to pick a server by hand.

// AirAutoName is also used by the app to show which server is in use.
const AirAutoName = "Air Auto"

const airRegionPattern = `(?i)(🇸🇬|🇯🇵|🇺🇸|singapore|新加坡|狮城|獅城|japan|日本|东京|東京|大阪|united states|america|美国|美國|洛杉矶|洛杉磯|硅谷|圣何塞|西雅图|(^|[^a-z])(sg|jp|us|usa)([^a-z]|$))`

var airRegion = regexp.MustCompile(airRegionPattern)

func patchAirAuto(cfg *config.RawConfig, _ string) error {
	for _, g := range cfg.ProxyGroup {
		if n, _ := g["name"].(string); n == AirAutoName {
			return nil
		}
	}

	nodes := map[string]bool{}
	var regional, all []string
	for _, p := range cfg.Proxy {
		name, _ := p["name"].(string)
		if name == "" {
			continue
		}
		nodes[name] = true
		all = append(all, name)
		if airRegion.MatchString(name) {
			regional = append(regional, name)
		}
	}

	providers := make([]string, 0, len(cfg.ProxyProvider))
	for k := range cfg.ProxyProvider {
		providers = append(providers, k)
	}
	sort.Strings(providers)

	if len(all) == 0 && len(providers) == 0 {
		return nil
	}

	members := regional
	if len(members) == 0 && len(providers) == 0 {
		members = all // no Singapore/Japan/USA server in this profile: best of all servers
	}

	group := map[string]any{
		"name":             AirAutoName,
		"type":             "url-test",
		"url":              "https://www.gstatic.com/generate_204",
		"interval":         180,
		"tolerance":        60,
		"timeout":          5000,
		"max-failed-times": 2,
		"lazy":             false,
	}
	if len(members) > 0 {
		group["proxies"] = members
	}
	if len(providers) > 0 {
		group["use"] = providers
		group["filter"] = airRegionPattern
	}

	// Put it first in every manual group that lists servers; the first entry is the default choice.
	for _, g := range cfg.ProxyGroup {
		if t, _ := g["type"].(string); t != "select" {
			continue
		}
		list, _ := g["proxies"].([]any)
		hasServer := g["use"] != nil
		for _, v := range list {
			if s, _ := v.(string); nodes[s] {
				hasServer = true
				break
			}
		}
		if !hasServer {
			continue
		}
		g["proxies"] = append([]any{AirAutoName}, list...)
	}

	cfg.ProxyGroup = append(cfg.ProxyGroup, group)
	return nil
}
