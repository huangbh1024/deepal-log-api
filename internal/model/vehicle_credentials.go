package model

import "strings"

// VehicleCredentials 是服务端直连 VDP（MQTT）取实时车况需要的 4 个凭据，
// 来自 deepal-lsp 模块导出的 creds.json（POST /api/vehicle/credentials 上传）。
type VehicleCredentials struct {
	VcsToken     string `json:"vcsToken"`
	CarID        string `json:"carId"`
	TboxDeviceID string `json:"tboxDeviceId"`
	DeviceID     string `json:"deviceId"`
}

// Validate 返回空串表示可用，否则返回可直接展示的中文提示。
func (c *VehicleCredentials) Validate() string {
	c.VcsToken = strings.TrimSpace(c.VcsToken)
	c.CarID = strings.TrimSpace(c.CarID)
	c.TboxDeviceID = strings.TrimSpace(c.TboxDeviceID)
	c.DeviceID = strings.TrimSpace(c.DeviceID)
	switch {
	case c.VcsToken == "":
		return "vcsToken 不能为空（creds.json 里的 vcsToken）"
	case c.CarID == "":
		return "carId 不能为空（creds.json 里的 carId）"
	case c.TboxDeviceID == "":
		return "tboxDeviceId 不能为空（creds.json 里的 tboxDeviceId）"
	case c.DeviceID == "":
		return "deviceId 不能为空（creds.json 里的 deviceId）"
	}
	return ""
}
