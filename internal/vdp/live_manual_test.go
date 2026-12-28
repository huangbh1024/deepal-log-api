package vdp

import (
	"context"
	"encoding/json"
	"os"
	"testing"
	"time"

	"github.com/huangbh1024/deepal-log-api/internal/model"
)

// TestLivePollOnce 只在设置了 VDP_LIVE_CREDS（creds.json 的内容）时跑，用于手动验证服务端直连。
// ⚠️ 会真的连 MQTT broker：一个账号只允许一条连接，会顶掉手机深蓝 App 的连接（App 几秒后会自己重连）。
func TestLivePollOnce(t *testing.T) {
	raw := os.Getenv("VDP_LIVE_CREDS")
	if raw == "" {
		t.Skip("VDP_LIVE_CREDS 未设置，跳过实连测试")
	}
	var creds model.VehicleCredentials
	if err := json.Unmarshal([]byte(raw), &creds); err != nil {
		t.Fatalf("VDP_LIVE_CREDS 不是合法 JSON: %v", err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()

	started := time.Now()
	input, err := PollOnce(ctx, creds)
	if err != nil {
		t.Fatalf("PollOnce: %v", err)
	}
	t.Logf("soc=%.1f rangeKm=%.1f odometerKm=%.1f carStatus=%d capturedAt=%s cost=%s",
		input.Soc, input.RangeKm, input.OdometerKm, input.CarStatus,
		input.CapturedAt.Format(time.RFC3339), time.Since(started).Round(time.Millisecond))
	t.Logf("tirePressureBar=%.2f maintenanceDaysLeft=%d maintenanceKmLeft=%d",
		input.TirePressureBar, input.MaintenanceDaysLeft, input.MaintenanceKmLeft)
	if input.Soc <= 0 {
		t.Fatalf("soc = %v", input.Soc)
	}
}
