// Package geo 负责把车辆的经纬度转换为可展示的城市位置。
package geo

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
)

const (
	defaultAmapEndpoint = "https://restapi.amap.com/v3/geocode/regeo"
	maxLocationRunes    = 120
)

// Location 是高德逆地理编码返回的行政区信息。
type Location struct {
	Province         string
	City             string
	District         string
	Township         string
	Adcode           string
	FormattedAddress string
	// Display 是写入 vehicles.location 的展示文案，如「厦门市湖里区」。
	Display string
}

// Geocoder 根据经纬度反查行政区。
type Geocoder interface {
	Reverse(ctx context.Context, lat, lng float64) (*Location, error)
}

// AmapGeocoder 调用高德 Web 服务逆地理编码接口。
type AmapGeocoder struct {
	key      string
	endpoint string
	client   *http.Client
}

// NewAmapGeocoder 创建高德逆地理编码客户端。
func NewAmapGeocoder(key string) *AmapGeocoder {
	return &AmapGeocoder{
		key:      strings.TrimSpace(key),
		endpoint: defaultAmapEndpoint,
		client:   &http.Client{Timeout: 5 * time.Second},
	}
}

// Reverse 把经纬度转换为城市、区县等行政区信息。
func (g *AmapGeocoder) Reverse(ctx context.Context, lat, lng float64) (*Location, error) {
	if g == nil || g.key == "" {
		return nil, fmt.Errorf("高德 Web 服务 key 未配置")
	}
	if !validCoordinates(lat, lng) {
		return nil, fmt.Errorf("经纬度不合法: lat=%v lng=%v", lat, lng)
	}

	query := url.Values{}
	query.Set("key", g.key)
	// 高德要求 location=经度,纬度（注意顺序与 lat/lng 相反）。
	query.Set("location", strconv.FormatFloat(lng, 'f', 6, 64)+","+strconv.FormatFloat(lat, 'f', 6, 64))
	query.Set("extensions", "base")
	query.Set("output", "JSON")

	endpoint := g.endpoint
	if endpoint == "" {
		endpoint = defaultAmapEndpoint
	}
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint+"?"+query.Encode(), nil)
	if err != nil {
		return nil, fmt.Errorf("构造高德逆地理编码请求失败")
	}
	client := g.client
	if client == nil {
		client = &http.Client{Timeout: 5 * time.Second}
	}
	response, err := client.Do(request)
	if err != nil {
		// url.Error 会带完整 URL（包含 key），只保留底层错误，避免把密钥写进日志。
		var urlErr *url.Error
		if errors.As(err, &urlErr) && urlErr.Err != nil {
			return nil, fmt.Errorf("请求高德逆地理编码: %w", urlErr.Err)
		}
		return nil, fmt.Errorf("请求高德逆地理编码失败")
	}
	defer response.Body.Close()

	raw, err := io.ReadAll(io.LimitReader(response.Body, 1<<20))
	if err != nil {
		return nil, fmt.Errorf("读取高德逆地理编码响应: %w", err)
	}
	if response.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("高德逆地理编码返回 HTTP %d: %s",
			response.StatusCode, truncateRunes(string(raw), 200))
	}

	var body amapResponse
	if err := json.Unmarshal(raw, &body); err != nil {
		return nil, fmt.Errorf("高德逆地理编码响应不是合法 JSON: %w", err)
	}
	if body.Status != "1" {
		return nil, fmt.Errorf("高德逆地理编码失败: %s（infocode=%s）", body.Info, body.InfoCode)
	}

	addr := body.Regeocode.AddressComponent
	loc := &Location{
		Province:         strings.TrimSpace(string(addr.Province)),
		City:             strings.TrimSpace(string(addr.City)),
		District:         strings.TrimSpace(string(addr.District)),
		Township:         strings.TrimSpace(string(addr.Township)),
		Adcode:           strings.TrimSpace(string(addr.Adcode)),
		FormattedAddress: strings.TrimSpace(string(body.Regeocode.FormattedAddress)),
	}
	loc.Display = displayText(loc)
	if loc.Display == "" {
		return nil, fmt.Errorf("高德逆地理编码没有返回可用位置")
	}
	return loc, nil
}

type amapResponse struct {
	Status    string `json:"status"`
	Info      string `json:"info"`
	InfoCode  string `json:"infocode"`
	Regeocode struct {
		FormattedAddress amapText `json:"formatted_address"`
		AddressComponent struct {
			Province amapText `json:"province"`
			City     amapText `json:"city"`
			District amapText `json:"district"`
			Township amapText `json:"township"`
			Adcode   amapText `json:"adcode"`
		} `json:"addressComponent"`
	} `json:"regeocode"`
}

// amapText 兼容高德把空字段返回成 ""、null 或 [] 的情况。
type amapText string

func (t *amapText) UnmarshalJSON(data []byte) error {
	trimmed := bytes.TrimSpace(data)
	if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")) || trimmed[0] == '[' || trimmed[0] == '{' {
		*t = ""
		return nil
	}
	if trimmed[0] == '"' {
		var value string
		if err := json.Unmarshal(trimmed, &value); err != nil {
			return err
		}
		*t = amapText(value)
		return nil
	}
	*t = amapText(string(trimmed))
	return nil
}

func displayText(loc *Location) string {
	region := loc.Province
	if loc.City != "" && loc.City != loc.Province {
		region = loc.City
	}
	display := region
	if loc.District != "" {
		display += loc.District
	} else if loc.Township != "" {
		display += loc.Township
	}
	display = strings.TrimSpace(display)
	if display == "" {
		display = loc.FormattedAddress
	}
	return truncateRunes(display, maxLocationRunes)
}

func validCoordinates(lat, lng float64) bool {
	if math.IsNaN(lat) || math.IsNaN(lng) || math.IsInf(lat, 0) || math.IsInf(lng, 0) {
		return false
	}
	if lat < -90 || lat > 90 || lng < -180 || lng > 180 {
		return false
	}
	return !(lat == 0 && lng == 0)
}

func truncateRunes(s string, limit int) string {
	if limit <= 0 || utf8.RuneCountInString(s) <= limit {
		return s
	}
	return string([]rune(s)[:limit])
}
