import { useEffect, useState } from "react";
import { api, fmtDay } from "../api";
import type { Ctx } from "../App";
import type { Analisis } from "../types";
import { RiskBadge } from "../components/UI";

export default function SimulatorPage({ m, a, canEdit, reload, name }: Ctx) {
  const [absent, setAbsent] = useState<Set<string>>(new Set());
  const [date, setDate] = useState("");
  const [sim, setSim] = useState<Analisis | null>(null);
  const [f, setF] = useState({ persona: "", desde: "", hasta: "", motivo: "" });
  const [error, setError] = useState("");

  useEffect(() => {
    if (!absent.size && !date) { setSim(null); return; }
    const p = new URLSearchParams();
    if (absent.size) p.set("ausentes", [...absent].join(","));
    if (date) p.set("fecha", date);
    api.get<Analisis>(`/api/analisis?${p}`).then(setSim).catch((e: Error) => setError(e.message));
  }, [absent, date]);

  const toggle = (id: string) => {
    const s = new Set(absent);
    if (s.has(id)) s.delete(id); else s.add(id);
    setAbsent(s);
  };

  async function add() {
    setError("");
    try { await api.post("/api/ausencias", f); setF({ persona: "", desde: "", hasta: "", motivo: "" }); reload(); }
    catch (e) { setError((e as Error).message); }
  }
  async function del(id: string) {
    try { await api.del(`/api/ausencias/${id}`); reload(); } catch (e) { setError((e as Error).message); }
  }

  const active = m.personas.filter((p) => p.activa);
  const upcoming = [...m.ausencias].filter((x) => x.hasta >= a.hoy).sort((x, y) => x.desde.localeCompare(y.desde));

  return (
    <section>
      <h1>Ausencias</h1>

      <div className="card">
        <h2>Próximos 90 días: temas que quedan sin nadie</h2>
        <p className="small muted">Según las ausencias cargadas, períodos en los que un tema de criticidad media o alta no tiene a nadie autónomo presente.</p>
        {a.calendario.length === 0 ? <p className="ok-text small">✔ Con las ausencias planificadas, ningún tema importante queda descubierto.</p> : (
          <table>
            <thead><tr><th>Desde</th><th>Hasta</th><th>Tema</th><th>Ausentes que lo cubren</th></tr></thead>
            <tbody>{a.calendario.map((h, i) => (
              <tr key={i}>
                <td className="nowrap">{fmtDay(h.desde)}</td><td className="nowrap">{fmtDay(h.hasta)}</td>
                <td><RiskBadge r="CRITICO" /> <b>{h.tema.nombre}</b></td>
                <td className="small">{h.ausentes.map(name).join(", ")}</td>
              </tr>
            ))}</tbody>
          </table>
        )}
      </div>

      <div className="card">
        <h2>¿Qué pasa si falta…?</h2>
        <p className="small muted">Marcá personas (o elegí un día para tomar las ausencias cargadas) y mirá qué temas pierden cobertura.</p>
        <div className="chips">
          {active.map((p) => (
            <label key={p.id} className={`chip ${absent.has(p.id) ? "on" : ""}`}>
              <input type="checkbox" checked={absent.has(p.id)} onChange={() => toggle(p.id)} /> {p.nombre}
            </label>
          ))}
        </div>
        <div className="row">
          <label className="narrow">O el día<input type="date" value={date} onChange={(e) => setDate(e.target.value)} /></label>
          {(absent.size > 0 || date) && <button onClick={() => { setAbsent(new Set()); setDate(""); }}>Limpiar</button>}
        </div>
        {sim && (
          sim.simulacion.length === 0 ? <p className="ok-text small">✔ Ningún tema pierde personas autónomas{sim.ausentes.length ? ` (ausentes: ${sim.ausentes.map(name).join(", ")})` : ""}.</p> : (
            <>
              {date && <p className="small">Ausentes ese día: {sim.ausentes.length ? sim.ausentes.map(name).join(", ") : "nadie"}{absent.size > 0 && " (más las personas marcadas)"}</p>}
              <table>
                <thead><tr><th>Tema</th><th className="num">Autónomos hoy</th><th className="num">Quedarían</th><th>Riesgo</th><th>Quién queda</th></tr></thead>
                <tbody>{sim.simulacion.map((s) => (
                  <tr key={s.tema.id}>
                    <td><b>{s.tema.nombre}</b></td><td className="num">{s.antes}</td><td className="num strong">{s.despues}</td>
                    <td><RiskBadge r={s.riesgo} /></td><td className="small">{s.quedan.length ? s.quedan.map(name).join(", ") : <span className="bad-text">nadie</span>}</td>
                  </tr>
                ))}</tbody>
              </table>
            </>
          )
        )}
      </div>

      <div className="card">
        <h2>Ausencias cargadas</h2>
        {upcoming.length === 0 ? <p className="muted small">No hay ausencias próximas.</p> : (
          <table>
            <thead><tr><th>Persona</th><th>Desde</th><th>Hasta</th><th>Motivo</th><th></th></tr></thead>
            <tbody>{upcoming.map((x) => (
              <tr key={x.id}><td>{name(x.persona)}</td><td>{fmtDay(x.desde)}</td><td>{fmtDay(x.hasta)}</td><td>{x.motivo}</td>
                <td>{canEdit && <button className="link danger" onClick={() => del(x.id)}>Quitar</button>}</td></tr>
            ))}</tbody>
          </table>
        )}
        {canEdit && (
          <div className="row">
            <label>Persona<select value={f.persona} onChange={(e) => setF({ ...f, persona: e.target.value })}><option value="">—</option>{active.map((p) => <option key={p.id} value={p.id}>{p.nombre}</option>)}</select></label>
            <label className="narrow">Desde<input type="date" value={f.desde} onChange={(e) => setF({ ...f, desde: e.target.value })} /></label>
            <label className="narrow">Hasta<input type="date" value={f.hasta} onChange={(e) => setF({ ...f, hasta: e.target.value })} /></label>
            <label>Motivo<input value={f.motivo} onChange={(e) => setF({ ...f, motivo: e.target.value })} placeholder="Vacaciones" /></label>
            <button className="primary" disabled={!f.persona || !f.desde || !f.hasta} onClick={add}>Agregar</button>
          </div>
        )}
        <p className="small muted">Para el cálculo alcanza con saber que la persona no está: no hace falta registrar el motivo.</p>
        {error && <p className="error">{error}</p>}
      </div>
    </section>
  );
}
