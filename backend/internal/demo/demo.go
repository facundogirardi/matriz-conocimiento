// Package demo carga un equipo y una matriz ficticios.
package demo

import (
	"strings"
	"time"

	"matriz-conocimiento/internal/model"
	"matriz-conocimiento/internal/store"
)

var temas = []model.Tema{
	{Nombre: "Natural", Tipo: "tecnologia", Criticidad: 3},
	{Nombre: "Adabas / Predict", Tipo: "tecnologia", Criticidad: 2},
	{Nombre: "JCL y utilitarios", Tipo: "tecnologia", Criticidad: 3},
	{Nombre: "Planificador batch", Tipo: "tecnologia", Criticidad: 2},
	{Nombre: "Zowe / z/OSMF", Tipo: "tecnologia", Criticidad: 1},
	{Nombre: "Cuentas", Tipo: "sistema", Criticidad: 3},
	{Nombre: "Clientes", Tipo: "sistema", Criticidad: 3},
	{Nombre: "Préstamos", Tipo: "sistema", Criticidad: 2},
	{Nombre: "Contabilidad", Tipo: "sistema", Criticidad: 3},
	{Nombre: "Marketing", Tipo: "sistema", Criticidad: 1},
	{Nombre: "Cierre diario", Tipo: "proceso", Criticidad: 3},
	{Nombre: "Cierre de mes", Tipo: "proceso", Criticidad: 3},
	{Nombre: "Interfaces MQ", Tipo: "proceso", Criticidad: 2},
	{Nombre: "Guardia batch", Tipo: "proceso", Criticidad: 3},
}

// Una fila por persona, una columna por tema (en el orden de arriba). "*" = interés.
var personas = []struct {
	nombre, equipo, niveles string
}{
	{"Roberto Paz", "Batch", "3 3 3 3 1 3 2 3 3 1 3 3 3 3"},
	{"Ana López", "Online", "3 2 2 1 2 2 3 1 1 0 1 1 2 2"},
	{"Lucía Ferreyra", "Online", "2 1 1 0 3 3 2 0 0 2 0 0 1* 1"},
	{"Martín Sosa", "Batch", "2 1 2 2 1 1 1 2 1* 1 2 1* 0 2"},
	{"Diego Ramos", "Operaciones", "1 0 3 3 1 0 0 0 0 0 2 1 1 3"},
	{"Sofía Herrera", "Batch", "1 0 1 1* 2 1 0 1* 0* 0 1 0 0 1"},
	{"Pablo Giménez", "Online", "2 1 1 0 1 1 2 1 0 3 0 0 0 0"},
	{"Valeria Núñez", "Batch", "1* 0* 1 0 2 0 0 0 0 0 0* 0 0 0*"},
}

// Seed carga la demo si la matriz está vacía.
func Seed(s *store.Store, now time.Time) error {
	if !s.Empty() {
		return nil
	}
	var ids []string
	for _, t := range temas {
		t, err := s.PutTema(t)
		if err != nil {
			return err
		}
		ids = append(ids, t.ID)
	}
	pids := map[string]string{}
	for _, p := range personas {
		pp, err := s.PutPersona(model.Persona{Nombre: p.nombre, Equipo: p.equipo, Activa: true})
		if err != nil {
			return err
		}
		pids[p.nombre] = pp.ID
		for j, v := range strings.Fields(p.niveles) {
			n := model.Nivel{Persona: pp.ID, Tema: ids[j], Nivel: int(v[0] - '0'), Interes: strings.HasSuffix(v, "*")}
			if _, err := s.SetNivel(n, now); err != nil {
				return err
			}
		}
	}
	day := func(d int) string { return now.AddDate(0, 0, d).Format("2006-01-02") }
	for _, a := range []model.Ausencia{
		{Persona: pids["Roberto Paz"], Desde: day(12), Hasta: day(26), Motivo: "Vacaciones"},
		{Persona: pids["Diego Ramos"], Desde: day(19), Hasta: day(23), Motivo: "Curso"},
		{Persona: pids["Ana López"], Desde: day(40), Hasta: day(70), Motivo: "Licencia"},
	} {
		if _, err := s.AddAusencia(a); err != nil {
			return err
		}
	}
	return nil
}
