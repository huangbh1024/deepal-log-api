package store_test

import (
	"context"
	"database/sql"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/go-sql-driver/mysql"

	"github.com/huangbh1024/deepal-log-api/internal/model"
	"github.com/huangbh1024/deepal-log-api/internal/store"
)

// newTestStore 连接 MySQL 集成测试库。未设置 DEEPAL_TEST_DSN 时跳过。
// 测试会重建该库，请务必指向独立的测试库（库名需包含 test）。
func newTestStore(t *testing.T) *store.Store {
	t.Helper()
	rawDSN := os.Getenv("DEEPAL_TEST_DSN")
	if rawDSN == "" {
		t.Skip("DEEPAL_TEST_DSN 未设置，跳过 MySQL 集成测试")
	}
	cfg, err := mysql.ParseDSN(rawDSN)
	if err != nil {
		t.Fatalf("解析 DEEPAL_TEST_DSN: %v", err)
	}
	if cfg.DBName == "" || !strings.Contains(cfg.DBName, "test") {
		t.Fatalf("DEEPAL_TEST_DSN 必须指向名称含 test 的独立测试库，当前库名 %q", cfg.DBName)
	}

	adminCfg := cfg.Clone()
	adminCfg.DBName = ""
	admin, err := sql.Open("mysql", adminCfg.FormatDSN())
	if err != nil {
		t.Fatalf("打开 MySQL: %v", err)
	}
	defer admin.Close()
	if _, err := admin.Exec("DROP DATABASE IF EXISTS `" + cfg.DBName + "`"); err != nil {
		t.Fatalf("重置测试库: %v", err)
	}

	ctx := context.Background()
	db, err := store.Open(ctx, rawDSN)
	if err != nil {
		t.Fatalf("打开测试库: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	if err := store.Migrate(ctx, db); err != nil {
		t.Fatalf("执行迁移: %v", err)
	}
	if err := store.SeedDemo(ctx, db); err != nil {
		t.Fatalf("写入种子数据: %v", err)
	}
	return store.New(db)
}

func currentMonthStart(now time.Time) time.Time {
	return time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, now.Location())
}

func TestEnergyOverviewIsSelfConsistent(t *testing.T) {
	st := newTestStore(t)
	overview, err := st.EnergyOverview(context.Background())
	if err != nil {
		t.Fatalf("EnergyOverview: %v", err)
	}

	wantOrder := []model.ExpenseCategory{"charging", "maintenance", "parking", "toll", "carWash", "other"}
	if len(overview.Expenses.Items) != len(wantOrder) {
		t.Fatalf("expenses items = %d, want %d", len(overview.Expenses.Items), len(wantOrder))
	}
	sum := 0
	for i, item := range overview.Expenses.Items {
		if item.Category != wantOrder[i] {
			t.Fatalf("expenses[%d] = %s, want %s", i, item.Category, wantOrder[i])
		}
		sum += item.AmountCents
	}
	if sum != overview.Expenses.TotalCents || sum != overview.Cost.MonthCostCents {
		t.Fatalf("expenses not self-consistent: sum=%d total=%d monthCost=%d",
			sum, overview.Expenses.TotalCents, overview.Cost.MonthCostCents)
	}

	wantRanges := []model.TrendRange{"sevenDays", "thirtyDays", "sixMonths", "oneYear"}
	if len(overview.TrendPeriods) != len(wantRanges) {
		t.Fatalf("trend periods = %d, want 4", len(overview.TrendPeriods))
	}
	for i, period := range overview.TrendPeriods {
		if period.Range != wantRanges[i] {
			t.Fatalf("trend[%d].range = %s, want %s", i, period.Range, wantRanges[i])
		}
		if i > 0 && period.TotalCents < overview.TrendPeriods[i-1].TotalCents {
			t.Fatalf("trend totals should be non-decreasing: %+v", overview.TrendPeriods)
		}
	}

	if overview.Vehicle.UnreadNotifications != 12 {
		t.Fatalf("unreadNotifications = %d, want 12", overview.Vehicle.UnreadNotifications)
	}
	if overview.QuickMetrics.TodayDistanceKm != 34.6 {
		t.Fatalf("todayDistanceKm = %v, want 34.6", overview.QuickMetrics.TodayDistanceKm)
	}
	if overview.QuickMetrics.AverageConsumptionKwhPer100Km != 13.8 {
		t.Fatalf("averageConsumptionKwhPer100Km = %v, want 13.8", overview.QuickMetrics.AverageConsumptionKwhPer100Km)
	}

	if len(overview.RecentRecords) != 3 {
		t.Fatalf("recentRecords = %d, want 3", len(overview.RecentRecords))
	}
	first := overview.RecentRecords[0]
	if first.Title != "超充 · 南山科技园超充站" || first.OccurredLabel != "今天 17:30" || first.AmountCents != 6840 {
		t.Fatalf("unexpected first recent record: %+v", first)
	}
	if first.UnitPriceLabel == nil || *first.UnitPriceLabel != "¥1.26/度" {
		t.Fatalf("unexpected unitPriceLabel: %v", first.UnitPriceLabel)
	}
}

func TestBillsOverviewGroupsAndCategories(t *testing.T) {
	st := newTestStore(t)
	ctx := context.Background()
	overview, err := st.BillsOverview(ctx, currentMonthStart(time.Now()))
	if err != nil {
		t.Fatalf("BillsOverview: %v", err)
	}

	wantLabels := []string{"充电补能", "维保检测", "停车/高速"}
	if len(overview.Summary.Categories) != len(wantLabels) {
		t.Fatalf("summary categories = %d, want %d", len(overview.Summary.Categories), len(wantLabels))
	}
	categorySum := 0
	for i, item := range overview.Summary.Categories {
		if item.Label != wantLabels[i] {
			t.Fatalf("summary category[%d] = %q, want %q", i, item.Label, wantLabels[i])
		}
		categorySum += item.AmountCents
	}
	if categorySum != overview.Summary.TotalCents {
		t.Fatalf("category sum %d != total %d", categorySum, overview.Summary.TotalCents)
	}

	listed := 0
	for _, group := range overview.Groups {
		if group.Title == "" || len(group.Records) == 0 {
			t.Fatalf("empty bill group: %+v", group)
		}
		listed += len(group.Records)
	}
	if listed != overview.Summary.RecordCount {
		t.Fatalf("listed records %d != recordCount %d", listed, overview.Summary.RecordCount)
	}
	if len(overview.Groups) == 0 || !strings.HasPrefix(overview.Groups[0].Title, "今天 · ") {
		t.Fatalf("unexpected first group: %+v", overview.Groups)
	}

	empty, err := st.BillsOverview(ctx, time.Date(2024, 1, 1, 0, 0, 0, 0, time.Local))
	if err != nil {
		t.Fatalf("BillsOverview(empty month): %v", err)
	}
	if empty.Summary.TotalCents != 0 || empty.Summary.RecordCount != 0 || len(empty.Groups) != 0 {
		t.Fatalf("empty month should be zeroed: %+v", empty.Summary)
	}
}

func TestStatsOverviewReturnsAllFourPeriods(t *testing.T) {
	st := newTestStore(t)
	overview, err := st.StatsOverview(context.Background())
	if err != nil {
		t.Fatalf("StatsOverview: %v", err)
	}
	if overview.ReferenceKwhPer100Km != 14.5 || overview.DefaultPeriod != model.PeriodMonth {
		t.Fatalf("unexpected header: ref=%v default=%s", overview.ReferenceKwhPer100Km, overview.DefaultPeriod)
	}
	wantPeriods := []model.StatsPeriod{"week", "month", "halfYear", "year"}
	if len(overview.Snapshots) != len(wantPeriods) {
		t.Fatalf("snapshots = %d, want 4", len(overview.Snapshots))
	}
	for i, snapshot := range overview.Snapshots {
		if snapshot.Period != wantPeriods[i] {
			t.Fatalf("snapshot[%d].period = %s, want %s", i, snapshot.Period, wantPeriods[i])
		}
		if len(snapshot.Daily) != 7 || len(snapshot.Splits) != 4 || len(snapshot.Charging.Items) != 3 {
			t.Fatalf("snapshot %s has unexpected child counts", snapshot.Period)
		}
	}
	month := overview.Snapshots[1]
	if month.Score.KwhPer100Km != 13.8 || month.Score.TotalKm != 2140 || month.Charging.SavedCents != 11840 {
		t.Fatalf("unexpected month snapshot: %+v", month.Score)
	}
}

func TestProfileOverview(t *testing.T) {
	st := newTestStore(t)
	ctx := context.Background()
	profile, err := st.ProfileOverview(ctx)
	if err != nil {
		t.Fatalf("ProfileOverview: %v", err)
	}
	if profile.Owner.Name != "陈先生" || profile.Owner.Plate != "粤B·D89216" || profile.Owner.TotalKm != 25190 {
		t.Fatalf("unexpected owner: %+v", profile.Owner)
	}
	if profile.Calibration.BatteryKwh != 82 || profile.Calibration.OfficialKwhPer100Km != 14.5 {
		t.Fatalf("unexpected calibration: %+v", profile.Calibration)
	}
	if profile.Budget.BudgetCents != 120000 {
		t.Fatalf("budgetCents = %d", profile.Budget.BudgetCents)
	}
	if len(profile.Rates) != 2 || profile.Rates[0].Kind != model.RateValley || profile.Rates[0].PriceCentsPerKwh != 32 {
		t.Fatalf("unexpected rates: %+v", profile.Rates)
	}
	if profile.Preferences != (model.ProfilePreferences{AutoValleyRecognition: true, HighPriceAlert: true, OcrAutoClassify: true}) {
		t.Fatalf("unexpected defaults: %+v", profile.Preferences)
	}
	if len(profile.ManagementItems) != 3 || profile.AppIdentity.Version != "v2.4.0" {
		t.Fatalf("unexpected management/app identity")
	}

	energy, err := st.EnergyOverview(ctx)
	if err != nil {
		t.Fatalf("EnergyOverview: %v", err)
	}
	if profile.Budget.SpentCents != energy.Cost.MonthCostCents {
		t.Fatalf("budget spent %d != month cost %d", profile.Budget.SpentCents, energy.Cost.MonthCostCents)
	}
}

func TestCreateRecordUpdatesOverviews(t *testing.T) {
	st := newTestStore(t)
	ctx := context.Background()

	before, err := st.EnergyOverview(ctx)
	if err != nil {
		t.Fatalf("EnergyOverview before: %v", err)
	}
	created, err := st.CreateRecord(ctx, model.NewRecordInput{
		Type: "charge", Station: "测试超充站", Kwh: 30.5, CostCents: 3600,
	})
	if err != nil {
		t.Fatalf("CreateRecord: %v", err)
	}
	if created.ID == "" || created.CostCents != 3600 || created.Type != "charge" {
		t.Fatalf("unexpected created record: %+v", created)
	}

	after, err := st.EnergyOverview(ctx)
	if err != nil {
		t.Fatalf("EnergyOverview after: %v", err)
	}
	if after.Cost.MonthCostCents != before.Cost.MonthCostCents+3600 {
		t.Fatalf("month cost did not grow by 3600: %d -> %d", before.Cost.MonthCostCents, after.Cost.MonthCostCents)
	}
	if after.QuickMetrics.ChargesThisMonth != before.QuickMetrics.ChargesThisMonth+1 {
		t.Fatalf("chargesThisMonth did not grow by 1")
	}
	// 种子数据里有「今天 17:30」这种固定时刻的流水，新记录按当前时间排序，
	// 位置会随时钟变化，因此只断言它出现在最近流水里。
	foundNew := false
	for _, record := range after.RecentRecords {
		if record.Title == "充电 · 测试超充站" {
			foundNew = true
			break
		}
	}
	if !foundNew {
		t.Fatalf("new record %q should show up in recent records: %+v", "充电 · 测试超充站", after.RecentRecords)
	}

	bills, err := st.BillsOverview(ctx, currentMonthStart(time.Now()))
	if err != nil {
		t.Fatalf("BillsOverview: %v", err)
	}
	if bills.Summary.RecordCount < 1 {
		t.Fatalf("bills record count should include the new record")
	}
	page, err := st.ListRecords(ctx, store.RecordListQuery{Page: 1, Size: 1})
	if err != nil {
		t.Fatalf("ListRecords: %v", err)
	}
	if page.Total != 137 {
		t.Fatalf("records total = %d, want 137 (136 seeded + 1 created)", page.Total)
	}
}

func TestUpdatePreferences(t *testing.T) {
	st := newTestStore(t)
	ctx := context.Background()

	falseValue := false
	updated, err := st.UpdatePreferences(ctx, model.PreferencesPatch{HighPriceAlert: &falseValue})
	if err != nil {
		t.Fatalf("UpdatePreferences: %v", err)
	}
	if updated.HighPriceAlert || !updated.AutoValleyRecognition || !updated.OcrAutoClassify {
		t.Fatalf("only highPriceAlert should change: %+v", updated)
	}
	profile, err := st.ProfileOverview(ctx)
	if err != nil {
		t.Fatalf("ProfileOverview: %v", err)
	}
	if profile.Preferences.HighPriceAlert {
		t.Fatalf("profile should reflect updated preference")
	}

	trueValue := true
	restored, err := st.UpdatePreferences(ctx, model.PreferencesPatch{HighPriceAlert: &trueValue})
	if err != nil {
		t.Fatalf("UpdatePreferences restore: %v", err)
	}
	if !restored.HighPriceAlert {
		t.Fatalf("preference should be restored")
	}
}

func TestListRecordsPaginationAndFilters(t *testing.T) {
	st := newTestStore(t)
	ctx := context.Background()

	first, err := st.ListRecords(ctx, store.RecordListQuery{Page: 1, Size: 5})
	if err != nil {
		t.Fatalf("ListRecords: %v", err)
	}
	if first.Total != 136 || len(first.Items) != 5 {
		t.Fatalf("unexpected first page: total=%d items=%d", first.Total, len(first.Items))
	}
	second, err := st.ListRecords(ctx, store.RecordListQuery{Page: 2, Size: 5})
	if err != nil {
		t.Fatalf("ListRecords page 2: %v", err)
	}
	if second.Items[0].ID == first.Items[0].ID {
		t.Fatalf("page 2 should not repeat page 1 items")
	}
	last, err := st.ListRecords(ctx, store.RecordListQuery{Page: 28, Size: 5})
	if err != nil {
		t.Fatalf("ListRecords last page: %v", err)
	}
	if len(last.Items) != 1 {
		t.Fatalf("last page should hold 1 item, got %d", len(last.Items))
	}

	charges, err := st.ListRecords(ctx, store.RecordListQuery{Page: 1, Size: 100, Category: "charge"})
	if err != nil {
		t.Fatalf("ListRecords category filter: %v", err)
	}
	if charges.Total == 0 {
		t.Fatalf("expected some charge records")
	}
	for _, item := range charges.Items {
		if item.Category != "charge" {
			t.Fatalf("category filter leaked: %+v", item)
		}
	}

	emptyMonth := time.Date(2024, 1, 1, 0, 0, 0, 0, time.Local)
	empty, err := st.ListRecords(ctx, store.RecordListQuery{Page: 1, Size: 20, Month: &emptyMonth})
	if err != nil {
		t.Fatalf("ListRecords empty month: %v", err)
	}
	if empty.Total != 0 || len(empty.Items) != 0 {
		t.Fatalf("empty month should have no records: %+v", empty)
	}
}
