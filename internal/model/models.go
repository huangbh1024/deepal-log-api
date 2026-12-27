// Package model 定义与 deepal-log 客户端契约（docs/api-contract.md）一一对应的
// JSON 数据结构。字段名、枚举 code、金额单位（分）均以该契约为准。
package model

import "time"

// ---------- 枚举 code（契约「枚举 code」一节） ----------

// TrendRange 是能耗趋势图可选的时间周期。
type TrendRange string

const (
	TrendSevenDays  TrendRange = "sevenDays"
	TrendThirtyDays TrendRange = "thirtyDays"
	TrendSixMonths  TrendRange = "sixMonths"
	TrendOneYear    TrendRange = "oneYear"
)

// ExpenseCategory 是能耗开销构成分类，数组顺序即环形图顺序。
type ExpenseCategory string

const (
	ExpenseCharging    ExpenseCategory = "charging"
	ExpenseMaintenance ExpenseCategory = "maintenance"
	ExpenseParking     ExpenseCategory = "parking"
	ExpenseToll        ExpenseCategory = "toll"
	ExpenseCarWash     ExpenseCategory = "carWash"
	ExpenseOther       ExpenseCategory = "other"
)

// ExpenseCategoryOrder 是契约要求的固定 6 项顺序。
var ExpenseCategoryOrder = []ExpenseCategory{
	ExpenseCharging, ExpenseMaintenance, ExpenseParking, ExpenseToll, ExpenseCarWash, ExpenseOther,
}

// TrendRangeOrder 是 trendPeriods 的固定 4 项顺序。
var TrendRangeOrder = []TrendRange{TrendSevenDays, TrendThirtyDays, TrendSixMonths, TrendOneYear}

// EnergyRecordKind 是「最近记录」的图标语义。
type EnergyRecordKind string

const (
	RecordKindSupercharge EnergyRecordKind = "supercharge"
	RecordKindCharging    EnergyRecordKind = "charging"
	RecordKindParking     EnergyRecordKind = "parking"
)

// BillCategory 是账单分类（筛选 chips 的顺序）。
type BillCategory string

const (
	BillCategoryCharge      BillCategory = "charge"
	BillCategoryParking     BillCategory = "parking"
	BillCategoryMaintenance BillCategory = "maintenance"
	BillCategoryOther       BillCategory = "other"
)

// BillKind 是账单条目的图标 / 配色语义。
type BillKind string

const (
	BillKindSupercharge BillKind = "supercharge"
	BillKindCharging    BillKind = "charging"
	BillKindParking     BillKind = "parking"
	BillKindMaintenance BillKind = "maintenance"
	BillKindToll        BillKind = "toll"
	BillKindCarWash     BillKind = "carWash"
)

// StatsPeriod 是统计周期。
type StatsPeriod string

const (
	PeriodWeek     StatsPeriod = "week"
	PeriodMonth    StatsPeriod = "month"
	PeriodHalfYear StatsPeriod = "halfYear"
	PeriodYear     StatsPeriod = "year"
)

// EnergySplitKind 是能耗拆解项语义。
type EnergySplitKind string

const (
	SplitCommute EnergySplitKind = "commute"
	SplitHighway EnergySplitKind = "highway"
	SplitClimate EnergySplitKind = "climate"
	SplitSentry  EnergySplitKind = "sentry"
)

// EnergySplitUnit 是能耗拆解项的数值单位。
type EnergySplitUnit string

const (
	SplitUnitPer100Km EnergySplitUnit = "per100Km"
	SplitUnitKwh      EnergySplitUnit = "kwh"
)

// ChargingMethodKind 是补能方式语义。
type ChargingMethodKind string

const (
	ChargingHomeValley      ChargingMethodKind = "homeValley"
	ChargingPublicFast      ChargingMethodKind = "publicFast"
	ChargingDestinationSlow ChargingMethodKind = "destinationSlow"
)

// ElectricityRateKind 是电价档位。
type ElectricityRateKind string

const (
	RateValley ElectricityRateKind = "valley"
	RateFlat   ElectricityRateKind = "flat"
)

// ManagementItemKind 是「车辆标定与数据管理」列表项语义。
type ManagementItemKind string

const (
	ManagementCalibration ManagementItemKind = "calibration"
	ManagementOcrClassify ManagementItemKind = "ocrClassify"
	ManagementBackup      ManagementItemKind = "backup"
)

// RecordType 是「记一笔」的记账类型。
type RecordType string

const (
	RecordTypeCharge      RecordType = "charge"
	RecordTypeParking     RecordType = "parking"
	RecordTypeMaintenance RecordType = "maintenance"
	RecordTypeToll        RecordType = "toll"
)

// ---------- 1. GET /api/energy/overview ----------

type EnergyOverview struct {
	Vehicle       VehicleStatus    `json:"vehicle"`
	Cost          CostSummary      `json:"cost"`
	QuickMetrics  QuickMetrics     `json:"quickMetrics"`
	TrendPeriods  []TrendPeriod    `json:"trendPeriods"`
	Expenses      ExpenseBreakdown `json:"expenses"`
	RecentRecords []RecentRecord   `json:"recentRecords"`
}

type VehicleStatus struct {
	Name                string    `json:"name"`
	Powertrain          string    `json:"powertrain"`
	Online              bool      `json:"online"`
	RangeKm             int       `json:"rangeKm"`
	BatteryPercent      int       `json:"batteryPercent"`
	UpdatedAt           time.Time `json:"updatedAt"`
	ModeLabel           string    `json:"modeLabel"`
	Location            string    `json:"location"`
	MaintenanceDaysLeft int       `json:"maintenanceDaysLeft"`
	MaintenanceKmLeft   int       `json:"maintenanceKmLeft"`
	UnreadNotifications int       `json:"unreadNotifications"`
}

type CostSummary struct {
	CostPerKmCents            int     `json:"costPerKmCents"`
	MonthOverMonthPercent     float64 `json:"monthOverMonthPercent"`
	MonthCostCents            int     `json:"monthCostCents"`
	MonthKm                   int     `json:"monthKm"`
	ElectricityCostPerKmCents int     `json:"electricityCostPerKmCents"`
}

type QuickMetrics struct {
	TodayDistanceKm               float64 `json:"todayDistanceKm"`
	TodayConsumptionKwhPer100Km   float64 `json:"todayConsumptionKwhPer100Km"`
	AverageConsumptionKwhPer100Km float64 `json:"averageConsumptionKwhPer100Km"`
	ChargesThisMonth              int     `json:"chargesThisMonth"`
	TirePressureBar               float64 `json:"tirePressureBar"`
	NextMaintenanceKm             int     `json:"nextMaintenanceKm"`
}

type TrendPeriod struct {
	Range                TrendRange `json:"range"`
	TotalCents           int        `json:"totalCents"`
	SavedVsPreviousCents int        `json:"savedVsPreviousCents"`
}

type ExpenseBreakdown struct {
	TotalCents int           `json:"totalCents"`
	Items      []ExpenseItem `json:"items"`
}

type ExpenseItem struct {
	Category    ExpenseCategory `json:"category"`
	AmountCents int             `json:"amountCents"`
}

type RecentRecord struct {
	Kind           EnergyRecordKind `json:"kind"`
	Title          string           `json:"title"`
	OccurredLabel  string           `json:"occurredLabel"`
	Detail         string           `json:"detail"`
	AmountCents    int              `json:"amountCents"`
	UnitPriceLabel *string          `json:"unitPriceLabel,omitempty"`
}

// ---------- 2. GET /api/bills/overview ----------

type BillsOverview struct {
	VehicleStatusLabel  string           `json:"vehicleStatusLabel"`
	UnreadNotifications int              `json:"unreadNotifications"`
	Summary             BillMonthSummary `json:"summary"`
	Groups              []BillGroup      `json:"groups"`
}

type BillMonthSummary struct {
	Month       string              `json:"month"`
	TotalCents  int                 `json:"totalCents"`
	RecordCount int                 `json:"recordCount"`
	Categories  []BillCategoryTotal `json:"categories"`
}

type BillCategoryTotal struct {
	Label       string `json:"label"`
	AmountCents int    `json:"amountCents"`
}

type BillGroup struct {
	Title   string       `json:"title"`
	Records []BillRecord `json:"records"`
}

type BillRecord struct {
	Category    string  `json:"category"`
	Kind        string  `json:"kind"`
	Title       string  `json:"title"`
	Meta        string  `json:"meta"`
	AmountCents int     `json:"amountCents"`
	Badge       *string `json:"badge,omitempty"`
	Note        *string `json:"note,omitempty"`
}

// ---------- 3. GET /api/stats/overview ----------

type StatsOverview struct {
	VehicleStatusLabel   string          `json:"vehicleStatusLabel"`
	UnreadNotifications  int             `json:"unreadNotifications"`
	ReferenceKwhPer100Km float64         `json:"referenceKwhPer100Km"`
	DefaultPeriod        StatsPeriod     `json:"defaultPeriod"`
	Snapshots            []StatsSnapshot `json:"snapshots"`
}

type StatsSnapshot struct {
	Period   StatsPeriod       `json:"period"`
	Score    EfficiencyScore   `json:"score"`
	Daily    []DailyPoint      `json:"daily"`
	Splits   []EnergySplitItem `json:"splits"`
	Charging ChargingStructure `json:"charging"`
}

type EfficiencyScore struct {
	KwhPer100Km            float64 `json:"kwhPer100Km"`
	WltpAchievementPercent float64 `json:"wltpAchievementPercent"`
	BetterThanPercent      int     `json:"betterThanPercent"`
	TotalKwh               float64 `json:"totalKwh"`
	TotalKm                int     `json:"totalKm"`
	RegenKwh               float64 `json:"regenKwh"`
}

type DailyPoint struct {
	Label       string  `json:"label"`
	KwhPer100Km float64 `json:"kwhPer100Km"`
}

type EnergySplitItem struct {
	Kind    EnergySplitKind `json:"kind"`
	Label   string          `json:"label"`
	Value   float64         `json:"value"`
	Unit    EnergySplitUnit `json:"unit"`
	Percent int             `json:"percent"`
}

type ChargingStructure struct {
	Items      []ChargingMethodItem `json:"items"`
	SavedCents int                  `json:"savedCents"`
}

type ChargingMethodItem struct {
	Kind             ChargingMethodKind `json:"kind"`
	Label            string             `json:"label"`
	Kwh              float64            `json:"kwh"`
	PriceCentsPerKwh int                `json:"priceCentsPerKwh"`
}

// ---------- 4. GET /api/profile/overview ----------

type ProfileOverview struct {
	VehicleStatusLabel  string             `json:"vehicleStatusLabel"`
	UnreadNotifications int                `json:"unreadNotifications"`
	Owner               OwnerProfile       `json:"owner"`
	Calibration         VehicleCalibration `json:"calibration"`
	Budget              MonthlyBudget      `json:"budget"`
	Rates               []ElectricityRate  `json:"rates"`
	Preferences         ProfilePreferences `json:"preferences"`
	ManagementItems     []ManagementItem   `json:"managementItems"`
	AppIdentity         AppIdentity        `json:"appIdentity"`
}

type OwnerProfile struct {
	Name            string `json:"name"`
	StreakDays      int    `json:"streakDays"`
	VehicleName     string `json:"vehicleName"`
	EnergyType      string `json:"energyType"`
	Plate           string `json:"plate"`
	TotalKm         int    `json:"totalKm"`
	SavedCents      int    `json:"savedCents"`
	CarbonReducedKg int    `json:"carbonReducedKg"`
}

type VehicleCalibration struct {
	BatteryKwh          float64 `json:"batteryKwh"`
	OfficialKwhPer100Km float64 `json:"officialKwhPer100Km"`
}

type MonthlyBudget struct {
	SpentCents  int `json:"spentCents"`
	BudgetCents int `json:"budgetCents"`
}

type ElectricityRate struct {
	Kind             ElectricityRateKind `json:"kind"`
	Label            string              `json:"label"`
	PriceCentsPerKwh int                 `json:"priceCentsPerKwh"`
	WindowLabel      string              `json:"windowLabel"`
}

type ProfilePreferences struct {
	AutoValleyRecognition bool `json:"autoValleyRecognition"`
	HighPriceAlert        bool `json:"highPriceAlert"`
	OcrAutoClassify       bool `json:"ocrAutoClassify"`
}

type ManagementItem struct {
	Kind     ManagementItemKind `json:"kind"`
	Title    string             `json:"title"`
	Subtitle string             `json:"subtitle"`
}

type AppIdentity struct {
	Name     string `json:"name"`
	Version  string `json:"version"`
	SyncNote string `json:"syncNote"`
	Badge    string `json:"badge"`
}

// ---------- 5. POST /api/records ----------

// NewRecordInput 是「记一笔」的请求体。契约表格只列了前 4 个字段，
// 后 3 个是契约备注里提到、落库需要用到的可选扩展字段。
type NewRecordInput struct {
	Type                 string     `json:"type"`
	Station              string     `json:"station"`
	Kwh                  float64    `json:"kwh"`
	CostCents            int        `json:"costCents"`
	UnitPriceCentsPerKwh *int       `json:"unitPriceCentsPerKwh,omitempty"`
	OdometerKm           *int       `json:"odometerKm,omitempty"`
	OccurredAt           *time.Time `json:"occurredAt,omitempty"`
}

// CreatedRecord 是 POST /api/records 的 201 响应体。
type CreatedRecord struct {
	ID         string    `json:"id"`
	Type       string    `json:"type"`
	Station    string    `json:"station"`
	Kwh        float64   `json:"kwh"`
	CostCents  int       `json:"costCents"`
	OccurredAt time.Time `json:"occurredAt"`
	CreatedAt  time.Time `json:"createdAt"`
}

// ---------- 7. PATCH /api/profile/preferences ----------

// PreferencesPatch 是三个开关的任意子集（nil 表示不修改）。
type PreferencesPatch struct {
	AutoValleyRecognition *bool `json:"autoValleyRecognition,omitempty"`
	HighPriceAlert        *bool `json:"highPriceAlert,omitempty"`
	OcrAutoClassify       *bool `json:"ocrAutoClassify,omitempty"`
}

// ---------- 8. GET /api/notifications（契约「待确认」项） ----------

type Notification struct {
	ID         string    `json:"id"`
	Title      string    `json:"title"`
	Body       string    `json:"body"`
	Kind       string    `json:"kind"`
	OccurredAt time.Time `json:"occurredAt"`
	Read       bool      `json:"read"`
}

type NotificationsOverview struct {
	UnreadCount int            `json:"unreadCount"`
	Items       []Notification `json:"items"`
}

// ---------- 9. GET /api/vehicles（契约「待确认」项） ----------

type VehicleSummary struct {
	ID         string `json:"id"`
	Name       string `json:"name"`
	ModelName  string `json:"modelName"`
	Plate      string `json:"plate"`
	Powertrain string `json:"powertrain"`
	Online     bool   `json:"online"`
	Active     bool   `json:"active"`
}

type VehiclesOverview struct {
	ActiveVehicleID string           `json:"activeVehicleId"`
	Vehicles        []VehicleSummary `json:"vehicles"`
}

// ---------- 10. GET /api/records（契约「待确认」项） ----------

type RecordItem struct {
	ID          string    `json:"id"`
	Type        string    `json:"type"`
	Category    string    `json:"category"`
	Kind        string    `json:"kind"`
	Title       string    `json:"title"`
	Station     string    `json:"station"`
	Meta        string    `json:"meta"`
	AmountCents int       `json:"amountCents"`
	Kwh         float64   `json:"kwh"`
	OccurredAt  time.Time `json:"occurredAt"`
	Badge       *string   `json:"badge,omitempty"`
	Note        *string   `json:"note,omitempty"`
}

type RecordsPage struct {
	Items []RecordItem `json:"items"`
	Page  int          `json:"page"`
	Size  int          `json:"size"`
	Total int          `json:"total"`
}
