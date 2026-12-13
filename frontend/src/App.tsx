import { useCallback, useEffect, useState } from "react";
import { api, getToken, setToken } from "./api";
import type { Analisis, Config, Matriz } from "./types";
import MatrixPage from "./pages/Matrix";
import RisksPage from "./pages/Risks";
import SimulatorPage from "./pages/Simulator";
import SetupPage from "./pages/Setup";

function useHash() {
  const [hash, setHash] = useState(location.hash || "#/");
  useEffect(() => {
    const on = () => setHash(location.hash || "#/");
    addEventListener("hashchange", on);
    return () => removeEventListener("hashchange", on);
  }, []);
  return hash;
}

export interface Ctx {
  m: Matriz;
  a: Analisis;
  config: Config;
  canEdit: boolean;
  reload: () => void;
  name: (id: string) => string;
}

export default function App() {
  const hash = useHash();
  const [config, setConfig] = useState<Config | null>(null);
  const [m, setM] = useState<Matriz | null>(null);
  const [a, setA] = useState<Analisis | null>(null);
  const [error, setError] = useState("");
  const [token, setTok] = useState(getToken());

  const reload = useCallback(() => {
    Promise.all([api.get<Matriz>("/api/matriz"), api.get<Analisis>("/api/analisis")])
      .then(([mm, aa]) => { setM(mm); setA(aa); })
      .catch((e: Error) => setError(e.message));
  }, []);

  useEffect(() => {
    api.get<Config>("/api/config").then(setConfig).catch((e: Error) => setError(e.message));
    reload();
  }, [reload]);

  if (error) return <p className="error content">{error}</p>;
  if (!config || !m || !a) return <p className="muted content">Cargando…</p>;

  const canEdit = !config.solo_lectura && (!config.requiere_clave || token !== "");
  const names = new Map(m.personas.map((p) => [p.id, p.nombre]));
  const ctx: Ctx = { m, a, config, canEdit, reload, name: (id) => names.get(id) ?? id };
  const route = hash.slice(2).split("/")[0];
  const tab = (href: string, label: string, r: string) => <a className={`tab ${route === r ? "active" : ""}`} href={href}>{label}</a>;
  const risky = a.resumen.por_riesgo.CRITICO + a.resumen.por_riesgo.ALTO;

  return (
    <>
      <header className="topbar">
        <a className="brand" href="#/"><span className="brand-mark">🧭</span> matriz-conocimiento</a>
        <nav className="nav">
          {tab("#/", "Matriz", "")}
          {tab("#/riesgos", `Riesgos y capacitación${risky ? ` (${risky})` : ""}`, "riesgos")}
          {tab("#/simulador", "Ausencias", "simulador")}
          {tab("#/configurar", "Personas y temas", "configurar")}
        </nav>
        <div className="who small">
          {config.solo_lectura ? <span className="env">Solo lectura</span>
            : config.requiere_clave && (token
              ? <><span className="env">Edición habilitada</span> <button className="link" onClick={() => { setToken(""); setTok(""); }}>Bloquear</button></>
              : <form onSubmit={(e) => { e.preventDefault(); const v = (e.currentTarget.elements.namedItem("k") as HTMLInputElement).value; setToken(v); setTok(v); }}>
                  <input name="k" type="password" placeholder="Clave de edición" aria-label="Clave de edición" /> <button>Editar</button>
                </form>)}
        </div>
      </header>
      <main className="content">
        {route === "riesgos" ? <RisksPage {...ctx} />
          : route === "simulador" ? <SimulatorPage {...ctx} />
          : route === "configurar" ? <SetupPage {...ctx} />
          : <MatrixPage {...ctx} />}
      </main>
    </>
  );
}
