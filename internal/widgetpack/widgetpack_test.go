package widgetpack

import (
	"encoding/json"
	"testing"
)

func TestDeepalPackIsValidJSONWithExpectedProviders(t *testing.T) {
	raw, ok := Get("deepal")
	if !ok {
		t.Fatal("deepal 适配包不存在")
	}
	var pack struct {
		Schema      int    `json:"schema"`
		ID          string `json:"id"`
		Name        string `json:"name"`
		Version     int    `json:"version"`
		PackageName string `json:"packageName"`
		Providers   []struct {
			Role     string            `json:"role"`
			Provider string            `json:"provider"`
			Fields   map[string]string `json:"fields"`
		} `json:"providers"`
	}
	if err := json.Unmarshal(raw, &pack); err != nil {
		t.Fatalf("deepal.json 不是合法 JSON: %v", err)
	}
	if pack.ID != "deepal" || pack.PackageName != "deepal.com.cn.app" || pack.Version < 1 {
		t.Fatalf("unexpected pack meta: %+v", pack)
	}
	roles := map[string]bool{}
	for _, provider := range pack.Providers {
		roles[provider.Role] = true
		if provider.Provider == "" || len(provider.Fields) == 0 {
			t.Fatalf("provider 缺少 provider / fields: %+v", provider)
		}
	}
	if !roles["vehicle"] || !roles["dailyReport"] {
		t.Fatalf("缺少 vehicle / dailyReport 角色: %v", roles)
	}
}

func TestListAndIDsSorted(t *testing.T) {
	list := List()
	if len(list) != 1 || list[0].ID != "deepal" {
		t.Fatalf("List = %+v", list)
	}
	if ids := IDs(); len(ids) != 1 || ids[0] != "deepal" {
		t.Fatalf("IDs = %v", ids)
	}
}

func TestGetUnknownPack(t *testing.T) {
	if _, ok := Get("nope"); ok {
		t.Fatal("不存在的 id 不应命中")
	}
}
