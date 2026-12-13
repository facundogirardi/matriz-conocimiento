// Package api expone la matriz por HTTP y sirve el front.
package api

import (
	"crypto/subtle"
	"encoding/csv"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"matriz-conocimiento/internal/analysis"
	"matriz-conocimiento/internal/model"
	"matriz-conocimiento/internal/store"
)

type Server struct {
	Store     *store.Store
	EditToken string // si está definido, toda escritura lo exige en X-Edit-Token
	ReadOnly  bool
	Now       func() time.Time
}

func (s *Server) now() time.Time {
	if s.Now != nil {
		return s.Now()
	}
	return time.Now()
}

func (s *Server) Handler(staticDir string) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) { w.Write([]byte("ok")) })
	mux.HandleFunc("GET /api/config", s.config)
	mux.HandleFunc("GET /api/matriz", s.matrix)
	mux.HandleFunc("GET /api/analisis", s.analysis)
	mux.HandleFunc("GET /api/matriz.csv", s.exportCSV)
	mux.HandleFunc("POST /api/matriz.csv", s.write(s.importCSV))
	mux.HandleFunc("PUT /api/niveles", s.write(s.setLevel))
	mux.HandleFunc("POST /api/personas", s.write(s.putPersona))
	mux.HandleFunc("PUT /api/personas/{id}", s.write(s.putPersona))
	mux.HandleFunc("DELETE /api/personas/{id}", s.write(s.deletePersona))
	mux.HandleFunc("POST /api/temas", s.write(s.putTema))
	mux.HandleFunc("PUT /api/temas/{id}", s.write(s.putTema))
	mux.HandleFunc("DELETE /api/temas/{id}", s.write(s.deleteTema))
	mux.HandleFunc("POST /api/ausencias", s.write(s.addAbsence))
	mux.HandleFunc("DELETE /api/ausencias/{id}", s.write(s.deleteAbsence))
	mux.HandleFunc("/api/", func(w http.ResponseWriter, _ *http.Request) { fail(w, http.StatusNotFound, "ruta inexistente") })
	if staticDir != "" {
		mux.Handle("/", spa(staticDir))
	}
	return secure(mux)
}

// write protege las escrituras: modo solo lectura, header propio (CSRF) y token de edición.
func (s *Server) write(h http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if s.ReadOnly {
			fail(w, http.StatusForbidden, "la matriz está en modo solo lectura")
			return
		}
		if r.Header.Get("X-Matriz") != "1" {
			fail(w, http.StatusForbidden, "falta el header X-Matriz")
			return
		}
		if s.EditToken != "" && subtle.ConstantTimeCompare([]byte(r.Header.Get("X-Edit-Token")), []byte(s.EditToken)) != 1 {
			fail(w, http.StatusUnauthorized, "clave de edición incorrecta")
			return
		}
		h(w, r)
	}
}

func (s *Server) config(w http.ResponseWriter, _ *http.Request) {
	reply(w, map[string]any{"solo_lectura": s.ReadOnly, "requiere_clave": s.EditToken != "", "tipos": model.Tipos, "niveles": model.NombreNivel})
}

func (s *Server) matrix(w http.ResponseWriter, _ *http.Request) {
	m := s.Store.Snapshot()
	nilToEmpty(&m)
	reply(w, m)
}

func nilToEmpty(m *model.Matriz) {
	if m.Personas == nil {
		m.Personas = []model.Persona{}
	}
	if m.Temas == nil {
		m.Temas = []model.Tema{}
	}
	if m.Niveles == nil {
		m.Niveles = []model.Nivel{}
	}
	if m.Ausencias == nil {
		m.Ausencias = []model.Ausencia{}
	}
}

// analysis: ?ausentes=a,b simula esas ausencias; ?fecha=AAAA-MM-DD toma las ausencias cargadas para ese día.
func (s *Server) analysis(w http.ResponseWriter, r *http.Request) {
	m := s.Store.Snapshot()
	q := r.URL.Query()
	aus := map[string]bool{}
	for _, id := range strings.Split(q.Get("ausentes"), ",") {
		if id = strings.TrimSpace(id); id != "" {
			aus[id] = true
		}
	}
	if f := q.Get("fecha"); f != "" {
		if _, err := time.Parse("2006-01-02", f); err != nil {
			fail(w, http.StatusBadRequest, "fecha inválida")
			return
		}
		for _, a := range m.Ausencias {
			if a.Incluye(f) {
				aus[a.Persona] = true
			}
		}
	}
	today := s.now()
	cov := analysis.Coberturas(&m, nil)
	ausList := []string{}
	for id := range aus {
		ausList = append(ausList, id)
	}
	reply(w, map[string]any{
		"resumen":     analysis.Resumir(&m, cov),
		"coberturas":  cov,
		"clave":       analysis.PersonasClave(cov),
		"simulacion":  analysis.Simular(&m, aus),
		"ausentes":    ausList,
		"calendario":  analysis.Calendario(&m, time.Date(today.Year(), today.Month(), today.Day(), 0, 0, 0, 0, time.UTC), 90),
		"sugerencias": analysis.Sugerencias(&m),
		"hoy":         today.Format("2006-01-02"),
	})
}

func (s *Server) setLevel(w http.ResponseWriter, r *http.Request) {
	var n model.Nivel
	if !decode(w, r, &n) {
		return
	}
	n, err := s.Store.SetNivel(n, s.now())
	if errors.Is(err, store.ErrNotFound) {
		fail(w, http.StatusNotFound, "no existe la persona o el tema")
		return
	}
	if err != nil {
		fail(w, http.StatusBadRequest, err.Error())
		return
	}
	reply(w, n)
}

func (s *Server) putPersona(w http.ResponseWriter, r *http.Request) {
	var p model.Persona
	if !decode(w, r, &p) {
		return
	}
	p.ID = r.PathValue("id")
	if err := model.ValidarPersona(&p); err != nil {
		fail(w, http.StatusBadRequest, err.Error())
		return
	}
	p, err := s.Store.PutPersona(p)
	if err != nil {
		fail(w, http.StatusNotFound, "no existe la persona")
		return
	}
	reply(w, p)
}

func (s *Server) deletePersona(w http.ResponseWriter, r *http.Request) {
	if err := s.Store.DeletePersona(r.PathValue("id")); err != nil {
		fail(w, http.StatusNotFound, "no existe la persona")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) putTema(w http.ResponseWriter, r *http.Request) {
	var t model.Tema
	if !decode(w, r, &t) {
		return
	}
	t.ID = r.PathValue("id")
	if err := model.ValidarTema(&t); err != nil {
		fail(w, http.StatusBadRequest, err.Error())
		return
	}
	t, err := s.Store.PutTema(t)
	if err != nil {
		fail(w, http.StatusNotFound, "no existe el tema")
		return
	}
	reply(w, t)
}

func (s *Server) deleteTema(w http.ResponseWriter, r *http.Request) {
	if err := s.Store.DeleteTema(r.PathValue("id")); err != nil {
		fail(w, http.StatusNotFound, "no existe el tema")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) addAbsence(w http.ResponseWriter, r *http.Request) {
	var a model.Ausencia
	if !decode(w, r, &a) {
		return
	}
	if err := model.ValidarAusencia(&a); err != nil {
		fail(w, http.StatusBadRequest, err.Error())
		return
	}
	a, err := s.Store.AddAusencia(a)
	if err != nil {
		fail(w, http.StatusNotFound, "no existe la persona")
		return
	}
	reply(w, a)
}

func (s *Server) deleteAbsence(w http.ResponseWriter, r *http.Request) {
	if err := s.Store.DeleteAusencia(r.PathValue("id")); err != nil {
		fail(w, http.StatusNotFound, "no existe la ausencia")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// ---------- CSV ----------
// Formato ancho, separado por ";": persona;equipo;<tema 1>;<tema 2>;...
// Cada celda es el nivel 0..3; con "*" al final indica interés en aprenderlo (ej. "1*").

func (s *Server) exportCSV(w http.ResponseWriter, _ *http.Request) {
	m := s.Store.Snapshot()
	lk := m.Lookup()
	w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	w.Header().Set("Content-Disposition", `attachment; filename="matriz.csv"`)
	w.Write([]byte("\ufeff"))
	cw := csv.NewWriter(w)
	cw.Comma = ';'
	head := []string{"persona", "equipo"}
	for _, t := range m.Temas {
		head = append(head, t.Nombre)
	}
	cw.Write(head)
	for _, p := range m.Personas {
		row := []string{csvSafe(p.Nombre), csvSafe(p.Equipo)}
		for _, t := range m.Temas {
			n := lk[p.ID][t.ID]
			v := strconv.Itoa(n.Nivel)
			if n.Interes {
				v += "*"
			}
			row = append(row, v)
		}
		cw.Write(row)
	}
	cw.Flush()
}

func csvSafe(s string) string {
	if s != "" && strings.ContainsAny(s[:1], "=+-@\t\r") {
		return "'" + s
	}
	return s
}

func (s *Server) importCSV(w http.ResponseWriter, r *http.Request) {
	body, err := io.ReadAll(io.LimitReader(r.Body, 2<<20))
	if err != nil {
		fail(w, http.StatusBadRequest, "no se pudo leer el archivo")
		return
	}
	text := strings.TrimPrefix(string(body), "\ufeff")
	cr := csv.NewReader(strings.NewReader(text))
	cr.Comma = ';'
	if !strings.Contains(strings.SplitN(text, "\n", 2)[0], ";") {
		cr.Comma = ','
	}
	cr.FieldsPerRecord = -1
	rows, err := cr.ReadAll()
	if err != nil || len(rows) < 2 || len(rows[0]) < 3 {
		fail(w, http.StatusBadRequest, "el CSV tiene que tener encabezado persona;equipo;tema1;tema2... y al menos una fila")
		return
	}
	m := s.Store.Snapshot()
	now := s.now()
	temaID := map[int]string{}
	for j, name := range rows[0][2:] {
		name = strings.TrimSpace(name)
		if name == "" {
			continue
		}
		id := ""
		for _, t := range m.Temas {
			if strings.EqualFold(t.Nombre, name) {
				id = t.ID
			}
		}
		if id == "" {
			t := model.Tema{Nombre: name, Tipo: "sistema", Criticidad: 2}
			if err := model.ValidarTema(&t); err != nil {
				fail(w, http.StatusBadRequest, fmt.Sprintf("tema %q: %v", name, err))
				return
			}
			t, err := s.Store.PutTema(t)
			if err != nil {
				fail(w, http.StatusInternalServerError, err.Error())
				return
			}
			id = t.ID
		}
		temaID[j+2] = id
	}
	people, levels := 0, 0
	for i, row := range rows[1:] {
		if len(row) < 2 || strings.TrimSpace(row[0]) == "" {
			continue
		}
		name := strings.TrimPrefix(strings.TrimSpace(row[0]), "'")
		pid := ""
		for _, p := range m.Personas {
			if strings.EqualFold(p.Nombre, name) {
				pid = p.ID
			}
		}
		if pid == "" {
			p := model.Persona{Nombre: name, Equipo: strings.TrimPrefix(strings.TrimSpace(row[1]), "'"), Activa: true}
			if err := model.ValidarPersona(&p); err != nil {
				fail(w, http.StatusBadRequest, fmt.Sprintf("fila %d: %v", i+2, err))
				return
			}
			p, err := s.Store.PutPersona(p)
			if err != nil {
				fail(w, http.StatusInternalServerError, err.Error())
				return
			}
			pid = p.ID
			people++
		}
		for j := 2; j < len(row); j++ {
			tid, ok := temaID[j]
			v := strings.TrimSpace(row[j])
			if !ok || v == "" {
				continue
			}
			interes := strings.HasSuffix(v, "*")
			n, err := strconv.Atoi(strings.TrimSuffix(v, "*"))
			if err != nil || n < 0 || n > 3 {
				fail(w, http.StatusBadRequest, fmt.Sprintf("fila %d, columna %d: nivel %q inválido (0 a 3, con * opcional)", i+2, j+1, v))
				return
			}
			if _, err := s.Store.SetNivel(model.Nivel{Persona: pid, Tema: tid, Nivel: n, Interes: interes}, now); err != nil {
				fail(w, http.StatusInternalServerError, err.Error())
				return
			}
			levels++
		}
	}
	reply(w, map[string]int{"personas_nuevas": people, "niveles": levels})
}

// ---------- utilidades ----------

func decode(w http.ResponseWriter, r *http.Request, v any) bool {
	if err := json.NewDecoder(io.LimitReader(r.Body, 64<<10)).Decode(v); err != nil {
		fail(w, http.StatusBadRequest, "JSON inválido")
		return false
	}
	return true
}

func reply(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	_ = json.NewEncoder(w).Encode(v)
}

func fail(w http.ResponseWriter, code int, msg string) {
	if code >= 500 {
		slog.Error("api", "err", msg)
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(map[string]string{"error": msg})
}

func secure(h http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("X-Frame-Options", "DENY")
		w.Header().Set("Referrer-Policy", "same-origin")
		w.Header().Set("Content-Security-Policy", "default-src 'self'; style-src 'self' 'unsafe-inline'; img-src 'self' data:; frame-ancestors 'none'")
		h.ServeHTTP(w, r)
	})
}

func spa(dir string) http.Handler {
	fs := http.FileServer(http.Dir(dir))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		p := filepath.Join(dir, filepath.Clean("/"+r.URL.Path))
		if st, err := os.Stat(p); err == nil && !st.IsDir() {
			fs.ServeHTTP(w, r)
			return
		}
		http.ServeFile(w, r, filepath.Join(dir, "index.html"))
	})
}
