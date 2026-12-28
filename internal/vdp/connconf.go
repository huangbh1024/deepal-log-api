package vdp

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/huangbh1024/deepal-log-api/internal/model"
)

// cy-m（车云连接配置 / 鉴权）两个接口，都是 POST、带 X-VCS-User-Token 头（大小写敏感）。
const (
	vcsBaseURL      = "https://cy-m.shenlanche.com.cn"
	pathGetConnConf = "/app-apigw/vot-connect-conf-center/api/device/getConnConf"
	pathGetAuthTok  = "/app-apigw/vot-connect-auth-center/api/auth/getAuthTokenByUserId"
	// vcsTokenHeader 必须原样大小写发出去（net/http 的 Header.Set 会规范化成 X-Vcs-User-Token，服务端会报 40005）。
	vcsTokenHeader = "X-VCS-User-Token"
)

// connPlan 是 getConnConf 里 VDP 直连需要的部分：broker 地址 + loginout topic + 订阅列表。
type connPlan struct {
	Host            string
	Port            int
	LoginDID        string
	LoginTopic      string
	EventsTopic     string
	PropsReqTopic   string
	SubscribeTopics []string
}

type connConfResponse struct {
	Code int    `json:"code"`
	Msg  string `json:"msg"`
	Data struct {
		MQTTConnectionInfos []struct {
			ClusterInfos []struct {
				BrokerURL string `json:"brokerUrl"`
				// brokerPort 在响应里是字符串（"8883"），json.Number 数字/字符串都能收。
				BrokerPort json.Number `json:"brokerPort"`
			} `json:"clusterInfos"`
			TopicInfos []struct {
				MsgType   string   `json:"msgType"`
				PubTopics []string `json:"pubTopics"`
				SubTopics []string `json:"subTopics"`
			} `json:"topicInfos"`
		} `json:"mqttConnectionInfos"`
	} `json:"data"`
}

type authTokenResponse struct {
	Code int    `json:"code"`
	Msg  string `json:"msg"`
	Data struct {
		AuthToken string `json:"authToken"`
	} `json:"data"`
}

func fetchConnPlan(ctx context.Context, client *http.Client, creds model.VehicleCredentials) (*connPlan, error) {
	now := time.Now().UnixMilli()
	body := map[string]any{
		"carId":           creds.CarID,
		"confTimestamp":   now,
		"deviceId":        creds.TboxDeviceID,
		"deviceTimestamp": now,
		"deviceType":      1,
	}
	var resp connConfResponse
	if err := postVCS(ctx, client, creds.VcsToken, pathGetConnConf, body, &resp); err != nil {
		return nil, err
	}
	if len(resp.Data.MQTTConnectionInfos) == 0 || len(resp.Data.MQTTConnectionInfos[0].ClusterInfos) == 0 {
		return nil, fmt.Errorf("getConnConf 没返回 MQTT 连接信息（vcsToken 过期？code=%d msg=%s）", resp.Code, resp.Msg)
	}
	info := resp.Data.MQTTConnectionInfos[0]
	cluster := info.ClusterInfos[0]
	port, err := strconv.Atoi(cluster.BrokerPort.String())
	if err != nil {
		return nil, fmt.Errorf("getConnConf 里的 brokerPort 不是数字: %q", cluster.BrokerPort)
	}

	plan := &connPlan{
		Host:          strings.TrimPrefix(cluster.BrokerURL, "ssl://"),
		Port:          port,
		EventsTopic:   "$vdp/" + creds.TboxDeviceID + "/events/down",
		PropsReqTopic: "$vdp/" + creds.TboxDeviceID + "/properties/get/req",
	}
	subSeen := make(map[string]bool)
	for _, ti := range info.TopicInfos {
		for _, sub := range ti.SubTopics {
			if strings.Contains(sub, "/commands/") || strings.Contains(sub, "/set/") {
				continue
			}
			if !subSeen[sub] {
				subSeen[sub] = true
				plan.SubscribeTopics = append(plan.SubscribeTopics, sub)
			}
		}
		for _, pub := range ti.PubTopics {
			if plan.LoginTopic == "" && strings.HasSuffix(pub, "/loginout/req") {
				plan.LoginTopic = pub
				if parts := strings.Split(pub, "/"); len(parts) > 1 {
					plan.LoginDID = parts[1]
				}
			}
		}
	}
	if plan.LoginTopic == "" || plan.LoginDID == "" {
		return nil, fmt.Errorf("getConnConf 里没找到 loginout/req 的 pubTopic")
	}
	if plan.Host == "" || plan.Port == 0 {
		return nil, fmt.Errorf("getConnConf 没给出 broker 地址")
	}
	return plan, nil
}

func fetchAuthToken(ctx context.Context, client *http.Client, creds model.VehicleCredentials) (string, error) {
	var resp authTokenResponse
	if err := postVCS(ctx, client, creds.VcsToken, pathGetAuthTok, nil, &resp); err != nil {
		return "", err
	}
	if resp.Data.AuthToken == "" {
		return "", fmt.Errorf("getAuthTokenByUserId 没返回 authToken（code=%d msg=%s）", resp.Code, resp.Msg)
	}
	return resp.Data.AuthToken, nil
}

func postVCS(ctx context.Context, client *http.Client, vcsToken, path string, payload any, out any) error {
	var body []byte
	if payload != nil {
		encoded, err := json.Marshal(payload)
		if err != nil {
			return err
		}
		body = encoded
	}
	request, err := http.NewRequestWithContext(ctx, http.MethodPost, vcsBaseURL+path, bytes.NewReader(body))
	if err != nil {
		return err
	}
	if payload != nil {
		request.Header.Set("Content-Type", "application/json")
	}
	request.Header[vcsTokenHeader] = []string{vcsToken}

	response, err := client.Do(request)
	if err != nil {
		return fmt.Errorf("请求 %s 失败: %w", path, err)
	}
	defer response.Body.Close()
	raw, err := io.ReadAll(io.LimitReader(response.Body, 1<<20))
	if err != nil {
		return fmt.Errorf("读取 %s 响应: %w", path, err)
	}
	if response.StatusCode != http.StatusOK {
		return fmt.Errorf("%s 返回 HTTP %d: %s", path, response.StatusCode, truncate(string(raw), 200))
	}
	if err := json.Unmarshal(raw, out); err != nil {
		return fmt.Errorf("%s 响应不是合法 JSON: %w（%s）", path, err, truncate(string(raw), 200))
	}
	return nil
}

func truncate(s string, limit int) string {
	if len(s) <= limit {
		return s
	}
	return s[:limit] + "…"
}
