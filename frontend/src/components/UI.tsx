import type { Riesgo } from "../types";

export const NIVEL = ["No lo conoce", "Básico (con ayuda)", "Autónomo", "Referente (puede enseñar)"];
export const NIVEL_CORTO = ["—", "básico", "autónomo", "referente"];
export const CRIT = ["", "baja", "media", "alta"];
export const TIPO: Record<string, string> = { sistema: "Sistema", tecnologia: "Tecnología", proceso: "Proceso" };

const RISK: Record<Riesgo, { label: string; icon: string; cls: string }> = {
  CRITICO: { label: "Crítico", icon: "✖", cls: "rk-critico" },
  ALTO: { label: "Alto", icon: "▲", cls: "rk-alto" },
  MEDIO: { label: "Medio", icon: "◆", cls: "rk-medio" },
  OK: { label: "Cubierto", icon: "✔", cls: "rk-ok" },
};

// Estado de riesgo: siempre ícono + texto.
export function RiskBadge({ r }: { r: Riesgo }) {
  const x = RISK[r];
  return <span className={`badge ${x.cls}`}><span aria-hidden="true">{x.icon}</span> {x.label}</span>;
}

// Leyenda de la escala de niveles (rampa secuencial de un solo tono).
export function LevelLegend() {
  return (
    <div className="legend" aria-label="Escala de niveles">
      {[0, 1, 2, 3].map((n) => (
        <span key={n} className="legend-item"><span className={`cell-swatch lv${n}`}>{n || ""}</span> {NIVEL[n]}</span>
      ))}
      <span className="legend-item"><span className="cell-swatch lv0">★</span> quiere aprenderlo</span>
    </div>
  );
}
