package api

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"matriz-conocimiento/internal/demo"
	"matriz-conocimiento/internal/model"
	"matriz-conocimiento/internal/store"
)

var now = time.Date(2026, 12, 10, 9, 0, 0, 0, time.UTC)

func server(t *testing.T, token string) http.Handler {
	t.Helper()
	st, _ := store.Open("")
	if err := demo.Seed(st, now); err != nil {
		t.Fatal(err)
	}
	return (&Server{Store: st, EditToken: token, Now: func() time.Time { return now }}).Handler("")
}

func do(h http.Handler, method, url, body string, hdr map[string]string) *httptest.ResponseRecorder {
	r := httptest.NewRequest(method, url, strings.NewReader(body))
	r.Header.Set("Content-Type", "application/json")
	for k, v := range hdr {
		r.Header.Set(k, v)
	}
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	return w
}

var ok = map[string]string{"X-Matriz": "1"}

func TestAnalysis(t *testing.T) {
	h := server(t, "")
	w := do(h, "GET", "/api/analisis?ausentes=roberto-paz", "", nil)
	if w.Code != 200 {
		t.Fatalf("%d %s", w.Code, w.Body)
	}
	var a struct {
		Clave      []struct{ Persona string }
		Simulacion []struct {
			Tema    model.Tema
			Despues int
		}
		Calendario []struct {
			Tema  model.Tema
			Desde string
		}
		Sugerencias []struct{ Aprendiz, Mentor string }
	}
	json.Unmarshal(w.Body.Bytes(), &a)
	if len(a.Clave) == 0 || a.Clave[0].Persona != "roberto-paz" {
		t.Fatalf("Roberto debería ser la persona clave: %+v", a.Clave)
	}
	zero := 0
	for _, s := range a.Simulacion {
		if s.Despues == 0 {
			zero++
		}
	}
	if zero == 0 {
		t.Fatalf("sin Roberto algún tema tiene que quedar sin cobertura: %+v", a.Simulacion)
	}
	if len(a.Calendario) == 0 || a.Calendario[0].Desde != "2026-12-22" {
		t.Fatalf("las vacaciones de Roberto (día +12) tienen que generar huecos: %+v", a.Calendario)
	}
	if len(a.Sugerencias) == 0 {
		t.Fatal("sin sugerencias")
	}
}

func TestWrites(t *testing.T) {
	h := server(t, "clave-de-edicion")
	body := `{"persona":"sofia-herrera","tema":"cierre-diario","nivel":2}`
	if w := do(h, "PUT", "/api/niveles", body, nil); w.Code != 403 {
		t.Fatalf("sin header: %d", w.Code)
	}
	if w := do(h, "PUT", "/api/niveles", body, ok); w.Code != 401 {
		t.Fatalf("sin clave: %d", w.Code)
	}
	hdr := map[string]string{"X-Matriz": "1", "X-Edit-Token": "clave-de-edicion"}
	if w := do(h, "PUT", "/api/niveles", body, hdr); w.Code != 200 {
		t.Fatalf("con clave: %d %s", w.Code, w.Body)
	}
	if w := do(h, "PUT", "/api/niveles", `{"persona":"sofia-herrera","tema":"cierre-diario","nivel":7}`, hdr); w.Code != 400 {
		t.Fatalf("nivel inválido: %d", w.Code)
	}
	if w := do(h, "POST", "/api/ausencias", `{"persona":"nadie","desde":"2026-12-01","hasta":"2026-12-02"}`, hdr); w.Code != 404 {
		t.Fatalf("ausencia de persona inexistente: %d", w.Code)
	}
}

func TestCSVRoundTrip(t *testing.T) {
	h := server(t, "")
	w := do(h, "GET", "/api/matriz.csv", "", nil)
	csv := w.Body.String()
	if !strings.Contains(csv, "Roberto Paz;Batch;3;3;3") || !strings.Contains(csv, "1*") {
		t.Fatalf("csv:\n%s", csv)
	}
	in := "persona;equipo;Natural;COBOL\nNueva Persona;Online;2;1*\n=HACK;x;0;0\n"
	w = do(h, "POST", "/api/matriz.csv", in, ok)
	if w.Code != 200 || !strings.Contains(w.Body.String(), `"personas_nuevas":2`) {
		t.Fatalf("import: %d %s", w.Code, w.Body)
	}
	w = do(h, "GET", "/api/matriz.csv", "", nil)
	if !strings.Contains(w.Body.String(), "'=HACK") {
		t.Fatal("el export tiene que neutralizar fórmulas")
	}
	w = do(h, "POST", "/api/matriz.csv", "persona;equipo;Natural\nX;Y;9\n", ok)
	if w.Code != 400 {
		t.Fatalf("nivel 9: %d", w.Code)
	}
}
