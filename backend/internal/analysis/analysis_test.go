package analysis

import (
	"testing"
	"time"

	"matriz-conocimiento/internal/model"
)

// m: tres personas, tres temas.
//
//	        cierre(3)  natural(3)  mkt(1)
//	rober      3          3          0
//	ana        1*         2          2
//	sofi       0          1          0*
func sample() *model.Matriz {
	m := &model.Matriz{
		Personas: []model.Persona{{ID: "rober", Activa: true}, {ID: "ana", Activa: true}, {ID: "sofi", Activa: true}},
		Temas: []model.Tema{
			{ID: "cierre", Criticidad: 3}, {ID: "natural", Criticidad: 3}, {ID: "mkt", Criticidad: 1},
		},
	}
	set := func(p, t string, n int, i bool) {
		m.Niveles = append(m.Niveles, model.Nivel{Persona: p, Tema: t, Nivel: n, Interes: i})
	}
	set("rober", "cierre", 3, false)
	set("rober", "natural", 3, false)
	set("ana", "cierre", 1, true)
	set("ana", "natural", 2, false)
	set("ana", "mkt", 2, false)
	set("sofi", "natural", 1, false)
	set("sofi", "mkt", 0, true)
	return m
}

func byTema(cov []Cobertura) map[string]Cobertura {
	out := map[string]Cobertura{}
	for _, c := range cov {
		out[c.Tema.ID] = c
	}
	return out
}

func TestCoverage(t *testing.T) {
	m := sample()
	c := byTema(Coberturas(m, nil))
	if c["cierre"].Riesgo != Alto || c["natural"].Riesgo != Medio || c["mkt"].Riesgo != Medio {
		t.Fatalf("riesgos: cierre=%s natural=%s mkt=%s", c["cierre"].Riesgo, c["natural"].Riesgo, c["mkt"].Riesgo)
	}
	// Sin Roberto, el cierre queda sin nadie.
	c = byTema(Coberturas(m, map[string]bool{"rober": true}))
	if c["cierre"].Riesgo != Critico || len(c["natural"].Autonomos) != 1 {
		t.Fatalf("sin rober: %+v", c["cierre"])
	}
	k := PersonasClave(Coberturas(m, nil))
	if len(k) != 2 || k[0].Persona != "rober" || k[0].Temas[0] != "cierre" {
		t.Fatalf("clave: %+v", k)
	}
	// Persona inactiva no cuenta.
	m.Personas[0].Activa = false
	if byTema(Coberturas(m, nil))["cierre"].Riesgo != Critico {
		t.Fatal("una persona inactiva no cubre")
	}
}

func TestSimulateAndCalendar(t *testing.T) {
	m := sample()
	imp := Simular(m, map[string]bool{"rober": true})
	if len(imp) != 2 {
		t.Fatalf("impacto: %+v", imp)
	}
	m.Ausencias = []model.Ausencia{{Persona: "rober", Desde: "2026-12-20", Hasta: "2026-12-24"}}
	h := Calendario(m, time.Date(2026, 12, 15, 0, 0, 0, 0, time.UTC), 30)
	if len(h) != 1 || h[0].Tema.ID != "cierre" || h[0].Desde != "2026-12-20" || h[0].Hasta != "2026-12-24" {
		t.Fatalf("calendario: %+v", h)
	}
}

func TestSuggestions(t *testing.T) {
	s := Sugerencias(sample())
	if len(s) == 0 {
		t.Fatal("sin sugerencias")
	}
	first := s[0]
	if first.Tema.ID != "cierre" || first.Aprendiz != "ana" || first.Mentor != "rober" || first.Prioridad != 1 {
		t.Fatalf("primera sugerencia: %+v", first)
	}
	// Nadie es mentor de sí mismo y la carga por mentor está acotada.
	load := map[string]int{}
	for _, x := range s {
		if x.Aprendiz == x.Mentor {
			t.Fatalf("mentor de sí mismo: %+v", x)
		}
		load[x.Mentor]++
	}
	for m, n := range load {
		if m != "" && n > maxPorMentor {
			t.Fatalf("%s mentor de %d", m, n)
		}
	}
}

func TestCalendarOnlyCause(t *testing.T) {
	m := sample()
	m.Ausencias = []model.Ausencia{
		{Persona: "rober", Desde: "2026-12-20", Hasta: "2026-12-24"},
		{Persona: "sofi", Desde: "2026-12-20", Hasta: "2026-12-21"},
	}
	h := Calendario(m, time.Date(2026, 12, 15, 0, 0, 0, 0, time.UTC), 30)
	if len(h) != 1 || len(h[0].Ausentes) != 1 || h[0].Ausentes[0] != "rober" {
		t.Fatalf("solo Roberto causa el hueco: %+v", h)
	}
}
