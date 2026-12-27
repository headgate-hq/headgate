# Flujo de trabajo: ramas, PRs y commits

## Modelo de ramas: trunk-based

Headgate usa **una sola rama de larga vida: `main`**, protegida, más ramas cortas por tarea. No hay rama `dev`.

| | Trunk-based (lo que usamos) | GitFlow con `dev` |
|---|---|---|
| Ramas de larga vida | `main` | `main` + `dev` (+ `release/*`, `hotfix/*`) |
| Integración | Continua: todo PR se integra a `main` en horas o días | Diferida: `dev` se integra a `main` cada cierto tiempo |
| Conflictos | Pequeños y frecuentes | Grandes y acumulados (`dev` y `main` divergen) |
| CI y seguridad | Un solo camino protegido; cada cambio pasa todos los controles antes de entrar | Dos ramas que proteger; lo que pasa en `dev` puede romper al llegar a `main` |
| Releases | Tags firmados `vX.Y.Z` sobre `main` | Ramas `release/*` |
| Lo usan | Google, Meta, la mayoría de proyectos CNCF y open source modernos | Equipos con releases poco frecuentes y versiones paralelas |

**Por qué no `dev`:** una rama `dev` solo duplica la integración. Con CI obligatorio, revisión y reglas de protección en `main`, `main` *es* la rama de desarrollo y siempre está en estado desplegable. Lo que no está terminado entra detrás de un **feature flag** o queda en su rama corta hasta que lo esté.

**Ambientes sin ramas:** el clúster de desarrollo sigue `main` (Argo CD); las versiones estables se identifican con tags `v*`, que están protegidos contra borrado y reescritura.

## Ramas cortas

- Se crean desde `main` y viven poco: idealmente se integran en 1–3 días de trabajo.
- Nombre: `<tipo>/<id-historia>-<descripcion-corta>`, por ejemplo `feat/HG-S1-R1-01-resolve-opaque-refs`. Un cambio sin historia usa solo la descripción.
- Tipos: `feat`, `fix`, `docs`, `chore`, `ci`, `refactor`, `test`, `perf`, `build`, `security`.
- Antes de pedir revisión: `git fetch && git rebase origin/main` (el historial de `main` es lineal).

## Pull requests

- **Título** en Conventional Commits; lo valida el CI: `feat(gateway): resolve opaque refs`. El título se convierte en el commit de `main` (solo se permite *squash*).
- **Descripción:** completar la plantilla, incluido el checklist de seguridad, y enlazar su issue (`Closes #42`).
- **Tamaño:** ideal < 400 líneas cambiadas. Si es más grande, dividirlo.
- **Borradores:** abrir como *Draft* para mostrar avance temprano; pasar a *Ready for review* cuando el CI esté verde.
- **Revisión:** 1 aprobación como mínimo, incluido el CODEOWNER del área. Si se empujan commits nuevos, la aprobación se invalida. Todas las conversaciones deben quedar resueltas.
- **Etiquetas:** `area/*` y `type/*` se ponen solas según los archivos; `security-review` aparece cuando se tocan políticas, aprobaciones, procedencia, el operador, NetworkPolicies o los workflows, y exige una revisión centrada en seguridad.
- **Merge:** squash, con la rama borrada automáticamente.

## Commits

- **Firmados** (SSH o GPG): `main` rechaza commits sin firma. Ver [CONTRIBUTING.md](../../CONTRIBUTING.md).
- Mensajes en Conventional Commits dentro de la rama también, aunque al final se hace squash.
- Nunca secretos, tokens ni datos personales; el escaneo con bloqueo de push es la última línea de defensa, no la primera.

## Lo que hace cumplir GitHub en `main`

PR obligatorio · 1 aprobación + CODEOWNER · aprobaciones invalidadas con commits nuevos · aprobación del último push por otra persona · conversaciones resueltas · checks obligatorios (`secrets (gitleaks)`, `workflows (actionlint)`) y rama actualizada · historial lineal · commits firmados · sin force-push ni borrado · solo squash.

> Mientras el equipo tenga un solo miembro, los administradores pueden integrar PRs sin una segunda aprobación (excepción del ruleset en modo *pull request*). Se quita cuando se unan los demás integrantes.
