// Package widgetpack 提供服务端下发的「小组件适配包」。
//
// 适配包是一份 JSON：告诉客户端去哪个官方 App 的小组件里、按哪些 View id 读哪些字段。
// 思路同口袋车控的 brand pack —— 官方 App 改版时只要更新服务端这份配置，
// 客户端不用发版。真正的取值、可见性判断由客户端按这里的字段映射完成。
package widgetpack

import (
	_ "embed"
	"encoding/json"
	"sort"
)

//go:embed deepal.json
var deepalJSON []byte

// Summary 是 GET /api/widget-packs 列表里的单项摘要。
type Summary struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Version     int    `json:"version"`
	PackageName string `json:"packageName"`
}

// Pack 是适配包本体里被服务端用到的元信息（其余字段客户端自行解析）。
type Pack struct {
	Schema      int    `json:"schema"`
	ID          string `json:"id"`
	Name        string `json:"name"`
	Version     int    `json:"version"`
	PackageName string `json:"packageName"`
}

var registry = map[string][]byte{
	"deepal": deepalJSON,
}

// List 返回全部内置适配包的摘要，按 id 字典序。
func List() []Summary {
	out := make([]Summary, 0, len(registry))
	for _, raw := range registry {
		var pack Pack
		if err := json.Unmarshal(raw, &pack); err != nil {
			continue
		}
		out = append(out, Summary{
			ID:          pack.ID,
			Name:        pack.Name,
			Version:     pack.Version,
			PackageName: pack.PackageName,
		})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out
}

// IDs 返回全部内置适配包 id（字典序），httpapi 用它注册路由。
func IDs() []string {
	ids := make([]string, 0, len(registry))
	for id := range registry {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	return ids
}

// Get 返回指定适配包的原始 JSON 字节；不存在时 ok 为 false。
func Get(id string) ([]byte, bool) {
	raw, ok := registry[id]
	return raw, ok
}
