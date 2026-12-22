package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"electik.local/returns/internal/domain"
)

type stubSource struct {
	data domain.Dataset
	err  error
}

func (s stubSource) Read(context.Context) (domain.Dataset, error) { return s.data, s.err }

func (s stubSource) Ping(context.Context) error { return s.err }

func testManifest() domain.Manifest {
	return domain.Manifest{
		Version:  "test",
		AsOf:     "2026-09-30T23:59:59+03:00",
		Timezone: "Europe/Moscow",
		Currency: "RUB",
		From:     "2026-09-01",
		To:       "2026-09-30",
	}
}

func call(t *testing.T, source Source, target string) (int, string) {
	t.Helper()
	recorder := httptest.NewRecorder()
	New(source).ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, target, nil))
	return recorder.Code, recorder.Body.String()
}

func errorMessage(t *testing.T, body string) string {
	t.Helper()
	var payload map[string]string
	if err := json.Unmarshal([]byte(body), &payload); err != nil {
		t.Fatalf("ответ не JSON: %v (%s)", err, body)
	}
	return payload["error"]
}

func TestPeriodValidationReturns400(t *testing.T) {
	source := stubSource{data: domain.Dataset{Manifest: testManifest()}}
	cases := []struct {
		name   string
		target string
		want   string
	}{
		{"неверная дата начала", "/api/returns?from=2026-13-01", "начало периода"},
		{"конец раньше начала", "/api/returns?from=2026-09-30&to=2026-09-01", "не раньше начала"},
		{"период больше года", "/api/returns?from=2025-01-01&to=2026-12-31", "один год"},
		{"неверная дата конца", "/api/operations?to=30.09.2026", "не раньше начала"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			status, body := call(t, source, tc.target)
			if status != http.StatusBadRequest {
				t.Fatalf("код %d, ожидался 400", status)
			}
			if message := errorMessage(t, body); !strings.Contains(message, tc.want) {
				t.Fatalf("сообщение %q не содержит %q", message, tc.want)
			}
		})
	}
}

func TestPaginationValidationReturns400(t *testing.T) {
	source := stubSource{data: domain.Dataset{Manifest: testManifest()}}
	for _, target := range []string{"/api/returns?page=0", "/api/returns?page_size=101", "/api/returns?page=abc"} {
		status, body := call(t, source, target)
		if status != http.StatusBadRequest {
			t.Fatalf("%s: код %d, ожидался 400", target, status)
		}
		if message := errorMessage(t, body); !strings.Contains(message, "страницы") {
			t.Fatalf("%s: сообщение %q не про параметры страницы", target, message)
		}
	}
}

func TestUnknownReturnReturns404(t *testing.T) {
	source := stubSource{data: domain.Dataset{Manifest: testManifest()}}
	status, body := call(t, source, "/api/returns/RL-404")
	if status != http.StatusNotFound {
		t.Fatalf("код %d, ожидался 404", status)
	}
	if message := errorMessage(t, body); !strings.Contains(message, "не найден") {
		t.Fatalf("сообщение %q не про отсутствующий возврат", message)
	}
}

func TestUnknownRouteReturns404(t *testing.T) {
	source := stubSource{data: domain.Dataset{Manifest: testManifest()}}
	status, body := call(t, source, "/api/unknown")
	if status != http.StatusNotFound {
		t.Fatalf("код %d, ожидался 404", status)
	}
	if message := errorMessage(t, body); !strings.Contains(message, "Маршрут не найден") {
		t.Fatalf("сообщение %q, ожидалось про ненайденный маршрут", message)
	}
}

func TestDatabaseFailureReturns503(t *testing.T) {
	source := stubSource{err: errors.New("db недоступна")}
	for _, target := range []string{"/healthz", "/api/meta", "/api/returns-priority"} {
		status, body := call(t, source, target)
		if status != http.StatusServiceUnavailable {
			t.Fatalf("%s: код %d, ожидался 503", target, status)
		}
		if message := errorMessage(t, body); message == "" {
			t.Fatalf("%s: пустое сообщение об ошибке", target)
		}
	}
}

func TestHealthzOK(t *testing.T) {
	status, body := call(t, stubSource{}, "/healthz")
	if status != http.StatusOK {
		t.Fatalf("код %d, ожидался 200", status)
	}
	if !strings.Contains(body, "ok") {
		t.Fatalf("ответ %q не содержит ok", body)
	}
}

func TestMetaReturnsManifest(t *testing.T) {
	status, body := call(t, stubSource{data: domain.Dataset{Manifest: testManifest()}}, "/api/meta")
	if status != http.StatusOK {
		t.Fatalf("код %d, ожидался 200", status)
	}
	if !strings.Contains(body, "manifest") {
		t.Fatalf("ответ %q без manifest", body)
	}
}

func TestReturnsPriorityRejectsInvalidScope(t *testing.T) {
	source := stubSource{data: domain.Dataset{Manifest: testManifest()}}
	cases := []struct {
		name   string
		target string
		want   string
	}{
		{"недопустимая корзина возраста", "/api/returns-priority?age_bucket=30-60", "фильтр возраста"},
		{"недопустимая причина", "/api/returns-priority?reason=unknown", "фильтр причины"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			status, body := call(t, source, tc.target)
			if status != http.StatusBadRequest {
				t.Fatalf("код %d, ожидался 400", status)
			}
			if message := errorMessage(t, body); !strings.Contains(message, tc.want) {
				t.Fatalf("сообщение %q не содержит %q", message, tc.want)
			}
		})
	}
}

func TestReturnsPriorityDefaultResponseHasNoScopeFields(t *testing.T) {
	source := stubSource{data: domain.Dataset{Manifest: testManifest()}}
	for _, target := range []string{"/api/returns-priority", "/api/returns-priority?from=2026-09-01&to=2026-09-30"} {
		status, body := call(t, source, target)
		if status != http.StatusOK {
			t.Fatalf("%s: код %d, ожидался 200", target, status)
		}
		var payload map[string]any
		if err := json.Unmarshal([]byte(body), &payload); err != nil {
			t.Fatalf("%s: ответ не JSON: %v (%s)", target, err, body)
		}
		for _, key := range []string{"age_bucket", "reason"} {
			if _, ok := payload[key]; ok {
				t.Fatalf("%s: в ответе без фильтра есть ключ %q", target, key)
			}
		}
	}
}

func TestReturnsPriorityEchoesScope(t *testing.T) {
	source := stubSource{data: domain.Dataset{Manifest: testManifest()}}
	status, body := call(t, source, "/api/returns-priority?age_bucket=0-30&reason=deadline")
	if status != http.StatusOK {
		t.Fatalf("код %d, ожидался 200 (%s)", status, body)
	}
	for _, fragment := range []string{`"age_bucket":"0-30"`, `"reason":"deadline"`} {
		if !strings.Contains(body, fragment) {
			t.Fatalf("ответ %q не содержит %s", body, fragment)
		}
	}
	var payload map[string]any
	if err := json.Unmarshal([]byte(body), &payload); err != nil {
		t.Fatalf("ответ не JSON: %v (%s)", err, body)
	}
	cases, ok := payload["cases"].([]any)
	if !ok {
		t.Fatalf("поле cases отсутствует или не массив: %s", body)
	}
	if len(cases) != 0 {
		t.Fatalf("пустой набор: случаев %d, ожидалось 0", len(cases))
	}
	capital, ok := payload["capital"].(map[string]any)
	if !ok {
		t.Fatalf("поле capital отсутствует или не объект: %s", body)
	}
	buckets, ok := capital["buckets"].([]any)
	if !ok {
		t.Fatalf("поле capital.buckets отсутствует или не массив: %s", body)
	}
	if len(buckets) != 4 {
		t.Fatalf("возрастных корзин %d, ожидалось 4", len(buckets))
	}
}

