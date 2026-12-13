// Package store guarda la matriz en un archivo JSON (o en memoria).
package store

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"
	"unicode"

	"matriz-conocimiento/internal/model"
)

var ErrNotFound = errors.New("no existe")

type Store struct {
	mu   sync.Mutex
	path string
	m    model.Matriz
}

func Open(path string) (*Store, error) {
	s := &Store{path: path}
	if path == "" {
		return s, nil
	}
	b, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return s, nil
	}
	if err != nil {
		return nil, err
	}
	if err := json.Unmarshal(b, &s.m); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	return s, nil
}

func (s *Store) save() error {
	if s.path == "" {
		return nil
	}
	b, err := json.MarshalIndent(s.m, "", " ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(s.path), 0o755); err != nil {
		return err
	}
	tmp := s.path + ".tmp"
	if err := os.WriteFile(tmp, b, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, s.path)
}

// Snapshot devuelve una copia del estado.
func (s *Store) Snapshot() model.Matriz {
	s.mu.Lock()
	defer s.mu.Unlock()
	return model.Matriz{
		Personas: slices.Clone(s.m.Personas), Temas: slices.Clone(s.m.Temas),
		Niveles: slices.Clone(s.m.Niveles), Ausencias: slices.Clone(s.m.Ausencias),
	}
}

func (s *Store) Empty() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return len(s.m.Personas) == 0 && len(s.m.Temas) == 0
}

// slug arma un ID legible a partir del nombre, único dentro de ids.
func slug(name string, taken func(string) bool) string {
	var b strings.Builder
	for _, r := range strings.ToLower(name) {
		switch {
		case r >= 'a' && r <= 'z', r >= '0' && r <= '9':
			b.WriteRune(r)
		case strings.ContainsRune("áàä", r):
			b.WriteRune('a')
		case strings.ContainsRune("éèë", r):
			b.WriteRune('e')
		case strings.ContainsRune("íìï", r):
			b.WriteRune('i')
		case strings.ContainsRune("óòö", r):
			b.WriteRune('o')
		case strings.ContainsRune("úùü", r):
			b.WriteRune('u')
		case r == 'ñ':
			b.WriteRune('n')
		case unicode.IsSpace(r) || r == '-' || r == '_' || r == '.':
			if b.Len() > 0 && !strings.HasSuffix(b.String(), "-") {
				b.WriteRune('-')
			}
		}
	}
	base := strings.Trim(b.String(), "-")
	if len(base) > 30 {
		base = strings.Trim(base[:30], "-")
	}
	if base == "" {
		base = "x"
	}
	id := base
	for i := 2; taken(id); i++ {
		id = fmt.Sprintf("%s-%d", base, i)
	}
	return id
}

// ---------- personas ----------

func (s *Store) PutPersona(p model.Persona) (model.Persona, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if p.ID != "" {
		for i := range s.m.Personas {
			if s.m.Personas[i].ID == p.ID {
				s.m.Personas[i] = p
				return p, s.save()
			}
		}
		return p, ErrNotFound
	}
	p.ID = slug(p.Nombre, func(id string) bool {
		return slices.ContainsFunc(s.m.Personas, func(x model.Persona) bool { return x.ID == id })
	})
	s.m.Personas = append(s.m.Personas, p)
	return p, s.save()
}

func (s *Store) DeletePersona(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	n := len(s.m.Personas)
	s.m.Personas = slices.DeleteFunc(s.m.Personas, func(x model.Persona) bool { return x.ID == id })
	if len(s.m.Personas) == n {
		return ErrNotFound
	}
	s.m.Niveles = slices.DeleteFunc(s.m.Niveles, func(x model.Nivel) bool { return x.Persona == id })
	s.m.Ausencias = slices.DeleteFunc(s.m.Ausencias, func(x model.Ausencia) bool { return x.Persona == id })
	return s.save()
}

// ---------- temas ----------

func (s *Store) PutTema(t model.Tema) (model.Tema, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if t.ID != "" {
		for i := range s.m.Temas {
			if s.m.Temas[i].ID == t.ID {
				s.m.Temas[i] = t
				return t, s.save()
			}
		}
		return t, ErrNotFound
	}
	t.ID = slug(t.Nombre, func(id string) bool {
		return slices.ContainsFunc(s.m.Temas, func(x model.Tema) bool { return x.ID == id })
	})
	s.m.Temas = append(s.m.Temas, t)
	return t, s.save()
}

func (s *Store) DeleteTema(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	n := len(s.m.Temas)
	s.m.Temas = slices.DeleteFunc(s.m.Temas, func(x model.Tema) bool { return x.ID == id })
	if len(s.m.Temas) == n {
		return ErrNotFound
	}
	s.m.Niveles = slices.DeleteFunc(s.m.Niveles, func(x model.Nivel) bool { return x.Tema == id })
	return s.save()
}

// ---------- niveles ----------

func (s *Store) SetNivel(n model.Nivel, now time.Time) (model.Nivel, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if n.Nivel < 0 || n.Nivel > 3 {
		return n, errors.New("el nivel va de 0 a 3")
	}
	if !slices.ContainsFunc(s.m.Personas, func(x model.Persona) bool { return x.ID == n.Persona }) ||
		!slices.ContainsFunc(s.m.Temas, func(x model.Tema) bool { return x.ID == n.Tema }) {
		return n, ErrNotFound
	}
	n.Actualizado = now
	for i := range s.m.Niveles {
		if s.m.Niveles[i].Persona == n.Persona && s.m.Niveles[i].Tema == n.Tema {
			s.m.Niveles[i] = n
			return n, s.save()
		}
	}
	s.m.Niveles = append(s.m.Niveles, n)
	return n, s.save()
}

// ---------- ausencias ----------

func (s *Store) AddAusencia(a model.Ausencia) (model.Ausencia, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !slices.ContainsFunc(s.m.Personas, func(x model.Persona) bool { return x.ID == a.Persona }) {
		return a, ErrNotFound
	}
	max := 0
	for _, x := range s.m.Ausencias {
		var n int
		fmt.Sscanf(x.ID, "A%d", &n)
		if n > max {
			max = n
		}
	}
	a.ID = fmt.Sprintf("A%d", max+1)
	s.m.Ausencias = append(s.m.Ausencias, a)
	return a, s.save()
}

func (s *Store) DeleteAusencia(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	n := len(s.m.Ausencias)
	s.m.Ausencias = slices.DeleteFunc(s.m.Ausencias, func(x model.Ausencia) bool { return x.ID == id })
	if len(s.m.Ausencias) == n {
		return ErrNotFound
	}
	return s.save()
}

// Replace reemplaza todo (importación).
func (s *Store) Replace(m model.Matriz) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.m = m
	return s.save()
}
