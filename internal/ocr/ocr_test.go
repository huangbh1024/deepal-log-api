package ocr

import (
	"context"
	"testing"
)

func TestDemoRecognizerIsDeterministic(t *testing.T) {
	recognizer := DemoRecognizer{}
	image := append([]byte{0x89, 'P', 'N', 'G', 0x0D, 0x0A, 0x1A, 0x0A}, []byte("receipt-bytes")...)

	first, err := recognizer.Recognize(context.Background(), "receipt.png", image)
	if err != nil {
		t.Fatalf("Recognize() error = %v", err)
	}
	second, err := recognizer.Recognize(context.Background(), "receipt.png", image)
	if err != nil {
		t.Fatalf("Recognize() error = %v", err)
	}
	if first != second {
		t.Fatalf("same image should produce same receipt: %+v vs %+v", first, second)
	}
	if first.ConfidencePercent <= 0 || first.ConfidencePercent > 100 {
		t.Fatalf("confidence out of range: %d", first.ConfidencePercent)
	}
}

func TestSamplesMatchClientMock(t *testing.T) {
	if len(Samples) != 3 {
		t.Fatalf("want 3 sample receipts, got %d", len(Samples))
	}
	if Samples[0].Title != "已识别 · 极氪超充订单截图" || Samples[0].CostText != "68.40" {
		t.Fatalf("unexpected first sample: %+v", Samples[0])
	}
}
