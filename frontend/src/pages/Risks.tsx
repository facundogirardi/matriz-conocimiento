import type { Ctx } from "../App";
import { CRIT, NIVEL_CORTO, RiskBadge, TIPO } from "../components/UI";

export default function RisksPage({ a, name }: Ctx) {
  const r = a.resumen;
  const list = (ids: string[]) => (ids.length ? ids.map(name).join(", ") : <span className="muted">nadie</span>);
  return (
    <section>
      <h1>Riesgos y capacitación</h1>
      <div className="tiles">
        <div className="tile t-fail"><span>✖ Sin nadie autónomo</span><b>{r.por_riesgo.CRITICO}</b></div>
        <div className="tile t-fail"><span>▲ Dependen de una persona</span><b>{r.por_riesgo.ALTO}</b></div>
        <div className="tile"><span>◆ Debajo del objetivo</span><b>{r.por_riesgo.MEDIO}</b></div>
        <div className="tile t-ok"><span>✔ Cubiertos</span><b>{r.por_riesgo.OK}</b></div>
        <div className="tile"><span>Autónomos por tema (promedio)</span><b>{r.factor_bus_medio.toFixed(1)}</b></div>
      </div>

      {a.clave.length > 0 && (
        <div className="card">
          <h2>Personas clave</h2>
          <p className="small muted">Son las únicas que resuelven solas estos temas. Si faltan (vacaciones, licencia, rotación), nadie los cubre. Conviene que documenten y que formen a alguien, sin cargarlas con todo a la vez.</p>
          <table>
            <thead><tr><th>Persona</th><th>Única autónoma en</th></tr></thead>
            <tbody>{a.clave.map((k) => (
              <tr key={k.persona}>
                <td className="strong nowrap">{name(k.persona)}</td>
                <td>{k.temas.map((t) => a.coberturas.find((c) => c.tema.id === t)?.tema.nombre ?? t).join(", ")}</td>
              </tr>
            ))}</tbody>
          </table>
        </div>
      )}

      <div className="card">
        <h2>Plan de capacitación sugerido</h2>
        <p className="small muted">Primero los temas más expuestos. Para aprender se elige a quien ya tiene base o mostró interés; cada mentor tiene como máximo 2 personas a cargo, para no sobrecargar a las personas clave.</p>
        {a.sugerencias.length === 0 ? <p className="muted small">No hay sugerencias: todos los temas están cubiertos.</p> : (
          <table>
            <thead><tr><th>#</th><th>Tema</th><th>Aprende</th><th>Enseña</th><th>Por qué</th></tr></thead>
            <tbody>{a.sugerencias.map((s) => (
              <tr key={`${s.tema.id}-${s.aprendiz}`}>
                <td className="num">{s.prioridad}</td>
                <td className="nowrap"><b>{s.tema.nombre}</b><div className="muted small">criticidad {CRIT[s.tema.criticidad]}</div></td>
                <td className="nowrap">{name(s.aprendiz)}<div className="muted small">hoy: {NIVEL_CORTO[s.nivel_actual]}{s.interes && " · ★ quiere aprenderlo"}</div></td>
                <td className="nowrap">{s.mentor ? name(s.mentor) : s.mentor_ocupado ? <span className="pending">{name(s.mentor_ocupado)}, cuando se libere</span> : <span className="pending">sin mentor interno</span>}</td>
                <td className="small">{s.motivo}</td>
              </tr>
            ))}</tbody>
          </table>
        )}
      </div>

      <div className="card table-wrap">
        <h2>Cobertura por tema</h2>
        <table>
          <thead><tr><th>Tema</th><th>Riesgo</th><th className="num">Autónomos</th><th>Quiénes</th><th>Con base (nivel 1)</th></tr></thead>
          <tbody>{a.coberturas.map((c) => (
            <tr key={c.tema.id}>
              <td className="nowrap"><b>{c.tema.nombre}</b><div className="muted small">{TIPO[c.tema.tipo]} · criticidad {CRIT[c.tema.criticidad]}</div></td>
              <td className="nowrap"><RiskBadge r={c.riesgo} />{c.motivo && <div className="muted small">{c.motivo}</div>}</td>
              <td className="num">{c.autonomos.length} / {c.objetivo}</td>
              <td className="small">{list(c.autonomos)}</td>
              <td className="small">{list(c.aprendices)}</td>
            </tr>
          ))}</tbody>
        </table>
      </div>
    </section>
  );
}
