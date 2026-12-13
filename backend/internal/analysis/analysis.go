// Package analysis calcula la cobertura de cada tema, las personas clave, el impacto de
// las ausencias y qué capacitación conviene hacer primero.
package analysis

import (
	"cmp"
	"fmt"
	"slices"
	"time"

	"matriz-conocimiento/internal/model"
)

// Niveles de riesgo.
const (
	Critico = "CRITICO" // nadie autónomo
	Alto    = "ALTO"    // una sola persona autónoma en un tema de criticidad media o alta
	Medio   = "MEDIO"   // por debajo del objetivo
	OK      = "OK"
)

var rank = map[string]int{Critico: 0, Alto: 1, Medio: 2, OK: 3}

type Cobertura struct {
	Tema       model.Tema `json:"tema"`
	Autonomos  []string   `json:"autonomos"`  // nivel ≥ 2
	Referentes []string   `json:"referentes"` // nivel 3
	Aprendices []string   `json:"aprendices"` // nivel 1
	Objetivo   int        `json:"objetivo"`
	Riesgo     string     `json:"riesgo"`
	Motivo     string     `json:"motivo"`
}

func riesgo(t model.Tema, autonomos, referentes int) (string, string) {
	switch {
	case autonomos == 0:
		return Critico, "nadie lo puede resolver solo"
	case autonomos == 1 && t.Criticidad >= 2:
		return Alto, "depende de una sola persona"
	case autonomos < t.Objetivo():
		return Medio, fmt.Sprintf("%d de %d personas autónomas", autonomos, t.Objetivo())
	case referentes == 0:
		return Medio, "nadie lo domina como para enseñarlo"
	}
	return OK, ""
}

// Coberturas calcula, por tema, quién lo sabe sin contar a los ausentes ni a las personas inactivas.
func Coberturas(m *model.Matriz, ausentes map[string]bool) []Cobertura {
	lk := m.Lookup()
	out := make([]Cobertura, 0, len(m.Temas))
	for _, t := range m.Temas {
		c := Cobertura{Tema: t, Objetivo: t.Objetivo(), Autonomos: []string{}, Referentes: []string{}, Aprendices: []string{}}
		for _, p := range m.Personas {
			if !p.Activa || ausentes[p.ID] {
				continue
			}
			switch n := lk[p.ID][t.ID].Nivel; {
			case n >= model.Autonomo:
				c.Autonomos = append(c.Autonomos, p.ID)
				if n == model.Referente {
					c.Referentes = append(c.Referentes, p.ID)
				}
			case n == model.Basico:
				c.Aprendices = append(c.Aprendices, p.ID)
			}
		}
		c.Riesgo, c.Motivo = riesgo(t, len(c.Autonomos), len(c.Referentes))
		out = append(out, c)
	}
	slices.SortStableFunc(out, func(a, b Cobertura) int {
		if r := cmp.Compare(rank[a.Riesgo], rank[b.Riesgo]); r != 0 {
			return r
		}
		return cmp.Compare(b.Tema.Criticidad, a.Tema.Criticidad)
	})
	return out
}

// Clave es una persona que es la única autónoma en uno o más temas.
type Clave struct {
	Persona string   `json:"persona"`
	Temas   []string `json:"temas"`
	Peso    int      `json:"peso"` // suma de criticidades
}

func PersonasClave(cov []Cobertura) []Clave {
	by := map[string]*Clave{}
	for _, c := range cov {
		if len(c.Autonomos) != 1 {
			continue
		}
		p := c.Autonomos[0]
		if by[p] == nil {
			by[p] = &Clave{Persona: p}
		}
		by[p].Temas = append(by[p].Temas, c.Tema.ID)
		by[p].Peso += c.Tema.Criticidad
	}
	out := []Clave{}
	for _, k := range by {
		out = append(out, *k)
	}
	slices.SortFunc(out, func(a, b Clave) int {
		if r := cmp.Compare(b.Peso, a.Peso); r != 0 {
			return r
		}
		return cmp.Compare(a.Persona, b.Persona)
	})
	return out
}

// Impacto compara la cobertura actual con la cobertura sin los ausentes.
type Impacto struct {
	Tema    model.Tema `json:"tema"`
	Antes   int        `json:"antes"`
	Despues int        `json:"despues"`
	Riesgo  string     `json:"riesgo"`
	Quedan  []string   `json:"quedan"`
}

func Simular(m *model.Matriz, ausentes map[string]bool) []Impacto {
	before := map[string]int{}
	for _, c := range Coberturas(m, nil) {
		before[c.Tema.ID] = len(c.Autonomos)
	}
	out := []Impacto{}
	for _, c := range Coberturas(m, ausentes) {
		if b := before[c.Tema.ID]; b != len(c.Autonomos) {
			out = append(out, Impacto{Tema: c.Tema, Antes: b, Despues: len(c.Autonomos), Riesgo: c.Riesgo, Quedan: c.Autonomos})
		}
	}
	return out
}

// Hueco es un período en el que un tema de criticidad media o alta queda sin nadie autónomo
// por las ausencias planificadas.
type Hueco struct {
	Tema     model.Tema `json:"tema"`
	Desde    string     `json:"desde"`
	Hasta    string     `json:"hasta"`
	Ausentes []string   `json:"ausentes"`
}

func Calendario(m *model.Matriz, desde time.Time, dias int) []Hueco {
	lk := m.Lookup()
	open := map[string]*Hueco{}
	var out []Hueco
	closeGap := func(id string) {
		if h := open[id]; h != nil {
			out = append(out, *h)
			delete(open, id)
		}
	}
	for d := range dias {
		day := desde.AddDate(0, 0, d).Format("2006-01-02")
		aus := map[string]bool{}
		for _, a := range m.Ausencias {
			if a.Incluye(day) {
				aus[a.Persona] = true
			}
		}
		empty := map[string]bool{}
		if len(aus) > 0 {
			for _, c := range Coberturas(m, aus) {
				if len(c.Autonomos) == 0 && c.Tema.Criticidad >= 2 {
					empty[c.Tema.ID] = true
					// Solo los ausentes que lo cubrirían: son la causa del hueco.
					var who []string
					for _, id := range sortedKeys(aus) {
						if lk[id][c.Tema.ID].Nivel >= model.Autonomo {
							who = append(who, id)
						}
					}
					if h := open[c.Tema.ID]; h != nil {
						h.Hasta = day
						h.Ausentes = union(h.Ausentes, who)
					} else {
						open[c.Tema.ID] = &Hueco{Tema: c.Tema, Desde: day, Hasta: day, Ausentes: who}
					}
				}
			}
		}
		for id := range open {
			if !empty[id] {
				closeGap(id)
			}
		}
	}
	for _, id := range sortedKeysH(open) {
		closeGap(id)
	}
	slices.SortFunc(out, func(a, b Hueco) int {
		if r := cmp.Compare(a.Desde, b.Desde); r != 0 {
			return r
		}
		return cmp.Compare(a.Tema.ID, b.Tema.ID)
	})
	if out == nil {
		out = []Hueco{}
	}
	return out
}

// Sugerencia de capacitación: quién aprende qué y con quién.
type Sugerencia struct {
	Tema      model.Tema `json:"tema"`
	Aprendiz  string     `json:"aprendiz"`
	Nivel     int        `json:"nivel_actual"`
	Interes   bool       `json:"interes"`
	Mentor    string     `json:"mentor,omitempty"`
	Espera    string     `json:"mentor_ocupado,omitempty"` // podría enseñarlo, pero ya tiene el cupo lleno
	Prioridad int        `json:"prioridad"`                // 1 la más urgente
	Motivo    string     `json:"motivo"`
	ronda     int
}

const (
	maxPorMentor   = 2 // no sobrecargar a los referentes (suelen ser las personas clave)
	maxPorAprendiz = 2
)

type candidato struct {
	id      string
	nivel   int
	interes bool
}

// Sugerencias prioriza los temas en riesgo y elige aprendices con base o interés, y un mentor.
// Se reparte por rondas: primero una persona por tema en riesgo, después las que falten.
func Sugerencias(m *model.Matriz) []Sugerencia {
	lk := m.Lookup()
	cov := Coberturas(m, nil)
	mentorLoad, learnerLoad := map[string]int{}, map[string]int{}

	type pendiente struct {
		c      Cobertura
		faltan int
		cands  []candidato
		usados map[string]bool
	}
	var temas []*pendiente
	for _, c := range cov {
		if c.Riesgo == OK {
			continue
		}
		pd := &pendiente{c: c, faltan: c.Objetivo - len(c.Autonomos), usados: map[string]bool{}}
		formarReferente := pd.faltan <= 0 // tiene autónomos suficientes pero nadie que enseñe
		if formarReferente {
			pd.faltan = 1
		}
		for _, p := range m.Personas {
			if !p.Activa {
				continue
			}
			n := lk[p.ID][c.Tema.ID]
			switch {
			case formarReferente && n.Nivel == model.Autonomo:
				pd.cands = append(pd.cands, candidato{p.ID, n.Nivel, n.Interes})
			case !formarReferente && (n.Nivel == model.Basico || (n.Nivel == model.NoSabe && n.Interes)):
				pd.cands = append(pd.cands, candidato{p.ID, n.Nivel, n.Interes})
			}
		}
		temas = append(temas, pd)
	}

	out := []Sugerencia{}
	for ronda := 1; ; ronda++ {
		progreso := false
		for _, pd := range temas {
			if pd.faltan == 0 {
				continue
			}
			x, ok := mejorCandidato(pd.cands, pd.usados, learnerLoad)
			if !ok {
				pd.faltan = 0
				continue
			}
			pd.usados[x.id] = true
			pd.faltan--
			learnerLoad[x.id]++
			progreso = true

			s := Sugerencia{Tema: pd.c.Tema, Aprendiz: x.id, Nivel: x.nivel, Interes: x.interes, Motivo: pd.c.Motivo, ronda: ronda}
			mentor, ocupado := elegirMentor(pd.c, mentorLoad, x.id)
			switch {
			case mentor != "":
				s.Mentor = mentor
				mentorLoad[mentor]++
			case ocupado != "":
				s.Espera = ocupado
				s.Motivo += "; quien lo puede enseñar ya tiene el cupo de personas a cargo: empezar cuando se libere, o apoyarse en documentación"
			default:
				s.Motivo += "; nadie del equipo lo puede enseñar: hace falta capacitación externa o documentación"
			}
			out = append(out, s)
		}
		if !progreso {
			break
		}
	}
	slices.SortStableFunc(out, func(a, b Sugerencia) int {
		if r := cmp.Compare(rank[riskOf(cov, a.Tema.ID)], rank[riskOf(cov, b.Tema.ID)]); r != 0 {
			return r
		}
		if r := cmp.Compare(a.ronda, b.ronda); r != 0 {
			return r
		}
		return cmp.Compare(b.Tema.Criticidad, a.Tema.Criticidad)
	})
	for i := range out {
		out[i].Prioridad = i + 1
	}
	return out
}

// mejorCandidato: más nivel primero, después interés, después el que tenga menos temas asignados.
func mejorCandidato(cs []candidato, usados map[string]bool, load map[string]int) (candidato, bool) {
	var best candidato
	found := false
	for _, c := range cs {
		if usados[c.id] || load[c.id] >= maxPorAprendiz {
			continue
		}
		if !found || mejor(c, best, load) {
			best, found = c, true
		}
	}
	return best, found
}

func mejor(a, b candidato, load map[string]int) bool {
	if a.nivel != b.nivel {
		return a.nivel > b.nivel
	}
	if a.interes != b.interes {
		return a.interes
	}
	return load[a.id] < load[b.id]
}

// elegirMentor devuelve un mentor con cupo; si los hay pero están llenos, devuelve el menos cargado como "ocupado".
func elegirMentor(c Cobertura, load map[string]int, aprendiz string) (mentor, ocupado string) {
	pool := c.Referentes
	if len(pool) == 0 {
		pool = c.Autonomos
	}
	for _, p := range pool {
		if p == aprendiz {
			continue
		}
		if load[p] < maxPorMentor && (mentor == "" || load[p] < load[mentor]) {
			mentor = p
		}
		if ocupado == "" || load[p] < load[ocupado] {
			ocupado = p
		}
	}
	if mentor != "" {
		return mentor, ""
	}
	return "", ocupado
}

func riskOf(cov []Cobertura, id string) string {
	for _, c := range cov {
		if c.Tema.ID == id {
			return c.Riesgo
		}
	}
	return OK
}

// Resumen para el tablero.
type Resumen struct {
	Temas          int            `json:"temas"`
	Personas       int            `json:"personas"`
	PorRiesgo      map[string]int `json:"por_riesgo"`
	CriticosOK     int            `json:"criticos_cubiertos"` // temas de criticidad alta en OK
	Criticos       int            `json:"criticos"`
	FactorBusMedio float64        `json:"factor_bus_medio"` // promedio de autónomos por tema
}

func Resumir(m *model.Matriz, cov []Cobertura) Resumen {
	r := Resumen{Temas: len(m.Temas), PorRiesgo: map[string]int{Critico: 0, Alto: 0, Medio: 0, OK: 0}}
	for _, p := range m.Personas {
		if p.Activa {
			r.Personas++
		}
	}
	total := 0
	for _, c := range cov {
		r.PorRiesgo[c.Riesgo]++
		total += len(c.Autonomos)
		if c.Tema.Criticidad == 3 {
			r.Criticos++
			if c.Riesgo == OK {
				r.CriticosOK++
			}
		}
	}
	if len(cov) > 0 {
		r.FactorBusMedio = float64(total) / float64(len(cov))
	}
	return r
}

func sortedKeys(m map[string]bool) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	slices.Sort(out)
	return out
}

func sortedKeysH(m map[string]*Hueco) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	slices.Sort(out)
	return out
}

func union(a, b []string) []string {
	out := slices.Clone(a)
	for _, x := range b {
		if !slices.Contains(out, x) {
			out = append(out, x)
		}
	}
	slices.Sort(out)
	return out
}
