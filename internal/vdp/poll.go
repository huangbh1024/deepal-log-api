package vdp

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"fmt"
	"math"
	"math/big"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/huangbh1024/deepal-log-api/internal/model"
)

// conditionServices 是 properties/get/req 里一起要的 7 个 service（和 App 自己发的完全一致）。
var conditionServices = []string{
	"BDC_Service", "THU_Service", "PDCU_Service", "RFBT_Service", "BMS_Service", "OBC_Service", "car_condition",
}

// PollOnce 走一遍完整 VDP 流程（不依赖手机上的深蓝 App）：
// getConnConf → getAuthTokenByUserId → TLS MQTT CONNECT → SUBSCRIBE → loginout(拿 secretKey)
// → events/down + properties/get/req(加密) → properties/get/res → 解密 → car_condition。
func PollOnce(ctx context.Context, creds model.VehicleCredentials) (*model.IngestConditionInput, error) {
	if message := creds.Validate(); message != "" {
		return nil, fmt.Errorf("凭据不可用: %s", message)
	}
	httpClient := &http.Client{Timeout: 20 * time.Second}

	plan, err := fetchConnPlan(ctx, httpClient, creds)
	if err != nil {
		return nil, err
	}
	authToken, err := fetchAuthToken(ctx, httpClient, creds)
	if err != nil {
		return nil, err
	}

	client, err := dialMQTT(ctx, plan.Host, plan.Port)
	if err != nil {
		return nil, err
	}
	defer client.Close()

	clientID := plan.LoginDID + "_" + creds.DeviceID + "_phoneCtrl"
	if err := client.connect(clientID, plan.LoginDID, authToken, 60); err != nil {
		return nil, fmt.Errorf("MQTT 连接: %w", err)
	}
	if err := client.subscribe(1, plan.SubscribeTopics); err != nil {
		return nil, fmt.Errorf("MQTT 订阅: %w", err)
	}

	// ① loginout → secretKey
	now := time.Now().UnixMilli()
	loginID := fmt.Sprintf("%s_%d", plan.LoginDID, now*1000+randInt(1000))
	if err := client.publishJSON(plan.LoginTopic, map[string]any{
		"did": plan.LoginDID,
		"dt":  now,
		"e":   0,
		"mt":  "loginout",
		"pl":  "true",
		"r":   loginID,
		"sers": []any{map[string]any{
			"order":        0,
			"params":       map[string]any{"encryptEnable": 1, "loginReason": 0, "ts": now, "zipType": "gzip"},
			"service_code": "login",
		}},
		"st": 0, "tf": 1, "v": "v1.0.0", "z": "unzip",
	}); err != nil {
		return nil, err
	}
	secret, err := awaitSecret(client, ctx)
	if err != nil {
		return nil, err
	}

	// ② events/down：App 每次拉车况前都先发这条 PropertyLoadEvent
	eventID := fmt.Sprintf("%s_%d", creds.TboxDeviceID, now*1000+randInt(1000))
	if err := client.publishJSON(plan.EventsTopic, map[string]any{
		"did": creds.TboxDeviceID,
		"dt":  now,
		"e":   0,
		"mt":  "events",
		"r":   eventID,
		"sers": []any{map[string]any{
			"event_code":   "PropertyLoadEvent",
			"order":        0,
			"service_code": "common_service",
		}},
		"st": 0, "tf": 1, "v": "v1.0.0", "z": "unzip",
	}); err != nil {
		return nil, err
	}

	// ③ properties/get/req（sers 是「gzip → base64 → AES-CBC(key=secretKey, iv=MD5(r)) → base64」）
	serviceReqID := fmt.Sprintf("%d_1", now)
	services := make([]map[string]any, 0, len(conditionServices))
	for _, code := range conditionServices {
		item := map[string]any{
			"order":          1,
			"send_strategy":  "immediately",
			"service_code":   code,
			"service_req_id": serviceReqID,
		}
		if code == "car_condition" {
			item["params"] = map[string]any{}
		}
		services = append(services, item)
	}
	plain, err := json.Marshal(services)
	if err != nil {
		return nil, err
	}
	reqID := fmt.Sprintf("%s_%d", creds.TboxDeviceID, now*1000+randInt(1000))
	encrypted, err := encryptPayload(plain, secret, reqID)
	if err != nil {
		return nil, fmt.Errorf("加密 properties/get/req: %w", err)
	}
	if err := client.publishJSON(plan.PropsReqTopic, map[string]any{
		"did":  creds.TboxDeviceID,
		"dt":   now,
		"e":    1,
		"mt":   "properties",
		"r":    reqID,
		"sers": encrypted,
		"st":   now, "tf": 1, "v": "v1.0.0", "z": "gzip",
	}); err != nil {
		return nil, err
	}

	// ④ 等 properties/get/res → 解密 → car_condition
	return awaitCondition(client, ctx, secret, reqID)
}

type secretEnvelope struct {
	RS []struct {
		Data struct {
			SecretKey string `json:"secretKey"`
		} `json:"data"`
		Params struct {
			SecretKey string `json:"secretKey"`
		} `json:"params"`
	} `json:"rs"`
}

func awaitSecret(client *mqttClient, ctx context.Context) (string, error) {
	deadline := deadlineOf(ctx, 20*time.Second)
	for {
		topic, payload, err := client.nextPublish(deadline)
		if err != nil {
			return "", fmt.Errorf("等 loginout/res 失败: %w", err)
		}
		if !strings.HasSuffix(topic, "/loginout/res") {
			continue
		}
		var envelope secretEnvelope
		if err := json.Unmarshal(payload, &envelope); err != nil {
			continue
		}
		for _, item := range envelope.RS {
			if item.Data.SecretKey != "" {
				return item.Data.SecretKey, nil
			}
			if item.Params.SecretKey != "" {
				return item.Params.SecretKey, nil
			}
		}
	}
}

func awaitCondition(client *mqttClient, ctx context.Context, secret, reqID string) (*model.IngestConditionInput, error) {
	deadline := deadlineOf(ctx, 30*time.Second)
	for {
		topic, payload, err := client.nextPublish(deadline)
		if err != nil {
			return nil, fmt.Errorf("等 properties/get/res 失败: %w", err)
		}
		if !strings.HasSuffix(topic, "/properties/get/res") {
			continue
		}
		var envelope struct {
			R  string `json:"r"`
			RS string `json:"rs"`
		}
		if err := json.Unmarshal(payload, &envelope); err != nil || envelope.RS == "" {
			continue
		}
		// properties/get/res 的 r 就是请求的 r（App 自己的请求是另一个 r，跳过）
		if envelope.R != reqID {
			continue
		}
		itemsJSON, err := decryptPayload(envelope.RS, secret, envelope.R)
		if err != nil {
			return nil, fmt.Errorf("解密 properties/get/res: %w", err)
		}
		var items []struct {
			ServiceCode string                     `json:"service_code"`
			Params      map[string]json.RawMessage `json:"params"`
		}
		if err := json.Unmarshal(itemsJSON, &items); err != nil {
			return nil, fmt.Errorf("properties/get/res 解密后不是 JSON 数组: %w", err)
		}
		for _, item := range items {
			if item.ServiceCode != "car_condition" {
				continue
			}
			return buildConditionInput(item.Params)
		}
		return nil, fmt.Errorf("properties/get/res 里没有 car_condition（%d 个 service）", len(items))
	}
}

// buildConditionInput 把 car_condition 的 184 个字段映射成要入库的一条车况。
func buildConditionInput(params map[string]json.RawMessage) (*model.IngestConditionInput, error) {
	soc, ok := numberParam(params, "soc")
	if !ok {
		return nil, fmt.Errorf("car_condition 里没有 soc")
	}
	rangeKm, _ := numberParam(params, "remainedPowerMile")
	odometerKm, _ := numberParam(params, "totalOdometer")
	carStatus, _ := numberParam(params, "carStatus")

	input := &model.IngestConditionInput{
		Soc:        soc,
		RangeKm:    rangeKm,
		OdometerKm: odometerKm,
		CarStatus:  int(math.Round(carStatus)),
		Source:     model.ConditionSourceVDP,
		RawJSON:    rawParamsJSON(params),
	}
	// 顺带从 car_condition 里抠出 App 要展示的胎压 / 保养字段。
	input.FillDerived()
	if lat, ok := numberParam(params, "lat"); ok && lat != 0 {
		input.Lat = &lat
	}
	if lng, ok := numberParam(params, "lng"); ok && lng != 0 {
		input.Lng = &lng
	}
	if date, ok := stringParam(params, "latestDate"); ok {
		input.CapturedAt = parseVehicleTime(date)
	}
	if input.CapturedAt.IsZero() {
		input.CapturedAt = time.Now().UTC()
	}
	if message := input.Validate(); message != "" {
		return nil, fmt.Errorf("car_condition 数据不合法: %s", message)
	}
	return input, nil
}

func numberParam(params map[string]json.RawMessage, key string) (float64, bool) {
	raw, ok := params[key]
	if !ok {
		return 0, false
	}
	var value float64
	if err := json.Unmarshal(raw, &value); err == nil {
		return value, true
	}
	// 有些字段是字符串形式的数字
	var text string
	if err := json.Unmarshal(raw, &text); err == nil {
		if parsed, err := strconv.ParseFloat(strings.TrimSpace(text), 64); err == nil {
			return parsed, true
		}
	}
	return 0, false
}

func stringParam(params map[string]json.RawMessage, key string) (string, bool) {
	raw, ok := params[key]
	if !ok {
		return "", false
	}
	var text string
	if err := json.Unmarshal(raw, &text); err != nil {
		return "", false
	}
	return text, true
}

func rawParamsJSON(params map[string]json.RawMessage) string {
	encoded, err := json.Marshal(params)
	if err != nil {
		return "{}"
	}
	return string(encoded)
}

// parseVehicleTime 解析车上时间 latestDate（Beijing 时间，形如 "2026-12-28 21:53:40"）。
func parseVehicleTime(raw string) time.Time {
	if parsed, err := time.ParseInLocation("2006-01-02 15:04:05", strings.TrimSpace(raw), cstZone); err == nil {
		return parsed.UTC()
	}
	if parsed, err := time.Parse(time.RFC3339, strings.TrimSpace(raw)); err == nil {
		return parsed.UTC()
	}
	return time.Time{}
}

var cstZone = time.FixedZone("CST", 8*60*60)

func deadlineOf(ctx context.Context, fallback time.Duration) time.Time {
	if deadline, ok := ctx.Deadline(); ok {
		return deadline
	}
	return time.Now().Add(fallback)
}

func randInt(n int64) int64 {
	value, err := rand.Int(rand.Reader, big.NewInt(n))
	if err != nil {
		return 0
	}
	return value.Int64()
}
