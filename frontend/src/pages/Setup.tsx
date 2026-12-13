import { useState } from "react";
import { api } from "../api";
import type { Ctx } from "../App";
import type { Persona, Tema } from "../types";
import { CRIT, TIPO } from "../components/UI";

export default function SetupPage({ m, canEdit, reload }: Ctx) {
  const [p, setP] = useState<Persona>({ id: "", nombre: "", equipo: "", activa: true });
  const [t, setT] = useState<Tema>({ id: "", nombre: "", tipo: "sistema", criticidad: 2 });
  const [msg, setMsg] = useState("");
  const [error, setError] = useState("");

  async function run(fn: () => Promise<unknown>, ok: string) {
    setError(""); setMsg("");
    try { await fn(); setMsg(ok); reload(); } catch (e) { setError((e as Error).message); }
  }

  const savePersona = () => run(async () => {
    if (p.id) await api.put(`/api/personas/${p.id}`, p); else await api.post("/api/personas", p);
    setP({ id: "", nombre: "", equipo: "", activa: true });
  }, "Persona guardada.");
  const saveTema = () => run(async () => {
    if (t.id) await api.put(`/api/temas/${t.id}`, t); else await api.post("/api/temas", t);
    setT({ id: "", nombre: "", tipo: "sistema", criticidad: 2 });
  }, "Tema guardado.");

  async function importCSV(file: File | undefined) {
    if (!file) return;
    if (file.size > 2 << 20) { setError("El archivo supera 2 MB."); return; }
    const text = await file.text();
    run(async () => {
      const r = await api.postText<{ personas_nuevas: number; niveles: number }>("/api/matriz.csv", text);
      setMsg(`Importado: ${r.niveles} niveles, ${r.personas_nuevas} personas nuevas.`);
    }, "");
  }

  return (
    <section>
      <h1>Personas y temas</h1>
      {!canEdit && <p className="muted">Solo lectura. Para modificar, ingresá la clave de edición arriba a la derecha.</p>}
      {msg && <p className="ok-text">✔ {msg}</p>}
      {error && <p className="error">{error}</p>}
      <div className="cols-2">
        <div className="card">
          <h2>Personas ({m.personas.length})</h2>
          <table>
            <thead><tr><th>Nombre</th><th>Equipo</th><th>Estado</th><th></th></tr></thead>
            <tbody>{m.personas.map((x) => (
              <tr key={x.id}>
                <td>{x.nombre}</td><td>{x.equipo}</td><td>{x.activa ? "activa" : <span className="muted">inactiva</span>}</td>
                <td className="nowrap">{canEdit && <>
                  <button className="link" onClick={() => setP(x)}>Editar</button>
                  <button className="link danger" onClick={() => confirm(`¿Borrar a ${x.nombre} y todos sus niveles? Si se fue del equipo, alcanza con marcarla inactiva.`) && run(() => api.del(`/api/personas/${x.id}`), "Persona borrada.")}>Borrar</button>
                </>}</td>
              </tr>
            ))}</tbody>
          </table>
          {canEdit && (
            <div className="row">
              <label>Nombre<input value={p.nombre} onChange={(e) => setP({ ...p, nombre: e.target.value })} /></label>
              <label>Equipo<input value={p.equipo} onChange={(e) => setP({ ...p, equipo: e.target.value })} /></label>
              <label className="narrow check"><input type="checkbox" checked={p.activa} onChange={(e) => setP({ ...p, activa: e.target.checked })} /> activa</label>
              <button className="primary" disabled={!p.nombre.trim()} onClick={savePersona}>{p.id ? "Guardar" : "Agregar"}</button>
              {p.id && <button onClick={() => setP({ id: "", nombre: "", equipo: "", activa: true })}>Cancelar</button>}
            </div>
          )}
        </div>
        <div className="card">
          <h2>Temas ({m.temas.length})</h2>
          <table>
            <thead><tr><th>Tema</th><th>Tipo</th><th>Criticidad</th><th></th></tr></thead>
            <tbody>{m.temas.map((x) => (
              <tr key={x.id}>
                <td>{x.nombre}</td><td>{TIPO[x.tipo]}</td><td>{CRIT[x.criticidad]}</td>
                <td className="nowrap">{canEdit && <>
                  <button className="link" onClick={() => setT(x)}>Editar</button>
                  <button className="link danger" onClick={() => confirm(`¿Borrar el tema ${x.nombre} y todos sus niveles?`) && run(() => api.del(`/api/temas/${x.id}`), "Tema borrado.")}>Borrar</button>
                </>}</td>
              </tr>
            ))}</tbody>
          </table>
          {canEdit && (
            <div className="row">
              <label>Nombre<input value={t.nombre} onChange={(e) => setT({ ...t, nombre: e.target.value })} placeholder="Cierre de mes" /></label>
              <label className="narrow">Tipo<select value={t.tipo} onChange={(e) => setT({ ...t, tipo: e.target.value as Tema["tipo"] })}>{Object.entries(TIPO).map(([k, v]) => <option key={k} value={k}>{v}</option>)}</select></label>
              <label className="narrow">Criticidad<select value={t.criticidad} onChange={(e) => setT({ ...t, criticidad: Number(e.target.value) as Tema["criticidad"] })}><option value={1}>baja</option><option value={2}>media</option><option value={3}>alta</option></select></label>
              <button className="primary" disabled={!t.nombre.trim()} onClick={saveTema}>{t.id ? "Guardar" : "Agregar"}</button>
              {t.id && <button onClick={() => setT({ id: "", nombre: "", tipo: "sistema", criticidad: 2 })}>Cancelar</button>}
            </div>
          )}
        </div>
      </div>

      <div className="card">
        <h2>Importar / exportar</h2>
        <p className="small">
          Formato CSV separado por <span className="mono">;</span>: <span className="mono">persona;equipo;Tema 1;Tema 2;…</span> y una fila por persona con el nivel de 0 a 3
          (con <span className="mono">*</span> al final si quiere aprenderlo, por ejemplo <span className="mono">1*</span>). Los temas y personas que no existen se crean;
          los niveles existentes se actualizan.
        </p>
        <div className="row">
          <a className="button" href="/api/matriz.csv">Exportar CSV</a>
          {canEdit && <label className="narrow">Importar CSV<input type="file" accept=".csv,text/csv" onChange={(e) => importCSV(e.target.files?.[0])} /></label>}
        </div>
      </div>
    </section>
  );
}
