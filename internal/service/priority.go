package service

import (
	"fmt"
	"math"
	"sort"
	"time"

	"electik.local/returns/internal/domain"
)

type DecisionsMetric struct {
	Received int      `json:"received"`
	Decided  int      `json:"decided"`
	Within48 int      `json:"within_48"`
	Share    *float64 `json:"share"`
	Note     string   `json:"note"`
}

type ReasonCounts struct {
	Deadline  int `json:"deadline"`
	Packaging int `json:"packaging"`
	Policy    int `json:"policy"`
	Other     int `json:"other"`
}

type RejectionsMetric struct {
	Dispatched        int          `json:"dispatched"`
	Received          int          `json:"received"`
	Rejected          int          `json:"rejected"`
	ShareOfDispatched *float64     `json:"share_of_dispatched"`
	ShareOfReceived   *float64     `json:"share_of_received"`
	Reasons           ReasonCounts `json:"reasons"`
}

type AgeBucket struct {
	Key        string `json:"key"`
	Label      string `json:"label"`
	Lines      int    `json:"lines"`
	Quantity   int    `json:"quantity"`
	ValueMinor int64  `json:"value_minor"`
}

type CapitalMetric struct {
	Lines            int         `json:"lines"`
	Quantity         int         `json:"quantity"`
	ValueMinor       int64       `json:"value_minor"`
	Over30Lines      int         `json:"over_30_lines"`
	Over30ValueMinor int64       `json:"over_30_value_minor"`
	Buckets          []AgeBucket `json:"buckets"`
}

type PriorityCase struct {
	ID           string `json:"id"`
	ReturnID     string `json:"return_id"`
	Product      string `json:"product"`
	SupplierID   string `json:"supplier_id"`
	SupplierName string `json:"supplier_name"`
	Quantity     int    `json:"quantity"`
	AmountMinor  int64  `json:"amount_minor"`
	AgeDays      int    `json:"age_days"`
	Status       string `json:"status"`
	Reason       string `json:"reason"`
	ReasonLabel  string `json:"reason_label"`
	NextAction   string `json:"next_action"`
}

type PriorityReport struct {
	From       string           `json:"from"`
	To         string           `json:"to"`
	SupplierID string           `json:"supplier_id"`
	AgeBucket  string           `json:"age_bucket,omitempty"`
	Reason     string           `json:"reason,omitempty"`
	AsOf       string           `json:"as_of"`
	Decisions  DecisionsMetric  `json:"decisions"`
	Rejections RejectionsMetric `json:"rejections"`
	Capital    CapitalMetric    `json:"capital"`
	Cases      []PriorityCase   `json:"cases"`
}

type Priority struct{ source Source }

func NewPriority(source Source) *Priority { return &Priority{source} }

func share(part, total int) *float64 {
	if total == 0 {
		return nil
	}
	value := math.Round(float64(part)/float64(total)*1000) / 10
	return &value
}

type PriorityOptions struct {
	AgeBucket string
	Reason    string
}

func (o PriorityOptions) Validate() error {
	switch o.AgeBucket {
	case "", "0-30", "31-60", "61-90", "90+":
	default:
		return fmt.Errorf("некорректный фильтр возраста: допустимы 0-30, 31-60, 61-90, 90+")
	}
	switch o.Reason {
	case "", "deadline", "packaging", "policy", "other":
	default:
		return fmt.Errorf("некорректный фильтр причины: допустимы deadline, packaging, policy, other")
	}
	return nil
}

func (p *Priority) Report(filter Filter) PriorityReport {
	return p.ReportWithOptions(filter, PriorityOptions{})
}

func (p *Priority) ReportWithOptions(filter Filter, options PriorityOptions) PriorityReport {
	data := p.source.Snapshot()
	cutoff, _ := time.Parse(time.RFC3339, data.Manifest.AsOf)
	names := make(map[string]string, len(data.Suppliers))
	for _, supplier := range data.Suppliers {
		names[supplier.ID] = supplier.Name
	}
	lines := make(map[string]domain.ReturnLine, len(data.Returns))
	ageByLine := make(map[string]int, len(data.Returns))
	for _, line := range data.Returns {
		lines[line.ID] = line
		received, err := time.Parse(time.RFC3339, line.WarehouseReceivedAt)
		if err != nil {
			continue
		}
		age := int(cutoff.Sub(received).Hours() / 24)
		if age < 0 {
			age = 0
		}
		ageByLine[line.ID] = age
	}
	allocations := make(map[string]string)
	decisionAt := make(map[string]time.Time)
	for _, shipment := range data.SupplierReturns {
		if !shipment.Posted || !domain.KnownAt(shipment.DispatchedAt, shipment.DispatchedAt, cutoff) {
			continue
		}
		dispatched, err := time.Parse(time.RFC3339, shipment.DispatchedAt)
		if err != nil {
			continue
		}
		for _, allocation := range shipment.Lines {
			allocations[allocation.ID] = allocation.ReturnLineID
			previous, exists := decisionAt[allocation.ReturnLineID]
			if !exists || dispatched.Before(previous) {
				decisionAt[allocation.ReturnLineID] = dispatched
			}
		}
	}
	events := domain.VisibleEvents(data.Events, cutoff)
	for _, event := range events {
		lineID, ok := allocations[event.AllocationID]
		if !ok {
			continue
		}
		occurred, err := time.Parse(time.RFC3339, event.OccurredAt)
		if err != nil {
			continue
		}
		if event.Type == "accepted" || event.Type == "rejected" {
			previous, exists := decisionAt[lineID]
			if !exists || occurred.Before(previous) {
				decisionAt[lineID] = occurred
			}
		}
	}

	reasonLines := make(map[string]bool)
	if options.Reason != "" {
		for _, event := range events {
			if event.Type != "rejected" || eventReason(event) != options.Reason {
				continue
			}
			lineID, ok := allocations[event.AllocationID]
			if !ok {
				continue
			}
			line, ok := lines[lineID]
			if !ok || !filter.Includes(event.OccurredAt, line.SupplierID) {
				continue
			}
			reasonLines[lineID] = true
		}
	}
	included := func(lineID string) bool {
		if options.Reason != "" && !reasonLines[lineID] {
			return false
		}
		if options.AgeBucket != "" {
			age, ok := ageByLine[lineID]
			if !ok || ageBucketKey(age) != options.AgeBucket {
				return false
			}
		}
		return true
	}

	report := PriorityReport{
		From:       filter.From.Format(time.DateOnly),
		To:         filter.Until.AddDate(0, 0, -1).Format(time.DateOnly),
		SupplierID: filter.SupplierID,
		AgeBucket:  options.AgeBucket,
		Reason:     options.Reason,
		AsOf:       data.Manifest.AsOf,
		Capital: CapitalMetric{Buckets: []AgeBucket{
			{Key: "0-30", Label: "0–30 дней"},
			{Key: "31-60", Label: "31–60 дней"},
			{Key: "61-90", Label: "61–90 дней"},
			{Key: "90+", Label: "Более 90 дней"},
		}},
		Cases: []PriorityCase{},
	}

	rows := NewRegister(p.source).rows()
	receivedLines, decided, within48 := 0, 0, 0
	receivedReturns := make(map[string]bool)
	for _, row := range rows {
		if !filter.Includes(row.WarehouseReceivedAt, row.SupplierID) || !included(row.ID) {
			continue
		}
		receivedLines++
		receivedReturns[row.ReturnID] = true
		decision, ok := decisionAt[row.ID]
		if !ok {
			continue
		}
		decided++
		received, err := time.Parse(time.RFC3339, row.WarehouseReceivedAt)
		if err == nil && decision.Sub(received) <= 48*time.Hour {
			within48++
		}
	}
	report.Decisions = DecisionsMetric{
		Received: receivedLines,
		Decided:  decided,
		Within48: within48,
		Share:    share(within48, receivedLines),
		Note:     "Решение – первая отправка поставщику или событие принятия/отказа. Нужны даты поступления и событий; позиции без решения считаются нерешёнными за 48 ч.",
	}

	reasons := ReasonCounts{}
	rejected := 0
	for _, event := range events {
		if event.Type != "rejected" {
			continue
		}
		lineID, ok := allocations[event.AllocationID]
		if !ok {
			continue
		}
		line, ok := lines[lineID]
		if !ok || !filter.Includes(event.OccurredAt, line.SupplierID) {
			continue
		}
		if !included(lineID) {
			continue
		}
		if options.Reason != "" && eventReason(event) != options.Reason {
			continue
		}
		rejected++
		switch eventReason(event) {
		case "deadline":
			reasons.Deadline++
		case "packaging":
			reasons.Packaging++
		case "policy":
			reasons.Policy++
		default:
			reasons.Other++
		}
	}
	filtered := options.AgeBucket != "" || options.Reason != ""
	dispatched := 0
	for _, shipment := range data.SupplierReturns {
		if !shipment.Posted || !domain.KnownAt(shipment.DispatchedAt, shipment.DispatchedAt, cutoff) || !filter.Includes(shipment.DispatchedAt, shipment.SupplierID) {
			continue
		}
		if !filtered {
			dispatched++
			continue
		}
		for _, allocation := range shipment.Lines {
			if included(allocation.ReturnLineID) {
				dispatched++
				break
			}
		}
	}
	report.Rejections = RejectionsMetric{
		Dispatched:        dispatched,
		Received:          len(receivedReturns),
		Rejected:          rejected,
		ShareOfDispatched: share(rejected, dispatched),
		ShareOfReceived:   share(rejected, len(receivedReturns)),
		Reasons:           reasons,
	}

	for _, row := range rows {
		if row.StockQuantity <= 0 || (filter.SupplierID != "" && row.SupplierID != filter.SupplierID) || !included(row.ID) {
			continue
		}
		received, err := time.Parse(time.RFC3339, row.WarehouseReceivedAt)
		if err != nil {
			continue
		}
		age := int(cutoff.Sub(received).Hours() / 24)
		if age < 0 {
			age = 0
		}
		index := 3
		switch {
		case age <= 30:
			index = 0
		case age <= 60:
			index = 1
		case age <= 90:
			index = 2
		}
		bucket := &report.Capital.Buckets[index]
		bucket.Lines++
		bucket.Quantity += row.StockQuantity
		bucket.ValueMinor += row.StockValueMinor
		report.Capital.Lines++
		report.Capital.Quantity += row.StockQuantity
		report.Capital.ValueMinor += row.StockValueMinor
		if age > 30 {
			report.Capital.Over30Lines++
			report.Capital.Over30ValueMinor += row.StockValueMinor
		}
		if row.Status == "accepted" || row.Status == "rejected" || row.Status == "partial" {
			continue
		}
		status := row.Status
		if status == "on_warehouse" {
			status = "pending"
		}
		reasonKey, reasonLabel, nextAction := priorityReason(status, age)
		report.Cases = append(report.Cases, PriorityCase{
			ID:           row.ID,
			ReturnID:     row.ReturnID,
			Product:      row.Product,
			SupplierID:   row.SupplierID,
			SupplierName: names[row.SupplierID],
			Quantity:     row.StockQuantity,
			AmountMinor:  row.StockValueMinor,
			AgeDays:      age,
			Status:       status,
			Reason:       reasonKey,
			ReasonLabel:  reasonLabel,
			NextAction:   nextAction,
		})
	}
	sort.Slice(report.Cases, func(i, j int) bool {
		left, right := report.Cases[i], report.Cases[j]
		if left.AmountMinor != right.AmountMinor {
			return left.AmountMinor > right.AmountMinor
		}
		if left.AgeDays != right.AgeDays {
			return left.AgeDays > right.AgeDays
		}
		return left.ID < right.ID
	})
	return report
}

func eventReason(event domain.Event) string {
	if event.Reason == nil {
		return "other"
	}
	switch *event.Reason {
	case "deadline", "packaging", "policy":
		return *event.Reason
	}
	return "other"
}

func ageBucketKey(age int) string {
	switch {
	case age <= 30:
		return "0-30"
	case age <= 60:
		return "31-60"
	case age <= 90:
		return "61-90"
	}
	return "90+"
}

func priorityReason(status string, age int) (string, string, string) {
	if age > 90 {
		return "old", "Не решён более 90 дней", "Разобрать в первую очередь: вернуть поставщику или списать"
	}
	if status == "pending" {
		return "pending", "Ожидает ответа поставщика", "Запросить статус у поставщика"
	}
	return "not_sent", "Не отправлен поставщику", "Принять решение: вернуть поставщику или списать"
}
