// Package model: personas, temas (sistemas, tecnologías, procesos), niveles y ausencias.
package model

import (
	"errors"
	"strings"
	"time"
)

// Niveles de conocimiento.
const (
	NoSabe    = 0 // no lo conoce
	Basico    = 1 // lo conoce, necesita ayuda
	Autonomo  = 2 // resuelve solo (incluye guardias e incidentes)
	Referente = 3 // lo domina y puede enseñarlo
)

var NombreNivel = map[int]string{NoSabe: "no lo conoce", Basico: "básico", Autonomo: "autónomo", Referente: "referente"}

type Persona struct {
	ID     string `json:"id"`
	Nombre string `json:"nombre"`
	Equipo string `json:"equipo"`
	Activa bool   `json:"activa"`
}

// Tema es lo que hay que saber: un sistema de negocio, una tecnología o un proceso (cadena batch, cierre).
type Tema struct {
	ID          string `json:"id"`
	Nombre      string `json:"nombre"`
	Tipo        string `json:"tipo"`       // sistema | tecnologia | proceso
	Criticidad  int    `json:"criticidad"` // 1 baja, 2 media, 3 alta
	Descripcion string `json:"descripcion,omitempty"`
}

var Tipos = []string{"sistema", "tecnologia", "proceso"}

// Objetivo: cuántas personas autónomas debería tener el tema según su criticidad.
func (t Tema) Objetivo() int {
	if t.Criticidad >= 3 {
		return 3
	}
	return 2
}

type Nivel struct {
	Persona     string    `json:"persona"`
	Tema        string    `json:"tema"`
	Nivel       int       `json:"nivel"`
	Interes     bool      `json:"interes"` // quiere aprenderlo
	Actualizado time.Time `json:"actualizado"`
}

type Ausencia struct {
	ID      string `json:"id"`
	Persona string `json:"persona"`
	Desde   string `json:"desde"` // AAAA-MM-DD inclusive
	Hasta   string `json:"hasta"`
	Motivo  string `json:"motivo"`
}

func (a Ausencia) Incluye(dia string) bool { return dia >= a.Desde && dia <= a.Hasta }

// Matriz es todo el estado.
type Matriz struct {
	Personas  []Persona  `json:"personas"`
	Temas     []Tema     `json:"temas"`
	Niveles   []Nivel    `json:"niveles"`
	Ausencias []Ausencia `json:"ausencias"`
}

// Lookup arma persona → tema → nivel.
func (m *Matriz) Lookup() map[string]map[string]Nivel {
	out := map[string]map[string]Nivel{}
	for _, n := range m.Niveles {
		if out[n.Persona] == nil {
			out[n.Persona] = map[string]Nivel{}
		}
		out[n.Persona][n.Tema] = n
	}
	return out
}

func ValidarPersona(p *Persona) error {
	p.Nombre, p.Equipo = strings.TrimSpace(p.Nombre), strings.TrimSpace(p.Equipo)
	if p.Nombre == "" || len(p.Nombre) > 100 || len(p.Equipo) > 100 {
		return errors.New("la persona necesita un nombre (hasta 100 caracteres)")
	}
	return nil
}

func ValidarTema(t *Tema) error {
	t.Nombre = strings.TrimSpace(t.Nombre)
	if t.Nombre == "" || len(t.Nombre) > 100 || len(t.Descripcion) > 1000 {
		return errors.New("el tema necesita un nombre (hasta 100 caracteres)")
	}
	ok := false
	for _, x := range Tipos {
		ok = ok || x == t.Tipo
	}
	if !ok {
		return errors.New("tipo inválido: sistema, tecnologia o proceso")
	}
	if t.Criticidad < 1 || t.Criticidad > 3 {
		return errors.New("la criticidad va de 1 (baja) a 3 (alta)")
	}
	return nil
}

func ValidarAusencia(a *Ausencia) error {
	a.Motivo = strings.TrimSpace(a.Motivo)
	d1, e1 := time.Parse("2006-01-02", a.Desde)
	d2, e2 := time.Parse("2006-01-02", a.Hasta)
	if e1 != nil || e2 != nil || d2.Before(d1) {
		return errors.New("fechas inválidas (AAAA-MM-DD, desde ≤ hasta)")
	}
	if d2.Sub(d1) > 366*24*time.Hour {
		return errors.New("una ausencia no puede superar un año")
	}
	if len(a.Motivo) > 100 {
		return errors.New("motivo demasiado largo")
	}
	return nil
}
