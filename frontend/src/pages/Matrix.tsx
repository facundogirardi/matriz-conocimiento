import { useState } from "react";
import { api } from "../api";
import type { Ctx } from "../App";
import type { Nivel } from "../types";
import { CRIT, LevelLegend, NIVEL, RiskBadge, TIPO } from "../components/UI";

export default function MatrixPage({ m, a, canEdit, reload, config }: Ctx) {
  const [open, setOpen] = useState<string | null>(null); // "persona|tema"
  const [error, setError] = useState("");
  const [team, setTeam] = useState("");

  const lk = new Map(m.niveles.map((n) => [`${n.persona}|${n.tema}`, n]));
  const cov = new Map(a.coberturas.map((c) => [c.tema.id, c]));
  const teams = [...new Set(m.personas.map((p) => p.equipo).filter(Boolean))].sort();
  const people = m.personas.filter((p) => !team || p.equipo === team).sort((x, y) => Number(y.activa) - Number(x.activa) || x.equipo.localeCompare(y.equipo) || x.nombre.localeCompare(y.nombre));

  async function save(n: Nivel) {
    setError("");
    try {
      await api.put("/api/niveles", n);
      setOpen(null);
      reload();
    } catch (e) {
      setError((e as Error).message);
    }
  }

  if (!m.temas.length || !m.personas.length) {
    return <div className="card"><h1>Matriz vacía</h1><p>Cargá personas y temas en <a href="#/configurar">Personas y temas</a>, o importá un CSV.</p></div>;
  }

  return (
    <section>
      <div className="page-head">
        <div>
          <h1>Matriz de conocimiento</h1>
          <p className="small muted">
            {a.resumen.personas} personas · {a.resumen.temas} temas · {a.resumen.criticos_cubiertos} de {a.resumen.criticos} temas de criticidad alta bien cubiertos
            {!canEdit && !config.solo_lectura && " · ingresá la clave de edición para modificar"}
          </p>
        </div>
        <div className="actions">
          {teams.length > 1 && (
            <select value={team} onChange={(e) => setTeam(e.target.value)} aria-label="Equipo">
              <option value="">Todos los equipos</option>
              {teams.map((t) => <option key={t}>{t}</option>)}
            </select>
          )}
          <a className="button" href="/api/matriz.csv">Exportar CSV</a>
        </div>
      </div>
      <LevelLegend />
      {error && <p className="error">{error}</p>}
      <div className="card table-wrap matrix-wrap">
        <table className="matrix">
          <thead>
            <tr>
              <th className="corner">Persona</th>
              {m.temas.map((t) => (
                <th key={t.id} className="vhead" title={`${TIPO[t.tipo]} · criticidad ${CRIT[t.criticidad]}${t.descripcion ? ` · ${t.descripcion}` : ""}`}>
                  <span>{t.nombre}</span>
                  <i className={`crit c${t.criticidad}`} aria-label={`criticidad ${CRIT[t.criticidad]}`}>{"●".repeat(t.criticidad)}</i>
                </th>
              ))}
            </tr>
          </thead>
          <tbody>
            {people.map((p) => (
              <tr key={p.id} className={p.activa ? "" : "inactive"}>
                <th className="rowhead">{p.nombre}<span className="muted small"> {p.equipo}{!p.activa && " · inactiva"}</span></th>
                {m.temas.map((t) => {
                  const key = `${p.id}|${t.id}`;
                  const n = lk.get(key) ?? { persona: p.id, tema: t.id, nivel: 0, interes: false };
                  return (
                    <td key={t.id} className="cellwrap">
                      <button
                        className={`cell lv${n.nivel}`}
                        disabled={!canEdit}
                        onClick={() => setOpen(open === key ? null : key)}
                        title={`${p.nombre} · ${t.nombre}: ${NIVEL[n.nivel]}${n.interes ? " · quiere aprenderlo" : ""}`}
                        aria-label={`${p.nombre}, ${t.nombre}: ${NIVEL[n.nivel]}${n.interes ? ", quiere aprenderlo" : ""}`}
                      >
                        {n.nivel || ""}{n.interes && <sup>★</sup>}
                      </button>
                      {open === key && (
                        <div className="pop" role="dialog" aria-label="Cambiar nivel">
                          <div className="small strong">{p.nombre} · {t.nombre}</div>
                          {[0, 1, 2, 3].map((v) => (
                            <button key={v} className={`pop-opt ${n.nivel === v ? "sel" : ""}`} onClick={() => save({ ...n, nivel: v })}>
                              <span className={`cell-swatch lv${v}`}>{v || ""}</span> {NIVEL[v]}
                            </button>
                          ))}
                          <label className="check small"><input type="checkbox" checked={n.interes} onChange={(e) => save({ ...n, interes: e.target.checked })} /> Quiere aprenderlo</label>
                          <button className="link small" onClick={() => setOpen(null)}>Cerrar</button>
                        </div>
                      )}
                    </td>
                  );
                })}
              </tr>
            ))}
          </tbody>
          <tfoot>
            <tr>
              <th className="rowhead">Autónomos / objetivo</th>
              {m.temas.map((t) => {
                const c = cov.get(t.id);
                return <td key={t.id} className="foot" title={c?.motivo || "cubierto"}>{c ? `${c.autonomos.length}/${c.objetivo}` : ""}</td>;
              })}
            </tr>
            <tr>
              <th className="rowhead">Riesgo</th>
              {m.temas.map((t) => {
                const c = cov.get(t.id);
                return <td key={t.id} className="foot">{c && <RiskBadge r={c.riesgo} />}</td>;
              })}
            </tr>
          </tfoot>
        </table>
      </div>
      <p className="small muted">Los riesgos cuentan solo a las personas activas. Objetivo: 3 personas autónomas en temas de criticidad alta, 2 en el resto. Criticidad: ● baja, ●● media, ●●● alta.</p>
    </section>
  );
}
