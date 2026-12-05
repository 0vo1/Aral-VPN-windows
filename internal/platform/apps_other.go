//go:build !windows

package platform

import "aralvpn/internal/model"

// RunningApps has nothing to list outside Windows.
func RunningApps() []model.AppInfo { return []model.AppInfo{} }
