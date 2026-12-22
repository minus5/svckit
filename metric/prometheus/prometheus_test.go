package prometheus

import (
	"io"
	"net/http/httptest"
	"strings"
	"testing"

	prom "github.com/prometheus/client_golang/prometheus"
)

// An application's own collector, registered through Registerer, is served by Handler next to the driver's metrics.
func TestRegisterer_CollectorIsServedByHandler(t *testing.T) {
	Init()
	g := prom.NewGauge(prom.GaugeOpts{Name: "own_collector_value"})
	g.Set(42)
	if err := Registerer().Register(g); err != nil {
		t.Fatal(err)
	}

	rec := httptest.NewRecorder()
	Handler().ServeHTTP(rec, httptest.NewRequest("GET", "/metrics", nil))

	body, _ := io.ReadAll(rec.Body)
	if !strings.Contains(string(body), "own_collector_value 42") {
		t.Fatalf("own collector not served:\n%s", body)
	}
}

func TestRegisterer_IsNilWithoutInit(t *testing.T) {
	saved := defaultRegistry
	defer func() { defaultRegistry = saved }()
	defaultRegistry = nil

	if r := Registerer(); r != nil {
		t.Fatalf("Registerer() = %v before Init, want nil", r)
	}
}
