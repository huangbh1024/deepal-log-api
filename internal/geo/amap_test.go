package geo

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestAmapGeocoderReverse(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v3/geocode/regeo" {
			t.Errorf("path = %q, want /v3/geocode/regeo", r.URL.Path)
		}
		if got := r.URL.Query().Get("key"); got != "test-key" {
			t.Errorf("key = %q, want test-key", got)
		}
		if got := r.URL.Query().Get("location"); got != "118.033691,24.632820" {
			t.Errorf("location = %q, want 118.033691,24.632820（经度在前）", got)
		}
		if got := r.URL.Query().Get("extensions"); got != "base" {
			t.Errorf("extensions = %q, want base", got)
		}
		_, _ = w.Write([]byte(`{
			"status": "1",
			"info": "OK",
			"infocode": "10000",
			"regeocode": {
				"formatted_address": "福建省厦门市湖里区某路",
				"addressComponent": {
					"province": "福建省",
					"city": "厦门市",
					"district": "湖里区",
					"township": "湖里街道",
					"adcode": "350206"
				}
			}
		}`))
	}))
	defer server.Close()

	geocoder := NewAmapGeocoder("test-key")
	geocoder.endpoint = server.URL + "/v3/geocode/regeo"
	geocoder.client = server.Client()

	loc, err := geocoder.Reverse(context.Background(), 24.63282, 118.033691)
	if err != nil {
		t.Fatalf("Reverse: %v", err)
	}
	if loc.Display != "厦门市湖里区" {
		t.Fatalf("Display = %q, want 厦门市湖里区", loc.Display)
	}
	if loc.Province != "福建省" || loc.City != "厦门市" || loc.District != "湖里区" {
		t.Fatalf("loc = %+v", loc)
	}
	if loc.Township != "湖里街道" || loc.Adcode != "350206" {
		t.Fatalf("township/adcode = %q/%q", loc.Township, loc.Adcode)
	}
	if loc.FormattedAddress != "福建省厦门市湖里区某路" {
		t.Fatalf("FormattedAddress = %q", loc.FormattedAddress)
	}
}

func TestAmapGeocoderMunicipalityWithEmptyCity(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{
			"status": "1",
			"info": "OK",
			"regeocode": {
				"formatted_address": "北京市朝阳区某路",
				"addressComponent": {
					"province": "北京市",
					"city": [],
					"district": "朝阳区",
					"township": "三里屯街道",
					"adcode": 110105
				}
			}
		}`))
	}))
	defer server.Close()

	geocoder := NewAmapGeocoder("test-key")
	geocoder.endpoint = server.URL
	geocoder.client = server.Client()

	loc, err := geocoder.Reverse(context.Background(), 39.933, 116.455)
	if err != nil {
		t.Fatalf("Reverse: %v", err)
	}
	if loc.Display != "北京市朝阳区" {
		t.Fatalf("Display = %q, want 北京市朝阳区", loc.Display)
	}
	if loc.City != "" {
		t.Fatalf("City = %q, want 空", loc.City)
	}
	if loc.Adcode != "110105" {
		t.Fatalf("Adcode = %q, want 110105", loc.Adcode)
	}
}

func TestAmapGeocoderReportsAPIError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"status":"0","info":"DAILY_QUERY_OVER_LIMIT","infocode":"10003"}`))
	}))
	defer server.Close()

	geocoder := NewAmapGeocoder("test-key")
	geocoder.endpoint = server.URL
	geocoder.client = server.Client()

	_, err := geocoder.Reverse(context.Background(), 24.63282, 118.033691)
	if err == nil || !strings.Contains(err.Error(), "DAILY_QUERY_OVER_LIMIT") {
		t.Fatalf("err = %v, want DAILY_QUERY_OVER_LIMIT", err)
	}
}

func TestAmapGeocoderRejectsEmptyLocation(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{
			"status":"1","info":"OK",
			"regeocode":{"formatted_address":[],"addressComponent":{"province":[],"city":[],"district":[],"township":[]}}
		}`))
	}))
	defer server.Close()

	geocoder := NewAmapGeocoder("test-key")
	geocoder.endpoint = server.URL
	geocoder.client = server.Client()

	if _, err := geocoder.Reverse(context.Background(), 24.63282, 118.033691); err == nil ||
		!strings.Contains(err.Error(), "没有返回可用位置") {
		t.Fatalf("err = %v, want 没有返回可用位置", err)
	}
}

func TestAmapGeocoderErrorDoesNotLeakKey(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}))
	endpoint := server.URL
	server.Close()

	geocoder := NewAmapGeocoder("super-secret-key")
	geocoder.endpoint = endpoint
	geocoder.client = server.Client()

	_, err := geocoder.Reverse(context.Background(), 24.63282, 118.033691)
	if err == nil {
		t.Fatal("请求失败应该报错")
	}
	if strings.Contains(err.Error(), "super-secret-key") {
		t.Fatalf("错误信息泄露了高德 key: %v", err)
	}
}
