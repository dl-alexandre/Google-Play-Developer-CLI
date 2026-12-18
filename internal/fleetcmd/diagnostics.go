// Code generated from cli-tools/command by scripts/sync-command.py. DO NOT EDIT.

package command

import (
	"fmt"
	"os"
	"runtime"
	"strings"
)

// Credentials contains alternative sets of required environment variable names.
// A profile must supply one complete set. Never mix secrets across profiles.
func (c Config) credentials(profile string) ([]string, map[string]string) {
	prefix := strings.ToUpper(strings.ReplaceAll(c.Name, "-", "_")) + "_"
	names := []string{}
	for _, group := range c.Credentials {
		values := map[string]string{}
		for _, key := range group {
			name := key
			if profile != "" {
				name = prefix + strings.ToUpper(profile) + "_" + strings.TrimPrefix(key, prefix)
			}
			names = append(names, name)
			if v := os.Getenv(name); strings.TrimSpace(v) != "" {
				values[key] = v
			}
		}
		if len(values) == len(group) {
			return names, values
		}
	}
	return names, nil
}

func (c Config) selectProfile(profile string) error {
	if !identifier.MatchString(profile) {
		return fmt.Errorf("invalid profile name")
	}
	_, values := c.credentials(profile)
	if values == nil {
		return fmt.Errorf("profile has no complete set of environment credentials")
	}
	for _, group := range c.Credentials {
		for _, key := range group {
			if v, ok := values[key]; ok {
				if err := os.Setenv(key, v); err != nil {
					return err
				}
			} else if err := os.Unsetenv(key); err != nil {
				return err
			}
		}
	}
	return nil
}

func (c Config) diagnostics() map[string]any {
	names, values := c.credentials("")
	status := "no complete credential set in environment"
	if len(c.Credentials) == 0 {
		status = "no environment credentials required for public commands"
	}
	if values != nil {
		status = "environment credentials present"
	}
	if c.LocalStatus != nil {
		status = c.LocalStatus()
	}
	_, cfgErr := os.UserConfigDir()
	_, cacheErr := os.UserCacheDir()
	return map[string]any{
		"name": c.Name, "version": c.Version, "platform": runtime.GOOS + "/" + runtime.GOARCH,
		"config_dir_resolved": cfgErr == nil, "cache_dir_resolved": cacheErr == nil,
		"credential_sources": names, "status": status, "verified_online": false,
	}
}
