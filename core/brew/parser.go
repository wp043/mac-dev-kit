package brew

import (
	"context"
	"encoding/json"
	"strings"
)

// brewInfoV2Response is the structure from brew info --json=v2 --installed.
type brewInfoV2Response struct {
	Formulae []map[string]interface{} `json:"formulae"`
	Casks    []map[string]interface{} `json:"casks"`
}

// InfoInstalled returns parsed brew info --json=v2 --installed.
func InfoInstalled(ctx context.Context) (formulae []Formula, casks []Cask, err error) {
	data, err := Run(ctx, "info", "--json=v2", "--installed")
	if err != nil {
		return nil, nil, err
	}

	var resp brewInfoV2Response
	if err := json.Unmarshal(data, &resp); err != nil {
		return nil, nil, err
	}

	for _, item := range resp.Formulae {
		f := Formula{
			Name:          getStr(item, "name"),
			FullName:      getStr(item, "full_name"),
			Desc:          getStr(item, "desc"),
			KegOnly:       getBool(item, "keg_only"),
			Dependencies:  getStrSlice(item, "dependencies"),
			ConflictsWith: getStrSlice(item, "conflicts_with"),
		}
		if v := item["versions"]; v != nil {
			if vm, ok := v.(map[string]interface{}); ok {
				f.Version = getStr(vm, "stable")
			}
		}
		if inst, ok := item["installed"].([]interface{}); ok {
			for _, i := range inst {
				if m, ok := i.(map[string]interface{}); ok {
					f.Installed = append(f.Installed, InstalledInfo{
						Version:             getStr(m, "version"),
						RuntimeDependencies: getStrSlice(m, "runtime_dependencies"),
					})
				}
			}
		}
		if f.Name != "" {
			formulae = append(formulae, f)
		}
	}

	for _, item := range resp.Casks {
		cask := Cask{
			Name:       getStr(item, "name"),
			Version:    getStr(item, "version"),
			Deprecated: getBool(item, "deprecated"),
		}
		if cask.Name != "" {
			casks = append(casks, cask)
		}
	}
	return formulae, casks, nil
}

func getStr(m map[string]interface{}, key string) string {
	v, ok := m[key]
	if !ok || v == nil {
		return ""
	}
	s, _ := v.(string)
	return s
}

func getBool(m map[string]interface{}, key string) bool {
	v, ok := m[key]
	if !ok || v == nil {
		return false
	}
	b, _ := v.(bool)
	return b
}

func getStrSlice(m map[string]interface{}, key string) []string {
	v, ok := m[key]
	if !ok || v == nil {
		return nil
	}
	slice, ok := v.([]interface{})
	if !ok {
		return nil
	}
	var out []string
	for _, item := range slice {
		if s, ok := item.(string); ok {
			out = append(out, s)
		}
	}
	return out
}

// Leaves returns the output of brew leaves (top-level formulae).
func Leaves(ctx context.Context) ([]string, error) {
	data, err := Run(ctx, "leaves")
	if err != nil {
		return nil, err
	}
	return parseLines(string(data)), nil
}

// Deps returns dependencies of a formula, or all if name is empty.
func Deps(ctx context.Context, name string) ([]string, error) {
	args := []string{"deps"}
	if name != "" {
		args = append(args, name)
	} else {
		args = append(args, "--installed")
	}
	data, err := Run(ctx, args...)
	if err != nil {
		return nil, err
	}
	return parseLines(string(data)), nil
}

// Outdated returns formulae that have updates available.
func Outdated(ctx context.Context) ([]string, error) {
	data, err := Run(ctx, "outdated", "--formula", "--json=v2")
	if err != nil {
		return nil, err
	}
	var raw []struct {
		Name string `json:"name"`
	}
	if err := json.Unmarshal(data, &raw); err != nil {
		return nil, err
	}
	var out []string
	for _, r := range raw {
		out = append(out, r.Name)
	}
	return out, nil
}

func parseLines(s string) []string {
	lines := strings.Split(strings.TrimSpace(s), "\n")
	var out []string
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line != "" {
			out = append(out, line)
		}
	}
	return out
}
