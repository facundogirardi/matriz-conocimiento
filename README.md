# matriz-conocimiento

Matriz de conocimiento del equipo mainframe: **quién sabe qué**, qué temas dependen de una sola persona y qué pasa cuando alguien se va de vacaciones.

- **Matriz** personas × temas (sistemas, tecnologías y procesos como el cierre diario o la guardia batch), con niveles 0 a 3: no lo conoce, básico, autónomo, referente. Se marca también quién **quiere aprender** cada tema.
- **Riesgo por tema** según cuántas personas lo resuelven solas, en función de su criticidad. El objetivo es 3 personas autónomas en los temas de criticidad alta y 2 en el resto:
  - ✖ **crítico**: nadie autónomo;
  - ▲ **alto**: depende de una sola persona (criticidad media o alta);
  - ◆ **medio**: por debajo del objetivo, o sin nadie que pueda enseñarlo.
- **Personas clave**: las que son las únicas autónomas en uno o más temas.
- **Ausencias**: con las vacaciones y licencias cargadas, muestra los períodos de los próximos 90 días en que un tema importante queda sin nadie, y quién falta. Además permite simular "¿qué pasa si falta…?".
- **Plan de capacitación**: para cada tema en riesgo propone quién aprende (primero quienes ya tienen base o interés) y quién enseña, sin cargar a un mentor con más de 2 personas. Si el mentor está lleno, o si nadie del equipo lo puede enseñar, lo indica.
- **CSV** para cargar la matriz desde una planilla y para exportarla.

Backend en Go, sin dependencias externas. Front en React + TypeScript.

## Probarlo

```bash
cd frontend && npm ci && npm run build && cd ..
cd backend && DEMO=true DATA_FILE=- go run ./cmd/server     # http://127.0.0.1:8080
```

La demo trae un equipo ficticio de 8 personas y 14 temas, con un referente que concentra el cierre de mes y la contabilidad, y sus vacaciones cargadas.

## Cargar el equipo real

Lo más rápido es una planilla exportada como CSV, separada por `;`:

```
persona;equipo;Natural;Adabas / Predict;JCL y utilitarios;Cuentas;Cierre de mes
Nombre Apellido;Batch;3;2;3;2;1*
Otra Persona;Online;2;1;1;3;0
```

Cada celda va de 0 a 3; con `*` al final significa que quiere aprenderlo. Los temas nuevos se crean con criticidad media: después ajustá tipo y criticidad en **Personas y temas**. Volver a importar actualiza los niveles sin borrar nada.

Sugerencia: que cada persona se autoevalúe y después lo revise el líder. La matriz sirve para planificar, no para evaluar desempeño.

## Configuración

| Variable | Para qué |
|---|---|
| `HOST`, `PORT` | Dónde escucha. Por defecto `127.0.0.1:8080`. |
| `DATA_FILE` | Archivo de datos (`data/matriz.json`). `-` = solo memoria. |
| `EDIT_TOKEN` | Si está definida (mínimo 12 caracteres), para modificar hay que ingresar esta clave. Ver es libre. |
| `READ_ONLY=true` | Nadie puede modificar (por ejemplo, una copia publicada para consulta). |
| `DEMO=true` | Carga la demo si la matriz está vacía. |

## Privacidad y seguridad

- La matriz y las ausencias son **información sobre personas**: compartila solo con quien la necesita para planificar. **No tiene login**: por defecto escucha solo en `127.0.0.1`. Para compartirla, ponela detrás de un proxy con autenticación corporativa y definí `EDIT_TOKEN`.
- No hace falta cargar el motivo de las ausencias (y es mejor no poner datos de salud): para el cálculo alcanza con las fechas.
- El archivo de datos se graba con permisos `0600`. No se envía nada a servicios externos.
- Toda modificación exige el header `X-Matriz` (protección CSRF) y, si está definida, la clave de edición. El CSV exportado neutraliza fórmulas para Excel.

## Docker

```bash
docker build -t matriz-conocimiento .
docker run -p 8080:8080 -v matriz-datos:/data -e EDIT_TOKEN='una-clave-larga' matriz-conocimiento
```

En la imagen escucha en todas las interfaces: no la expongas sin un proxy con autenticación.

## Desarrollo

```bash
cd backend && go vet ./... && go test ./...
cd frontend && npm run dev      # con el backend en :8080
```

Licencia MIT.
