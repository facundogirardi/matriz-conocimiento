export interface Persona { id: string; nombre: string; equipo: string; activa: boolean }
export interface Tema { id: string; nombre: string; tipo: "sistema" | "tecnologia" | "proceso"; criticidad: 1 | 2 | 3; descripcion?: string }
export interface Nivel { persona: string; tema: string; nivel: number; interes: boolean; actualizado?: string }
export interface Ausencia { id: string; persona: string; desde: string; hasta: string; motivo: string }
export interface Matriz { personas: Persona[]; temas: Tema[]; niveles: Nivel[]; ausencias: Ausencia[] }

export type Riesgo = "CRITICO" | "ALTO" | "MEDIO" | "OK";

export interface Cobertura { tema: Tema; autonomos: string[]; referentes: string[]; aprendices: string[]; objetivo: number; riesgo: Riesgo; motivo: string }
export interface Clave { persona: string; temas: string[]; peso: number }
export interface Impacto { tema: Tema; antes: number; despues: number; riesgo: Riesgo; quedan: string[] }
export interface Hueco { tema: Tema; desde: string; hasta: string; ausentes: string[] }
export interface Sugerencia { tema: Tema; aprendiz: string; nivel_actual: number; interes: boolean; mentor?: string; mentor_ocupado?: string; prioridad: number; motivo: string }

export interface Analisis {
  resumen: { temas: number; personas: number; por_riesgo: Record<Riesgo, number>; criticos_cubiertos: number; criticos: number; factor_bus_medio: number };
  coberturas: Cobertura[];
  clave: Clave[];
  simulacion: Impacto[];
  ausentes: string[];
  calendario: Hueco[];
  sugerencias: Sugerencia[];
  hoy: string;
}

export interface Config { solo_lectura: boolean; requiere_clave: boolean; tipos: string[]; niveles: Record<string, string> }
