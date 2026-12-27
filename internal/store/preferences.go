package store

import (
	"context"
	"fmt"

	"github.com/huangbh1024/deepal-log-api/internal/model"
)

// UpdatePreferences 实现 PATCH /api/profile/preferences：
// 只更新传入的开关（nil 表示保持不变），返回更新后的最新偏好。
func (s *Store) UpdatePreferences(ctx context.Context, patch model.PreferencesPatch) (model.ProfilePreferences, error) {
	vehicle, err := s.activeVehicle(ctx)
	if err != nil {
		return model.ProfilePreferences{}, err
	}

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return model.ProfilePreferences{}, fmt.Errorf("开启偏好更新事务: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	if _, err := tx.ExecContext(ctx,
		`INSERT IGNORE INTO preferences (vehicle_id) VALUES (?)`, vehicle.ID); err != nil {
		return model.ProfilePreferences{}, fmt.Errorf("初始化偏好表: %w", err)
	}

	var autoValley, highPrice, ocrClassify any
	if patch.AutoValleyRecognition != nil {
		autoValley = *patch.AutoValleyRecognition
	}
	if patch.HighPriceAlert != nil {
		highPrice = *patch.HighPriceAlert
	}
	if patch.OcrAutoClassify != nil {
		ocrClassify = *patch.OcrAutoClassify
	}
	if _, err := tx.ExecContext(ctx, `
UPDATE preferences SET
  auto_valley_recognition = COALESCE(?, auto_valley_recognition),
  high_price_alert        = COALESCE(?, high_price_alert),
  ocr_auto_classify       = COALESCE(?, ocr_auto_classify)
WHERE vehicle_id = ?`, autoValley, highPrice, ocrClassify, vehicle.ID); err != nil {
		return model.ProfilePreferences{}, fmt.Errorf("更新偏好开关: %w", err)
	}

	var prefs model.ProfilePreferences
	if err := tx.QueryRowContext(ctx, `
SELECT auto_valley_recognition, high_price_alert, ocr_auto_classify
FROM preferences WHERE vehicle_id = ?`, vehicle.ID).
		Scan(&prefs.AutoValleyRecognition, &prefs.HighPriceAlert, &prefs.OcrAutoClassify); err != nil {
		return model.ProfilePreferences{}, fmt.Errorf("读取更新后的偏好: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return model.ProfilePreferences{}, fmt.Errorf("提交偏好更新: %w", err)
	}
	return prefs, nil
}
