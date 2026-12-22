package service

import (
	"encoding/json"
	"fmt"
	"testing"

	"electik.local/returns/internal/domain"
)

const testAsOf = "2026-09-30T23:59:59+03:00"

func period(t *testing.T, from, to string) Filter {
	t.Helper()
	filter, err := NewFilter(from, to, "", "")
	if err != nil {
		t.Fatalf("период %s..%s: %v", from, to, err)
	}
	return filter
}

func textPtr(value string) *string { return &value }

func showShare(value *float64) string {
	if value == nil {
		return "missing"
	}
	return fmt.Sprintf("%.1f", *value)
}

func line(id, returnID, supplierID string, quantity int, unitMinor int64, receivedAt string) domain.ReturnLine {
	return domain.ReturnLine{
		ID:                  id,
		ReturnID:            returnID,
		SupplierID:          supplierID,
		Product:             "Товар " + id,
		Quantity:            quantity,
		UnitBookCostMinor:   unitMinor,
		WarehouseReceivedAt: receivedAt,
		Quality:             "good",
		Posted:              true,
	}
}

func stock(lineID, occurredAt string, quantity int, valueMinor int64) domain.StockMovement {
	return domain.StockMovement{
		ID:              "SM-" + lineID,
		ReturnLineID:    lineID,
		QuantityDelta:   quantity,
		ValueDeltaMinor: valueMinor,
		OccurredAt:      occurredAt,
		RecordedAt:      occurredAt,
	}
}

func sampleDataset() domain.Dataset {
	return domain.Dataset{
		Manifest: domain.Manifest{
			Version:  "test-1.0.0",
			AsOf:     testAsOf,
			Timezone: "Europe/Moscow",
			Currency: "RUB",
			From:     "2026-09-01",
			To:       "2026-09-30",
		},
		Suppliers: []domain.Supplier{
			{ID: "SUP-A", Name: "Альфа Электроникс"},
			{ID: "SUP-B", Name: "Бета Дистрибуция"},
		},
		Returns: []domain.ReturnLine{
			line("L1", "RL-1", "SUP-A", 10, 10000, "2026-09-01T10:00:00+03:00"),
			line("L2", "RL-2", "SUP-A", 5, 20000, "2026-08-10T10:00:00+03:00"),
			line("L3", "RL-3", "SUP-B", 4, 30000, "2026-09-05T09:00:00+03:00"),
			line("L4", "RL-4", "SUP-B", 6, 15000, "2026-09-06T09:00:00+03:00"),
			line("L5", "RL-5", "SUP-B", 2, 50000, "2026-09-20T09:00:00+03:00"),
			line("L6", "RL-6", "SUP-A", 3, 1000, "2026-07-01T09:00:00+03:00"),
			line("L7", "RL-7", "SUP-A", 1, 40000, "2026-09-03T09:00:00+03:00"),
		},
		SupplierReturns: []domain.SupplierReturn{
			{ID: "SR-2", SupplierID: "SUP-A", DispatchedAt: "2026-08-15T12:00:00+03:00", Posted: true, Lines: []domain.Allocation{{ID: "A2", ReturnLineID: "L2", Quantity: 5}}},
			{ID: "SR-3", SupplierID: "SUP-B", DispatchedAt: "2026-09-10T12:00:00+03:00", Posted: true, Lines: []domain.Allocation{{ID: "A3", ReturnLineID: "L3", Quantity: 4}}},
			{ID: "SR-4", SupplierID: "SUP-B", DispatchedAt: "2026-09-10T12:00:00+03:00", Posted: true, Lines: []domain.Allocation{{ID: "A4", ReturnLineID: "L4", Quantity: 3}}},
			{ID: "SR-5", SupplierID: "SUP-B", DispatchedAt: "2026-09-25T12:00:00+03:00", Posted: true, Lines: []domain.Allocation{{ID: "A5", ReturnLineID: "L5", Quantity: 2}}},
			{ID: "SR-7", SupplierID: "SUP-A", DispatchedAt: "2026-09-04T12:00:00+03:00", Posted: true, Lines: []domain.Allocation{{ID: "A7", ReturnLineID: "L7", Quantity: 1}}},
		},
		Events: []domain.Event{
			{ID: "EV-2", AllocationID: "A2", Type: "accepted", OccurredAt: "2026-08-20T12:00:00+03:00", RecordedAt: "2026-08-20T12:00:00+03:00", Quantity: 5},
			{ID: "EV-3", AllocationID: "A3", Type: "rejected", OccurredAt: "2026-09-12T12:00:00+03:00", RecordedAt: "2026-09-12T12:00:00+03:00", Quantity: 4, Reason: textPtr("deadline")},
			{ID: "EV-4", AllocationID: "A4", Type: "accepted", OccurredAt: "2026-09-12T12:00:00+03:00", RecordedAt: "2026-09-12T12:00:00+03:00", Quantity: 3},
			{ID: "EV-7", AllocationID: "A7", Type: "rejected", OccurredAt: "2026-09-06T12:00:00+03:00", RecordedAt: "2026-09-06T12:00:00+03:00", Quantity: 1, Reason: textPtr("packaging")},
			{ID: "EV-8", AllocationID: "A7", Type: "reversal", OccurredAt: "2026-09-07T12:00:00+03:00", RecordedAt: "2026-09-07T12:00:00+03:00", Quantity: 1, ReversesEventID: textPtr("EV-7")},
		},
		StockMovements: []domain.StockMovement{
			stock("L1", "2026-09-01T10:00:00+03:00", 10, 100000),
			stock("L2", "2026-08-10T10:00:00+03:00", 5, 100000),
			stock("L3", "2026-09-05T09:00:00+03:00", 4, 120000),
			stock("L4", "2026-09-06T09:00:00+03:00", 6, 90000),
			stock("L6", "2026-07-01T09:00:00+03:00", 3, 3000),
			stock("L7", "2026-09-03T09:00:00+03:00", 1, 40000),
		},
	}
}

func TestPriorityDecidedCasesAreExcludedFromList(t *testing.T) {
	report := NewPriority(DatasetSource(sampleDataset())).Report(period(t, "2026-09-01", "2026-09-30"))
	if report.Capital.Lines != 6 {
		t.Fatalf("складской срез: получено %d позиций, ожидалось 6", report.Capital.Lines)
	}
	if len(report.Cases) != 3 {
		t.Fatalf("приоритетных случаев: получено %d, ожидалось 3 (L1, L7, L6)", len(report.Cases))
	}
	got := map[string]bool{}
	for _, item := range report.Cases {
		got[item.ID] = true
		switch item.Status {
		case "accepted", "rejected", "partial":
			t.Fatalf("позиция %s со статусом %s попала в приоритетный список", item.ID, item.Status)
		}
	}
	for _, id := range []string{"L2", "L3", "L4"} {
		if got[id] {
			t.Fatalf("решённая позиция %s не должна попадать в cases", id)
		}
	}
	for _, id := range []string{"L1", "L6", "L7"} {
		if !got[id] {
			t.Fatalf("в приоритетном списке нет ожидаемой позиции %s", id)
		}
	}
}

func TestPriorityCasesSortedByAmountDescending(t *testing.T) {
	report := NewPriority(DatasetSource(sampleDataset())).Report(period(t, "2026-09-01", "2026-09-30"))
	want := []string{"L1", "L7", "L6"}
	for index, id := range want {
		if report.Cases[index].ID != id {
			t.Fatalf("случай %d: получено %s, ожидалось %s", index, report.Cases[index].ID, id)
		}
	}
	for index := 1; index < len(report.Cases); index++ {
		if report.Cases[index-1].AmountMinor < report.Cases[index].AmountMinor {
			t.Fatalf("случаи не отсортированы по сумме по убыванию: %d < %d", report.Cases[index-1].AmountMinor, report.Cases[index].AmountMinor)
		}
	}
}

func TestPriorityEmptyDatasetDoesNotPanic(t *testing.T) {
	dataset := domain.Dataset{
		Manifest: domain.Manifest{
			Version:  "empty",
			AsOf:     testAsOf,
			Timezone: "Europe/Moscow",
			Currency: "RUB",
			From:     "2026-09-01",
			To:       "2026-09-30",
		},
	}
	report := NewPriority(DatasetSource(dataset)).Report(period(t, "2026-09-01", "2026-09-30"))
	if report.Cases == nil || len(report.Cases) != 0 {
		t.Fatalf("пустой набор: cases должен быть пустым массивом, получено %d", len(report.Cases))
	}
	if len(report.Capital.Buckets) != 4 {
		t.Fatalf("пустой набор: ожидалось 4 возрастных корзины, получено %d", len(report.Capital.Buckets))
	}
	if report.Decisions.Received != 0 || report.Decisions.Decided != 0 || report.Decisions.Within48 != 0 {
		t.Fatalf("пустой набор: метрика решений не нулевая: %+v", report.Decisions)
	}
	if report.Decisions.Share != nil {
		t.Fatalf("пустой набор: доля решений должна быть missing, получено %s", showShare(report.Decisions.Share))
	}
	if report.Rejections.Dispatched != 0 || report.Rejections.Received != 0 || report.Rejections.Rejected != 0 {
		t.Fatalf("пустой набор: метрика отказов не нулевая: %+v", report.Rejections)
	}
	if report.Rejections.ShareOfDispatched != nil || report.Rejections.ShareOfReceived != nil {
		t.Fatalf("пустой набор: доли отказов должны быть missing, получено %s и %s", showShare(report.Rejections.ShareOfDispatched), showShare(report.Rejections.ShareOfReceived))
	}
	if report.Capital.Lines != 0 || report.Capital.Quantity != 0 || report.Capital.ValueMinor != 0 || report.Capital.Over30Lines != 0 {
		t.Fatalf("пустой набор: капитал не нулевой: %+v", report.Capital)
	}
}

func TestPriorityPeriodWithoutDataKeepsStockSlice(t *testing.T) {
	report := NewPriority(DatasetSource(sampleDataset())).Report(period(t, "2026-03-01", "2026-03-31"))
	if report.Decisions.Received != 0 || report.Rejections.Dispatched != 0 || report.Rejections.Rejected != 0 {
		t.Fatalf("пустой период: события периода должны быть нулевыми, получено %+v / %+v", report.Decisions, report.Rejections)
	}
	if report.Decisions.Share != nil {
		t.Fatalf("пустой период: доля решений должна быть missing, получено %s", showShare(report.Decisions.Share))
	}
	if report.Rejections.ShareOfDispatched != nil || report.Rejections.ShareOfReceived != nil {
		t.Fatalf("пустой период: доли отказов должны быть missing, получено %s и %s", showShare(report.Rejections.ShareOfDispatched), showShare(report.Rejections.ShareOfReceived))
	}
	if len(report.Cases) != 3 {
		t.Fatalf("складской срез не зависит от периода: получено %d случаев, ожидалось 3", len(report.Cases))
	}
	if report.Capital.ValueMinor != 453000 {
		t.Fatalf("складской срез не зависит от периода: стоимость %d, ожидалось 453000", report.Capital.ValueMinor)
	}
}

func TestPriorityDecisionsWithin48Hours(t *testing.T) {
	report := NewPriority(DatasetSource(sampleDataset())).Report(period(t, "2026-09-01", "2026-09-30"))
	decisions := report.Decisions
	if decisions.Received != 5 || decisions.Decided != 4 || decisions.Within48 != 1 {
		t.Fatalf("решения: received=%d decided=%d within48=%d, ожидалось 5/4/1", decisions.Received, decisions.Decided, decisions.Within48)
	}
	if decisions.Share == nil || *decisions.Share != 20 {
		t.Fatalf("доля решений за 48 ч: получено %s, ожидалось 20.0", showShare(decisions.Share))
	}
}

func TestPriorityRejectionsShareUsesDispatchedBase(t *testing.T) {
	report := NewPriority(DatasetSource(sampleDataset())).Report(period(t, "2026-09-01", "2026-09-30"))
	got := report.Rejections
	if got.Rejected != 1 || got.Dispatched != 4 || got.Received != 5 {
		t.Fatalf("отказы: rejected=%d dispatched=%d received=%d, ожидалось 1/4/5", got.Rejected, got.Dispatched, got.Received)
	}
	if got.ShareOfDispatched == nil || *got.ShareOfDispatched != 25 {
		t.Fatalf("доля отказов от отправок: получено %s, ожидалось 25.0", showShare(got.ShareOfDispatched))
	}
	if got.ShareOfReceived == nil || *got.ShareOfReceived != 20 {
		t.Fatalf("доля отказов от возвратов: получено %s, ожидалось 20.0", showShare(got.ShareOfReceived))
	}
	if got.Reasons.Deadline != 1 || got.Reasons.Packaging != 0 || got.Reasons.Policy != 0 || got.Reasons.Other != 0 {
		t.Fatalf("причины отказов: %+v, ожидалось только deadline=1", got.Reasons)
	}
}

func TestPriorityRejectionsWithoutDispatchedIsMissing(t *testing.T) {
	report := NewPriority(DatasetSource(sampleDataset())).Report(period(t, "2026-09-11", "2026-09-13"))
	got := report.Rejections
	if got.Rejected != 1 {
		t.Fatalf("отказы в периоде: получено %d, ожидалось 1", got.Rejected)
	}
	if got.Dispatched != 0 {
		t.Fatalf("отправки в периоде: получено %d, ожидалось 0", got.Dispatched)
	}
	if got.ShareOfDispatched != nil {
		t.Fatalf("при dispatched=0 доля от отправок должна быть missing, получено %s", showShare(got.ShareOfDispatched))
	}
	if got.ShareOfReceived != nil {
		t.Fatalf("при received=0 доля от возвратов должна быть missing, получено %s", showShare(got.ShareOfReceived))
	}
	if report.Decisions.Share != nil {
		t.Fatalf("при received=0 доля решений должна быть missing, получено %s", showShare(report.Decisions.Share))
	}
}

func TestPriorityReversedRejectionIsNotCounted(t *testing.T) {
	report := NewPriority(DatasetSource(sampleDataset())).Report(period(t, "2026-09-01", "2026-09-30"))
	if report.Rejections.Rejected != 1 {
		t.Fatalf("отказов с учётом reversal: получено %d, ожидалось 1", report.Rejections.Rejected)
	}
	if report.Rejections.Reasons.Packaging != 0 {
		t.Fatalf("отменённый отказ packaging учтён: %d, ожидалось 0", report.Rejections.Reasons.Packaging)
	}
	found := false
	for _, item := range report.Cases {
		if item.ID != "L7" {
			continue
		}
		found = true
		if item.Status != "pending" {
			t.Fatalf("L7: статус %s, ожидался pending после отмены отказа", item.Status)
		}
		if item.Reason != "pending" || item.ReasonLabel == "" {
			t.Fatalf("L7: причина %s (%s), ожидалась pending", item.Reason, item.ReasonLabel)
		}
	}
	if !found {
		t.Fatal("L7 должен остаться в приоритетном списке как pending")
	}
}

func TestPriorityAmountsAreNonNegative(t *testing.T) {
	report := NewPriority(DatasetSource(sampleDataset())).Report(period(t, "2026-09-01", "2026-09-30"))
	for _, item := range report.Cases {
		if item.AmountMinor < 0 {
			t.Fatalf("случай %s: сумма %d отрицательная", item.ID, item.AmountMinor)
		}
		if item.Quantity <= 0 {
			t.Fatalf("случай %s: количество %d, ожидалось положительное", item.ID, item.Quantity)
		}
		if item.AgeDays < 0 {
			t.Fatalf("случай %s: возраст %d отрицательный", item.ID, item.AgeDays)
		}
	}
	if report.Capital.ValueMinor < 0 || report.Capital.Over30ValueMinor < 0 {
		t.Fatalf("капитал отрицательный: %+v", report.Capital)
	}
	if report.Capital.Over30ValueMinor > report.Capital.ValueMinor || report.Capital.Over30Lines > report.Capital.Lines {
		t.Fatalf("капитал старше 30 дней больше общего: %+v", report.Capital)
	}
}

func TestPriorityCapitalAgeBuckets(t *testing.T) {
	report := NewPriority(DatasetSource(sampleDataset())).Report(period(t, "2026-09-01", "2026-09-30"))
	want := []struct {
		key   string
		lines int
		value int64
	}{
		{"0-30", 4, 350000},
		{"31-60", 1, 100000},
		{"61-90", 0, 0},
		{"90+", 1, 3000},
	}
	for index, expected := range want {
		bucket := report.Capital.Buckets[index]
		if bucket.Key != expected.key || bucket.Lines != expected.lines || bucket.ValueMinor != expected.value {
			t.Fatalf("корзина %d: получено %s lines=%d value=%d, ожидалось %s lines=%d value=%d", index, bucket.Key, bucket.Lines, bucket.ValueMinor, expected.key, expected.lines, expected.value)
		}
	}
	capital := report.Capital
	if capital.Lines != 6 || capital.ValueMinor != 453000 || capital.Over30Lines != 2 || capital.Over30ValueMinor != 103000 {
		t.Fatalf("капитал: %+v, ожидалось lines=6 value=453000 over30=2/103000", capital)
	}
}

// Фикстура меньше сентябрьского набора, поэтому проверяются инварианты,
// а не абсолютные цифры: сумма частей должна совпадать с итогом.
func TestPriorityCapitalBucketsSumToTotal(t *testing.T) {
	report := NewPriority(DatasetSource(sampleDataset())).Report(period(t, "2026-09-01", "2026-09-30"))
	var lines int
	var value int64
	for _, bucket := range report.Capital.Buckets {
		lines += bucket.Lines
		value += bucket.ValueMinor
	}
	if lines != report.Capital.Lines {
		t.Fatalf("сумма позиций по корзинам %d не совпадает с итогом %d", lines, report.Capital.Lines)
	}
	if value != report.Capital.ValueMinor {
		t.Fatalf("сумма стоимости по корзинам %d не совпадает с итогом %d", value, report.Capital.ValueMinor)
	}
}

func TestPriorityOver30MatchesBuckets(t *testing.T) {
	report := NewPriority(DatasetSource(sampleDataset())).Report(period(t, "2026-09-01", "2026-09-30"))
	var lines int
	var value int64
	for _, bucket := range report.Capital.Buckets {
		if bucket.Key == "0-30" {
			continue
		}
		lines += bucket.Lines
		value += bucket.ValueMinor
	}
	if lines != report.Capital.Over30Lines || value != report.Capital.Over30ValueMinor {
		t.Fatalf("старше 30 дней: по корзинам %d/%d, в итоге %d/%d", lines, value, report.Capital.Over30Lines, report.Capital.Over30ValueMinor)
	}
}

func TestPriorityDecidedLinesStayInCapital(t *testing.T) {
	report := NewPriority(DatasetSource(sampleDataset())).Report(period(t, "2026-09-01", "2026-09-30"))
	var caseValue int64
	for _, item := range report.Cases {
		caseValue += item.AmountMinor
	}
	// L2, L3, L4 решены (100000 + 120000 + 90000) и остаются в складском срезе.
	if diff := report.Capital.ValueMinor - caseValue; diff != 310000 {
		t.Fatalf("капитал за вычетом случаев: получено %d, ожидалось 310000", diff)
	}
	if len(report.Cases)+3 != report.Capital.Lines {
		t.Fatalf("позиций в срезе %d, случаев %d, решённых 3", report.Capital.Lines, len(report.Cases))
	}
	for _, item := range report.Cases {
		if item.Status != "pending" {
			t.Fatalf("случай %s: статус %s, ожидался pending", item.ID, item.Status)
		}
	}
}

func TestPriorityOptionsValidate(t *testing.T) {
	cases := []struct {
		name    string
		options PriorityOptions
		wantErr bool
	}{
		{"пустые значения", PriorityOptions{}, false},
		{"корзина 0-30", PriorityOptions{AgeBucket: "0-30"}, false},
		{"корзина 31-60", PriorityOptions{AgeBucket: "31-60"}, false},
		{"корзина 61-90", PriorityOptions{AgeBucket: "61-90"}, false},
		{"корзина 90+", PriorityOptions{AgeBucket: "90+"}, false},
		{"причина deadline", PriorityOptions{Reason: "deadline"}, false},
		{"причина packaging", PriorityOptions{Reason: "packaging"}, false},
		{"причина policy", PriorityOptions{Reason: "policy"}, false},
		{"причина other", PriorityOptions{Reason: "other"}, false},
		{"корзина и причина", PriorityOptions{AgeBucket: "61-90", Reason: "policy"}, false},
		{"корзина 30-60", PriorityOptions{AgeBucket: "30-60"}, true},
		{"корзина с коротким тире", PriorityOptions{AgeBucket: "0–30"}, true},
		{"причина в верхнем регистре", PriorityOptions{Reason: "DEADLINE"}, true},
		{"неизвестная причина", PriorityOptions{Reason: "unknown"}, true},
		{"обе опции некорректны", PriorityOptions{AgeBucket: "0-31", Reason: "unknown"}, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := tc.options.Validate()
			if tc.wantErr && err == nil {
				t.Fatalf("опции %+v: ожидалась ошибка, получено nil", tc.options)
			}
			if !tc.wantErr && err != nil {
				t.Fatalf("опции %+v: неожиданная ошибка: %v", tc.options, err)
			}
		})
	}
}

func TestPriorityDefaultOptionsUnchanged(t *testing.T) {
	priority := NewPriority(DatasetSource(sampleDataset()))
	filter := period(t, "2026-09-01", "2026-09-30")
	plain, err := json.Marshal(priority.Report(filter))
	if err != nil {
		t.Fatalf("сериализация Report: %v", err)
	}
	withDefaults, err := json.Marshal(priority.ReportWithOptions(filter, PriorityOptions{}))
	if err != nil {
		t.Fatalf("сериализация ReportWithOptions: %v", err)
	}
	if string(plain) != string(withDefaults) {
		t.Fatalf("пустые опции изменили отчёт: Report: %s; ReportWithOptions: %s", plain, withDefaults)
	}
}

func TestPriorityAgeBucketFilter(t *testing.T) {
	priority := NewPriority(DatasetSource(sampleDataset()))
	filter := period(t, "2026-09-01", "2026-09-30")
	baseline := priority.Report(filter)
	buckets := []struct {
		name    string
		key     string
		index   int
		ageOK   func(int) bool
		ageNote string
	}{
		{"корзина 0-30", "0-30", 0, func(age int) bool { return age <= 30 }, "возраст больше 30 дней"},
		{"корзина 90+", "90+", 3, func(age int) bool { return age > 90 }, "возраст не больше 90 дней"},
	}
	for _, bucket := range buckets {
		t.Run(bucket.name, func(t *testing.T) {
			report := priority.ReportWithOptions(filter, PriorityOptions{AgeBucket: bucket.key})
			if report.AgeBucket != bucket.key {
				t.Fatalf("фильтр возраста в отчёте: получено %q, ожидалось %q", report.AgeBucket, bucket.key)
			}
			if report.Reason != "" {
				t.Fatalf("фильтр причины должен остаться пустым, получено %q", report.Reason)
			}
			lines := 0
			for index, item := range report.Capital.Buckets {
				lines += item.Lines
				if index != bucket.index && item.Lines != 0 {
					t.Fatalf("корзина %s должна быть пустой, получено %d позиций", item.Key, item.Lines)
				}
			}
			if lines != report.Capital.Lines {
				t.Fatalf("сумма позиций по корзинам %d не совпадает с итогом %d", lines, report.Capital.Lines)
			}
			if report.Capital.Buckets[bucket.index].Lines != baseline.Capital.Buckets[bucket.index].Lines {
				t.Fatalf("корзина %s: %d позиций, без фильтра %d", bucket.key, report.Capital.Buckets[bucket.index].Lines, baseline.Capital.Buckets[bucket.index].Lines)
			}
			for _, item := range report.Cases {
				if !bucket.ageOK(item.AgeDays) {
					t.Fatalf("случай %s: %s (%d)", item.ID, bucket.ageNote, item.AgeDays)
				}
			}
			if len(report.Cases) > len(baseline.Cases) {
				t.Fatalf("фильтр увеличил список случаев: %d против %d без фильтра", len(report.Cases), len(baseline.Cases))
			}
		})
	}
}

func multiReasonDataset() domain.Dataset {
	return domain.Dataset{
		Manifest: domain.Manifest{
			Version:  "test-reasons",
			AsOf:     testAsOf,
			Timezone: "Europe/Moscow",
			Currency: "RUB",
			From:     "2026-09-01",
			To:       "2026-09-30",
		},
		Suppliers: []domain.Supplier{
			{ID: "SUP-A", Name: "Альфа Электроникс"},
			{ID: "SUP-B", Name: "Бета Дистрибуция"},
		},
		Returns: []domain.ReturnLine{
			line("R1", "RR-1", "SUP-A", 5, 10000, "2026-09-01T10:00:00+03:00"),
			line("R2", "RR-2", "SUP-A", 5, 10000, "2026-08-15T10:00:00+03:00"),
			line("R3", "RR-3", "SUP-B", 5, 10000, "2026-09-02T10:00:00+03:00"),
			line("R4", "RR-4", "SUP-B", 5, 10000, "2026-09-03T10:00:00+03:00"),
		},
		SupplierReturns: []domain.SupplierReturn{
			{ID: "SR-1", SupplierID: "SUP-A", DispatchedAt: "2026-09-05T12:00:00+03:00", Posted: true, Lines: []domain.Allocation{{ID: "AR1", ReturnLineID: "R1", Quantity: 5}}},
			{ID: "SR-2", SupplierID: "SUP-A", DispatchedAt: "2026-09-05T12:00:00+03:00", Posted: true, Lines: []domain.Allocation{{ID: "AR2", ReturnLineID: "R2", Quantity: 5}}},
			{ID: "SR-3", SupplierID: "SUP-B", DispatchedAt: "2026-09-06T12:00:00+03:00", Posted: true, Lines: []domain.Allocation{{ID: "AR3", ReturnLineID: "R3", Quantity: 5}}},
			{ID: "SR-4", SupplierID: "SUP-B", DispatchedAt: "2026-09-07T12:00:00+03:00", Posted: true, Lines: []domain.Allocation{{ID: "AR4", ReturnLineID: "R4", Quantity: 5}}},
		},
		Events: []domain.Event{
			{ID: "EV-R1", AllocationID: "AR1", Type: "rejected", OccurredAt: "2026-09-10T12:00:00+03:00", RecordedAt: "2026-09-10T12:00:00+03:00", Quantity: 5, Reason: textPtr("deadline")},
			{ID: "EV-R2", AllocationID: "AR2", Type: "rejected", OccurredAt: "2026-09-11T12:00:00+03:00", RecordedAt: "2026-09-11T12:00:00+03:00", Quantity: 5, Reason: textPtr("packaging")},
			{ID: "EV-R3", AllocationID: "AR3", Type: "rejected", OccurredAt: "2026-09-12T12:00:00+03:00", RecordedAt: "2026-09-12T12:00:00+03:00", Quantity: 5, Reason: textPtr("policy")},
			{ID: "EV-R4", AllocationID: "AR4", Type: "rejected", OccurredAt: "2026-09-13T12:00:00+03:00", RecordedAt: "2026-09-13T12:00:00+03:00", Quantity: 5},
		},
		StockMovements: []domain.StockMovement{
			stock("R1", "2026-09-01T10:00:00+03:00", 5, 50000),
			stock("R2", "2026-08-15T10:00:00+03:00", 5, 50000),
			stock("R3", "2026-09-02T10:00:00+03:00", 5, 50000),
			stock("R4", "2026-09-03T10:00:00+03:00", 5, 50000),
		},
	}
}

func TestPriorityReasonFilter(t *testing.T) {
	priority := NewPriority(DatasetSource(sampleDataset()))
	filter := period(t, "2026-09-01", "2026-09-30")
	baseline := priority.Report(filter)
	report := priority.ReportWithOptions(filter, PriorityOptions{Reason: "deadline"})
	if report.Reason != "deadline" || report.AgeBucket != "" {
		t.Fatalf("эхо фильтра: age_bucket=%q reason=%q, ожидалось пустая корзина и deadline", report.AgeBucket, report.Reason)
	}
	reasons := report.Rejections.Reasons
	if reasons.Deadline != 1 || reasons.Packaging != 0 || reasons.Policy != 0 || reasons.Other != 0 {
		t.Fatalf("причины отказов при фильтре deadline: %+v, ожидалось только deadline=1", reasons)
	}
	if report.Rejections.Rejected != reasons.Deadline {
		t.Fatalf("при фильтре по причине отказов %d, deadline %d: значения должны совпадать", report.Rejections.Rejected, reasons.Deadline)
	}
	if reasons.Deadline != baseline.Rejections.Reasons.Deadline {
		t.Fatalf("deadline при фильтре %d, без фильтра %d", reasons.Deadline, baseline.Rejections.Reasons.Deadline)
	}
	total := baseline.Rejections.Reasons.Deadline + baseline.Rejections.Reasons.Packaging + baseline.Rejections.Reasons.Policy + baseline.Rejections.Reasons.Other
	if baseline.Rejections.Rejected != total {
		t.Fatalf("без фильтра отказов %d, сумма причин %d", baseline.Rejections.Rejected, total)
	}
	if report.Rejections.Received != 1 {
		t.Fatalf("при фильтре deadline поступивших возвратов %d, ожидалось 1 (L3)", report.Rejections.Received)
	}
	if len(report.Cases) != 0 {
		t.Fatalf("при фильтре deadline случаев %d, ожидалось 0: единственная отобранная позиция решена отказом", len(report.Cases))
	}

	t.Run("несколько причин", func(t *testing.T) {
		other := NewPriority(DatasetSource(multiReasonDataset()))
		plain := other.Report(filter)
		if plain.Rejections.Rejected != 4 {
			t.Fatalf("без фильтра отказов %d, ожидалось 4", plain.Rejections.Rejected)
		}
		if plain.Rejections.Reasons.Deadline != 1 || plain.Rejections.Reasons.Packaging != 1 || plain.Rejections.Reasons.Policy != 1 || plain.Rejections.Reasons.Other != 1 {
			t.Fatalf("без фильтра причины: %+v, ожидалось по одной каждого вида", plain.Rejections.Reasons)
		}
		checks := []struct {
			reason string
			want   ReasonCounts
		}{
			{"deadline", ReasonCounts{Deadline: 1}},
			{"packaging", ReasonCounts{Packaging: 1}},
			{"policy", ReasonCounts{Policy: 1}},
			{"other", ReasonCounts{Other: 1}},
		}
		for _, check := range checks {
			filtered := other.ReportWithOptions(filter, PriorityOptions{Reason: check.reason})
			if filtered.Rejections.Reasons != check.want {
				t.Fatalf("причина %s: %+v, ожидалось %+v", check.reason, filtered.Rejections.Reasons, check.want)
			}
			if filtered.Rejections.Rejected != 1 {
				t.Fatalf("причина %s: отказов %d, ожидалось 1", check.reason, filtered.Rejections.Rejected)
			}
		}
	})

	t.Run("вместе с корзиной", func(t *testing.T) {
		combined := priority.ReportWithOptions(filter, PriorityOptions{AgeBucket: "0-30", Reason: "deadline"})
		if combined.AgeBucket != "0-30" || combined.Reason != "deadline" {
			t.Fatalf("эхо фильтра: age_bucket=%q reason=%q", combined.AgeBucket, combined.Reason)
		}
		if combined.Capital.Lines != 1 || combined.Rejections.Rejected != 1 {
			t.Fatalf("пересечение фильтров: капитал %d позиций, отказов %d, ожидалось 1 и 1 (L3)", combined.Capital.Lines, combined.Rejections.Rejected)
		}
	})
}

