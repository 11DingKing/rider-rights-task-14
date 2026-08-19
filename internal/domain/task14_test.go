package domain

import "testing"

func TestBatchWindowRejectsBlankStationID(t *testing.T) {
	if _, err := NormalizeBatchWindow("   ", 20); err == nil {
		t.Fatal("blank service station id was accepted")
	}
	got, err := NormalizeBatchWindow("  zhujiahu  ", 20)
	if err != nil || got != "zhujiahu" {
		t.Fatalf("valid station id was not normalized: got=%q err=%v", got, err)
	}
}
