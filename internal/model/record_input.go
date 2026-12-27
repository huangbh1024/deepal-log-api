package model

import "strings"

// Validate 校验「记一笔」入参，规则与客户端 validateRecordInput 一致：
// 金额必须 > 0；charge 还要求 kwh > 0；非充电类型的 kwh 必须为 0。
// 返回空串表示通过，否则返回可直接展示给用户的中文提示。
func (in *NewRecordInput) Validate() string {
	in.Type = strings.TrimSpace(in.Type)
	in.Station = strings.TrimSpace(in.Station)

	switch RecordType(in.Type) {
	case RecordTypeCharge, RecordTypeParking, RecordTypeMaintenance, RecordTypeToll:
	default:
		return "type 必须是 charge / parking / maintenance / toll 之一"
	}
	if in.CostCents <= 0 {
		return "请填写有效的实付金额"
	}
	if in.Kwh < 0 {
		return "充电量不能为负数"
	}
	if RecordType(in.Type) == RecordTypeCharge {
		if in.Kwh <= 0 {
			return "请填写有效的充电量"
		}
	} else if in.Kwh != 0 {
		return "非充电类型的 kwh 必须为 0"
	}
	if len([]rune(in.Station)) > 128 {
		return "站点名称不能超过 128 个字符"
	}
	if in.UnitPriceCentsPerKwh != nil && *in.UnitPriceCentsPerKwh <= 0 {
		return "单价必须大于 0"
	}
	if in.OdometerKm != nil && *in.OdometerKm <= 0 {
		return "当前总里程必须大于 0"
	}
	return ""
}
