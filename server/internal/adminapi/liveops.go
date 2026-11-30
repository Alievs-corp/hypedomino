package adminapi

import (
	"github.com/Alievs-corp/hypedomino/server/internal/liveops"
	"github.com/Alievs-corp/hypedomino/server/internal/rbac"
)

func liveopsDomain() keyedDomain {
	keys := make([]configKey, 0, len(liveops.Keys()))
	for _, key := range liveops.Keys() {
		keys = append(keys, configKey{Name: key.Name, Unit: key.Unit, Min: key.Min, Max: key.Max, Default: key.Default})
	}
	domain := newKeyedDomain(liveops.Domain, rbac.GameConfig, keys, func(raw []byte) (map[string]int, error) {
		return liveops.Parse(raw)
	})
	domain.flags = liveopsFlags
	return domain
}

func liveopsFlags(raw []byte) ([]configFlagView, error) {
	config := liveops.Config{}
	if raw != nil {
		var err error
		if config, err = liveops.ParseConfig(raw); err != nil {
			return nil, err
		}
	}
	views := make([]configFlagView, 0, len(liveops.Flags()))
	for _, flag := range liveops.Flags() {
		view := configFlagView{Key: flag.Name, Type: "boolean", Default: flag.Default.Enabled, Value: flag.Default.Enabled, Platforms: []string{}}
		if rule, set := config.Flags[flag.Name]; set {
			view.Value, view.Set, view.Platforms, view.MinAppVersion, view.MaxAppVersion = rule.Value.Enabled, true, rule.PlatformNames(), rule.MinAppVersion, rule.MaxAppVersion
		}
		views = append(views, view)
	}
	return views, nil
}
