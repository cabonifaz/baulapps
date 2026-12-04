# Manual del baúl

## Qué es

El baúl es la pantalla principal de cada persona: reúne las aplicaciones de su organización y le
dice en cuáles tiene acceso y con qué rol. Desde ahí abre cada aplicación sin volver a escribir su
contraseña.

## Quién lo usa

| Rol | Qué puede hacer |
|---|---|
| Usuario | Ver sus aplicaciones, filtrarlas, buscarlas y abrirlas |
| Administrador del tenant | Lo anterior, y decidir qué aplicaciones se ven en el baúl de su organización, en qué orden y con qué nombre |

## Pantallas

### Inicio (el baúl)

- **Cómo llegar:** Inicio
- **Qué muestra:** el baúl con dos compartimentos. **Con acceso**: aplicaciones donde la persona está
  registrada, con su rol. **Sin acceso**: aplicaciones de la organización donde no está registrada.
- **Botones:**
  - **Abrir** — entra a la aplicación.
  - **Todas** / **Con acceso** / **Sin acceso** — filtran las aplicaciones.
  - **Buscar** — busca una aplicación por su nombre.

### Baúl (configuración)

- **Cómo llegar:** Configuración → Baúl
- **Qué muestra:** la opción para ocultar las aplicaciones sin acceso y una tarjeta por cada
  aplicación habilitada para la organización.
- **Botones:** **Guardar** — guarda la opción o la tarjeta donde está el botón.

## Reglas

- El baúl le pregunta a cada aplicación si la persona está registrada. La respuesta se recuerda unos
  3 minutos: un cambio de rol o un alta nueva puede tardar ese tiempo en verse.
- Si una aplicación no responde, su tarjeta dice "No pudimos consultar esta aplicación. Vuelve a
  intentarlo en unos minutos." El resto del baúl funciona normal.
- Una aplicación sin acceso aparece bloqueada con el aviso "Tu usuario no está registrado en esta
  aplicación.", salvo que el administrador haya decidido ocultarlas.
- El rol que se muestra lo define cada aplicación, no Baúl.
- Las aplicaciones disponibles las habilita el equipo de la plataforma. El administrador del tenant
  decide si cada una es **visible**, su **orden** (de menor a mayor) y su **nombre visible**.
- Los cambios de configuración del baúl quedan en la **Auditoría**.

## Guías paso a paso

- [Abrir una aplicación desde el baúl](../guias/baul/abrir-una-aplicacion.md)
- [Configurar el baúl de la organización](../guias/configuracion/configurar-el-baul.md)

## Preguntas frecuentes

**Me dieron acceso a una aplicación y todavía aparece bloqueada.**
Espera unos 3 minutos y recarga la página.

**No veo una aplicación que mi compañero sí ve.**
Si tu organización oculta las aplicaciones sin acceso, solo ves aquellas donde estás registrado.
Pide el acceso a quien administra esa aplicación.

**Mi baúl está vacío.**
Tu organización todavía no tiene aplicaciones habilitadas, o su administrador las ocultó todas.
