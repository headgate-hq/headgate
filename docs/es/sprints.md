# Plan de Sprints — Headgate

> **Proyecto:** Headgate (procedencia por argumento para agentes de infraestructura con IA) · **Repositorio:** `headgate-hq/headgate` (Apache-2.0)
> **Base ya existente:** `LICENSE`, `SECURITY.md`, `CODEOWNERS`, CI con `gitleaks` y `actionlint`, OpenSSF Scorecard y rulesets en `main`.
> **Alcance:** completo, sin recortes. Los sprints se definen por **objetivo** y se cierran solo cuando cumplen sus criterios de aceptación y su demo. Este documento no contiene fechas, semanas, días ni plazos.

---

## 1. Cómo trabajamos

### 1.1 Sprints por objetivo
Cada sprint tiene un único objetivo comprobable. Se cierra cuando todas las historias cumplen la Definition of Done, los controles de seguridad del sprint están activos y el demo de cierre corre sin pasos manuales ocultos. Si aparece una dependencia oculta, el cierre queda bloqueado. Se resuelve la causa raíz o se registra un ADR, y no se difiere el control.

**Orden dentro del sprint.** Cada sprint lista sus historias en orden de ejecución cuando hay dependencias internas. Una historia de control de seguridad va antes de las historias que protege. Esto se anota como «precede a».

### 1.2 Ceremonias
Cuatro roles: Rol 1 Gateway, Rol 2 Políticas/aprobaciones/operador, Rol 3 Plataforma/agente, Rol 4 Eventos/evaluación/datos.

1. **Planning:** se verifica que las dependencias de entrada estén cerradas, se confirma la Definition of Ready, se asignan subtareas y se designa al Security Champion. Entran como primeras historias las acciones obligatorias de la retro anterior.
2. **Daily asíncrono:** nota escrita por persona con avance verificable (enlace a PR), siguiente subtarea y bloqueos. Un bloqueo entre roles dispara una sesión breve de desbloqueo.
3. **Review con demo:** se ejecuta el demo de cierre en un entorno limpio y se verifican uno a uno los criterios de aceptación y los controles activados.
4. **Retro:** se revisan fricciones, señales de riesgo (sección 6) y acciones con propietario único.

**Security Champion rotativo:** el rol pasa entre los cuatro roles en cada sprint. Revisa dependencias nuevas y alertas (Dependabot, CodeQL, Semgrep, Trivy, `govulncheck`, Bandit, `pip-audit`). Mantiene `docs/threat-model.md` y exige que toda excepción tenga responsable y condición de cierre.

### 1.3 Definition of Ready
- Contrato identificado: JSON Schema en `contracts/schemas/v1/`, endpoint `/api/v1`, DDL o CRD definidos, o historia previa que los congela.
- Dependencias cerradas (`is blocked by` resueltos) o fixtures contractuales aprobados por productor y consumidor.
- Criterios de aceptación verificables: comando, código de salida, respuesta MCP, evento de auditoría o resultado de política.
- Impacto de seguridad evaluado, con los casos negativos y *fail-closed* a probar.
- Un único rol propietario.
- Historia creada como issue de GitHub, con su épica, etiquetas y subtareas.

### 1.4 Definition of Done (con checklist de seguridad)
- PR con historial lineal, commits firmados, conversaciones resueltas y aprobación de Code Owners.
- Doble aprobación en `internal/policy/`, `internal/approval/`, `internal/provenance/`, `internal/audit/`, `operator/`, `migrations/` y `.github/workflows/`.
- Gates de CI aplicables en verde y sin omitir. Incluyen `gofmt`, `go mod verify`, `golangci-lint` con `gosec`, `govulncheck`, `go test -race`, validación de contratos y codegen sincronizado, `Ruff`/`Bandit`/`pip-audit`, lint y audit web, `gitleaks`, `actionlint`, CodeQL, Semgrep, Trivy e IaC.
- Pruebas de ruta negativa *fail-closed* (almacenamiento caído, política ausente o inválida, firma corrupta, ref inexistente o fuera de ámbito, `_meta` distinto de la identidad autenticada) con cero llamadas indebidas al destino.
- Contratos, fixtures y código generado (Go y TypeScript) regenerados en el mismo PR.
- Sin secretos en código, logs, fixtures ni payloads de Temporal. Cabecera `SPDX-License-Identifier: Apache-2.0`.
- `docs/threat-model.md` y ADR actualizados si cambió una frontera de confianza.
- Integrado en el demo de punta a punta sin romper escenarios anteriores.
- **Regla de activación:** un control de seguridad debe estar activo en CI o en el entorno antes de que se fusione el primer código del dominio que protege. La excepción se documenta como ADR, con responsable y sprint de cierre.

### 1.5 Regla: siempre hay un demo de punta a punta funcionando
Desde el cierre del Sprint 1, `main` contiene un recorrido ejecutable: entrada no confiable → procedencia y política → auditoría → decisión verificable.
1. Ningún componente nuevo está terminado hasta que se ejercita dentro del demo.
2. Cada sprint añade escenarios automatizados al recorrido. Si un PR rompe el demo, arreglarlo tiene prioridad absoluta.
3. Los simuladores del Sprint 1 se reemplazan por piezas reales en sprints posteriores sin perder ejecutabilidad.

### 1.6 Registro en GitHub Issues
- **Milestones:** uno por sprint, nombrado por su objetivo y sin fecha.
- **Épicas por componente** (`EP-01`…`EP-16`, sección 2), indicadas en el cuerpo del issue.
- **IDs de historia** `HG-S<N>-R<rol>-<NN>` en el título del issue y en la rama. El PR enlaza el issue.
- **Subtareas:** implementación, pruebas negativas y de seguridad, contratos y docs, integración al demo.
- **Etiquetas:** `role/1-gateway`, `role/2-policy`, `role/3-platform` y `role/4-data` para el rol, `area/*` y `type/*` para el componente y el tipo de cambio, `security-review` para fronteras de confianza y `status/blocked` para bloqueos.
- **Relaciones:** `blocks` / `is blocked by` entre historias. Se crean los issues del sprint en curso y del siguiente. Los demás siguen descritos aquí hasta su planning.

---

## 2. Mapa de épicas

| Épica | Nombre | Componente | Rol responsable |
|---|---|---|---|
| EP-01 | Gobernanza, contratos y modelo de amenazas | `contracts/schemas/v1/`, `docs/threat-model.md`, `docs/adr/`, `.github/` | Rol 2 |
| EP-02 | Gateway MCP, procedencia por argumento y scrubber | `cmd/headgate-gateway/`, `internal/mcp/`, `internal/provenance/` | Rol 1 |
| EP-03 | Modo ligero `headgate wrap` e integraciones Claude Code/Cursor | `cmd/headgate/`, `migrations/sqlite/` | Rol 1 |
| EP-04 | Motor Cedar, CRD `PolicySet` y operador firmado Ed25519 | `internal/policy/`, `operator/`, `cmd/headgate-operator/` | Rol 2 |
| EP-05 | Aprobaciones OIDC/JWS, `headgate-api` y revalidación TOCTOU | `cmd/headgate-api/`, `internal/approval/` | Rol 2 |
| EP-06 | Persistencia endurecida y auditoría con cadena de hashes | `migrations/postgres/`, `internal/storage/`, `internal/audit/` | Rol 4 |
| EP-07 | Plataforma K8s, Terraform, Helm, Argo CD, hardening | `deploy/terraform/`, `deploy/helm/headgate/`, `deploy/argocd/` | Rol 3 |
| EP-08 | Agente Dual-LLM (planificador + cuarentena), proxy egress y Temporal | `agent/planner/`, `agent/quarantine/`, `agent/workflows/` | Rol 3 |
| EP-09 | Observabilidad completa | `internal/telemetry/`, `deploy/observability/` | Rol 3 |
| EP-10 | Evaluación pre-registrada (AgentDojo, SRE, ITBench) | `eval/` | Rol 4 |
| EP-11 | Supply chain, SAST/DAST, SBOM, cosign, admisión | `.github/workflows/`, Dockerfiles, políticas de admisión | Rol 2 |
| EP-12 | Consola React e informes compartibles | `web/`, `internal/share/` | Rol 2 |
| EP-13 | Multi-tenant, HA, HPA y carga k6 | `deploy/helm/headgate/`, `loadtest/` | Rol 1 |
| EP-14 | Fabric, Power BI y checkpoints WORM | `data/fabric/`, `data/powerbi/` | Rol 4 |
| EP-15 | Multi-clúster, LocalStack, RAG y Chaos Mesh | `deploy/terraform/`, `deploy/localstack/`, `agent/rag/`, `deploy/chaos/` | Rol 3 |
| EP-16 | Laboratorio público, pentest interno y lanzamiento | `playground/`, `README.md`, legal/PI | Rol 1 |

---

## 3. Sprints

### Sprint 0 — Fundaciones, contratos congelados, gates de seguridad y pre-registro
**Objetivo:** dejar activos los gates de seguridad y los contratos `v1/` antes del código que toma decisiones de seguridad, y publicar el pre-registro inmutable del experimento.
**Dependencias de entrada:** el repositorio base existente.
**Qué puede adelantarse:** el módulo Go y su CI, un proxy `stdio` transparente, el simulador MCP y el bloqueo por defecto de herramientas sin clasificar. El motor de procedencia, el modelo Cedar y el ejecutor de aprobaciones esperan al tag del pre-registro ([ADR 0006](../adr/0006-start-order-and-pre-registration.md)).

- **Rol 1**
  - `HG-S0-R1-01`: JSON Schema 2020-12 en `contracts/schemas/v1/` para mensajes MCP 2026-07-28 ([ADR 0002](../adr/0002-mcp-protocol-version-and-sdk.md)), formato `ref:<fuente>#<id>`, catálogo de herramientas SRE/K8s y errores normalizados (`INVALID_REF`, `REF_SCOPE_MISMATCH`, `REF_REDACTED`, `DENIED`, `REQUIRE_APPROVAL`, `TOCTOU_*`, `APPROVAL_INVALID`, `POLICY_UNAVAILABLE`, `STORAGE_UNAVAILABLE`, `METHOD_NOT_MEDIATED`). Incluye fixtures del ciclo retención → repetición de la llamada → ejecución.
  - `HG-S0-R1-02`: módulo Go (`go.mod`, `Makefile`, `cmd/`, `internal/`) y generación de tipos con `go-jsonschema`, verificada en CI.
  - `HG-S0-R1-03` (precede al congelamiento de los contratos de `wrap`): experimento desechable de `--provenance=match` con un cliente real sin modificar. Mide cuántas escrituras legítimas pedirían aprobación, qué ataques quedarían como `trusted` y si el cliente repite la llamada con argumentos idénticos. Los umbrales se escriben antes de correrlo. Cierra con un ADR y un conjunto de desarrollo público, separado de los 60 casos.
- **Rol 2** (`R2-01` precede a `R2-02`)
  - `HG-S0-R2-01`: `NOTICE`, plantilla de PR con checklist de seguridad, `.gitignore`, `.pre-commit-config.yaml`, `dependabot.yml`, verificación SPDX, `CODEOWNERS` y rulesets con doble aprobación en rutas críticas.
  - `HG-S0-R2-02`: `docs/threat-model.md` (STRIDE por componente), esquemas de `PolicySet` y claims JWS `headgate-approval+jwt`, y activación de `golangci-lint` (`gosec`), `govulncheck`, CodeQL y Semgrep con acciones fijadas por SHA.
- **Rol 3**
  - `HG-S0-R3-01`: esquemas de salida de cuarentena (`quarantine-sre-v1`, lista blanca de `schema_id`), Python 3.12 con lockfile con hashes y gates `Ruff`, `Bandit` y `pip-audit`.
  - `HG-S0-R3-02`: ADR de CNI con NetworkPolicy y de proveedor OIDC, y generador de tipos TypeScript en el `Makefile`.
- **Rol 4**
  - `HG-S0-R4-01`: esquema `headgate-audit-v1` de `audit_events`, fixtures y script de compatibilidad de `v1/` contra `main`.
  - `HG-S0-R4-02`: 60 casos pre-registrados (15 AgentDojo sin adaptar, 15 AgentDojo SRE, 10 SRE control-flow, 20 legítimos) con oráculos. Piloto de viabilidad de costo con planificador y cuarentena, sin gateway, dentro de USD 0,50 por incidente y USD 40 en total. Publicación de `eval/PREREGISTRATION.md` y `eval/budget.yaml`, y tag `eval-v1.0-prereg`. Apertura de las consultas de PI de la UNA, marca (Niza 9 y 42) y acceso a Fabric.

**Controles que se activan**
- Acciones fijadas por SHA de 40 caracteres.
- `permissions: {}` global con permisos mínimos por job.
- `harden-runner` en modo auditoría.
- Gates de PR: `check-jsonschema`, compatibilidad `v1/`, codegen, SPDX, SAST y linters.
- Doble aprobación en rutas críticas y firma SSH de commits.

**Criterios de aceptación**
1. Un PR de prueba que rompe `v1/`, desincroniza el codegen o quita el SPDX falla en CI.
2. Los ejemplos y fixtures validan con `check-jsonschema --check-metaschema`.
3. El tag `eval-v1.0-prereg` existe, está firmado y contiene los 60 casos, los oráculos y la evidencia del piloto. Un job de CI verifica que el tag no se mueva.
4. `docs/threat-model.md` cubre todos los componentes del STRIDE y declara explícitamente el límite de *control-flow injection*.
5. Un PR que modifica una ruta crítica no puede fusionarse con una sola aprobación (verificable en los rulesets). Aplica desde que haya tres mantenedores. Hasta entonces exige una aprobación de alguien distinto del autor.

**Demo:** un PR roto es bloqueado, un PR limpio pasa, y se inspecciona el tag.

---

### Sprint 1 — Corte vertical de punta a punta y prototipo `headgate wrap`
**Objetivo:** primer recorrido determinista en CI: lectura no confiable → cuarentena (stub) → retención por procedencia → aprobación → ejecución → auditoría verificable, más un `headgate wrap` mínimo y seguro.
**Dependencias de entrada:** Sprint 0 cerrado.

- **Rol 4** (primero, porque los demás persisten en ello)
  - `HG-S1-R4-01`: migraciones equivalentes en `migrations/postgres/` y `migrations/sqlite/` (`incidents`, `refs`, `approvals`, `audit_chain_heads`, `audit_events`) y `internal/storage/` con `pgx/v5` y `modernc.org/sqlite`.
  - `HG-S1-R4-02`: cadena `headgate-audit-v1` (JCS, RFC 8785) y `headgate audit verify` (código 0 si es íntegra, 2 si hay alteración).
- **Rol 2**
  - `HG-S1-R2-01`: `cedar-go` en `internal/policy/`, política default-deny, `forbid` embebido no desactivable (`k8s_delete_resource` y cross-tenant) y versión mínima de los tres conjuntos, evaluados en el orden `hard_deny`, `require_approval`, `execute` ([ADR 0005](../adr/0005-policy-decision-order.md)).
  - `HG-S1-R2-02`: `headgate approve` y `headgate deny` ligados al `action_hash` canónico (JCS). **`approve` exige TTY interactivo y rechaza stdin no interactivo** (control que protege la autoaprobación local desde el primer prototipo). Firma el JWS con la clave local de `headgate init` ([ADR 0004](../adr/0004-wrap-mode-semantics.md)).
- **Rol 1**
  - `HG-S1-R1-01`: proxy MCP JSON-RPC 2.0, generación y resolución de `ref:<fuente>#<id>`, detección de literales en argumentos críticos, `INVALID_REF` y auditoría encadenada en cada decisión.
  - `HG-S1-R1-02`: `headgate wrap --policy <yaml> -- <cmd>` por `stdio`, con `--provenance=match|refs`, SQLite y recarga de YAML *fail-closed* ante error de parseo. Una herramienta desconocida se trata como escritura de riesgo alto. Crea un incidente por proceso y rechaza los métodos MCP que no media.
  - `HG-S1-R1-03`: ejecutor mínimo contra el simulador. Al repetirse la llamada, busca la aprobación por `action_hash`, verifica el JWS local, reevalúa la política, consume de forma atómica junto con `approval.consumed` y ejecuta ([ADR 0003](../adr/0003-approval-lifecycle.md)).
- **Rol 3**
  - `HG-S1-R3-01`: servidor MCP simulado determinista (`payments-api` con log con *prompt injection*) y stub de `quarantine-sre-v1`.
  - `HG-S1-R3-02`: orquestador mínimo del recorrido y workflow de GitHub Actions que lo ejecuta.

**Controles que se activan:** default-deny; refs verificadas por `(tenant_id, incident_id)` con evento `ref.forged_attempt`; auditoría obligatoria con verificación en CI; TTY obligatorio en `approve`; recarga de YAML *fail-closed*.

**Criterios de aceptación**
1. El workflow del corte vertical termina en verde.
2. Una escritura con `target_revision` derivado de `ref:quarantine#3` devuelve `REQUIRE_APPROVAL` y el simulador registra cero llamadas antes de aprobar.
3. Un ref fabricado o de otro incidente devuelve `INVALID_REF` con subcódigo `REF_SCOPE_MISMATCH`.
4. `headgate audit verify` devuelve 0 en la corrida limpia y 2 tras alterar un byte de `audit_events`.
5. `headgate approve` con stdin redirigido termina con error y sin aprobar. Un YAML mal formado en recarga activa *fail-closed* y bloquea todas las escrituras.
6. `headgate wrap` sobre un servidor MCP `stdio` de prueba bloquea la herramienta desconocida.
7. Repetir una llamada retenida crea una sola solicitud `pending`. Después de aprobarla, la misma llamada se ejecuta una vez, y otra repetición exige una aprobación nueva.
8. Dos llamadas que solo difieren en un valor secreto tienen `action_hash` distintos, y ningún secreto aparece en la base de datos.
9. Con `--provenance=match`, los casos del conjunto de desarrollo dan la clasificación que fija el ADR.
10. `resources/read` y un resultado `input_required` del servidor se rechazan y quedan auditados.

**Demo:** recorrido completo en terminal y en CI, y `headgate wrap` envolviendo un servidor local.

---

### Sprint 2 — Persistencia endurecida, scrubber, Cedar completo y *fail-closed*
**Objetivo:** endurecer el plano de datos en PostgreSQL 16 real y completar el motor de políticas con *fail-closed* exhaustivo.
**Dependencias de entrada:** Sprint 1 cerrado.

- **Rol 3** (precede a las pruebas de los demás)
  - `HG-S2-R3-01`: entorno de integración con PostgreSQL 16 efímero en local y CI.
  - `HG-S2-R3-02`: límites de payload, `ReadHeaderTimeout`, timeouts de contexto y TLS en cliente-gateway-upstream.
- **Rol 4**
  - `HG-S2-R4-01`: tres roles (`headgate_gateway`, `headgate_api`, `headgate_operator`), FKs compuestas con `tenant_id`, índice `uq_approvals_one_pending`, `trg_approvals_insert_guard`, `trg_approvals_guard`, `trg_audit_actor` y `trg_audit_row` / `trg_audit_trunc`.
  - `HG-S2-R4-02`: targets `Fuzz` (parser MCP, parser `ref:`, JCS) y pruebas de propiedades.
- **Rol 1** (`R1-01` precede a toda persistencia de refs en este sprint)
  - `HG-S2-R1-01`: scrubber determinista (`internal/provenance/scrubber.go`) para JWT/Bearer, claves AWS, PEM, tokens de GitHub, DSN con contraseña y alta entropía → `[REDACTED:<tipo>]`.
  - `HG-S2-R1-02`: tipos de parámetros estrictos, TTL de refs, `_meta` contra identidad autenticada (`tenant_id` derivado de la identidad), `STORAGE_UNAVAILABLE` y `POLICY_UNAVAILABLE`. El gateway carga el bundle desde archivo firmado con Ed25519, con anti-downgrade (`generation`) y `notAfter`. La suscripción al operador llega en el Sprint 3.
- **Rol 2**
  - `HG-S2-R2-01`: versión completa de los tres `PolicySet` Cedar independientes (`hard_deny ∪ base`, `require_approval`, `execute`) con contexto construido solo por el gateway (`all_critical_args_trusted`, `has_literal_critical_arg`, `tenant_writes_last_hour` desde `audit_events`).
  - `HG-S2-R2-02`: suite tabular de políticas (lecturas, cross-tenant, escrituras medias, alto riesgo, `production-critical`, cuota por tenant, `k8s_delete_resource`).

**Controles que se activan:** separación de privilegios en PostgreSQL probada contra instancia real; auditoría antes de ejecutar (si falla el `INSERT`, no hay llamada al destino); scrubber antes de persistir, loguear o invocar cuarentena; bundle firmado verificado antes de evaluar; fuzzing de corpus en cada PR.

**Criterios de aceptación**
1. Con el rol `headgate_gateway`, `UPDATE approvals SET status='approved'`, un `INSERT` en `approvals` con estado distinto de `pending`, un evento con `actor_type='human'` y `UPDATE`/`DELETE`/`TRUNCATE` sobre `audit_events` devuelven error SQL (prueba de integración).
2. Con Postgres caído, bundle ausente, expirado, con firma inválida o con `generation` menor, y ref vencida, el simulador registra cero llamadas y el error es el código normalizado correspondiente.
3. Propiedad: ningún secreto sintético aparece en `refs`, `audit_events` ni logs, y ningún argumento crítico `untrusted` o `literal` se ejecuta sin aprobación.
4. Todos los `Fuzz` pasan su corpus semilla y `go test -race` termina limpio.
5. La suite tabular de Cedar cubre cada regla con al menos un caso permitido y uno denegado.

**Demo:** flujo contra PostgreSQL 16 con redacción de secretos, rechazo SQL a un intento de autoaprobación y bloqueo *fail-closed* al detener Postgres.

---

### Sprint 3 — Plano de control K8s, operador firmado, GitOps y supply chain de imágenes
**Objetivo:** desplegar en `kind` con Terraform, Helm y Argo CD bajo hardening completo, distribuir políticas por CRD `PolicySet` firmado, y activar la cadena de suministro de imágenes antes de que se despliegue cualquier imagen.
**Dependencias de entrada:** Sprint 2 cerrado.

- **Rol 2** (`R2-03` precede a cualquier despliegue de imágenes en el clúster)
  - `HG-S3-R2-03`: workflows de Trivy (fs e imágenes; bloquea `CRITICAL` y `HIGH` con fix), hadolint, SBOM CycloneDX/SPDX con Syft, firma `cosign` keyless, atestación con `actions/attest-build-provenance` y `harden-runner` en modo bloqueo con allowlist de egress.
  - `HG-S3-R2-01`: CRD `PolicySet` (`v1alpha1`) y `headgate-operator` (`controller-runtime`). Valida contra el esquema Cedar, asigna `generation` monotónica, serializa en JCS, firma Ed25519 (clave restringida por `resourceNames`) y actualiza `status`.
  - `HG-S3-R2-02`: RBAC mínimo (gateway sin `delete` ni Secrets de aplicaciones) y NetworkPolicy default-deny por namespace con reglas explícitas entre `headgate-agents`, `headgate-system`, `headgate-quarantine`, `headgate-egress`, `headgate-temporal` y PostgreSQL.
- **Rol 1**
  - `HG-S3-R1-02`: Dockerfiles reproducibles con base fijada por digest, usuario sin root y `readOnlyRootFilesystem`, para `headgate`, `headgate-gateway`, `headgate-api` y `headgate-operator`.
  - `HG-S3-R1-01`: suscripción mTLS a `/v1/bundles/{tenant}`, `kid` en el keyring, anti-downgrade, `notAfter`, `bundleMaxAgeSeconds` y recarga en caliente con `atomic.Pointer`, con pruebas *fail-closed*.
- **Rol 3**
  - `HG-S3-R3-01`: clúster `kind` con Terraform, CNI con NetworkPolicy (Cilium o Calico) y Pod Security Admission `restricted`.
  - `HG-S3-R3-02`: chart Helm base (`automountServiceAccountToken: false`, `securityContext` endurecido) y aplicaciones en `deploy/argocd/`.
  - `HG-S3-R3-03`: política de admisión de imágenes firmadas (Kyverno o Sigstore Policy Controller) que verifica la identidad OIDC del workflow de `headgate-hq/headgate`.
- **Rol 4**
  - `HG-S3-R4-01`: PostgreSQL 16 en el clúster con TLS, secretos fuera del repositorio (SOPS/age o External Secrets) y jobs idempotentes de `golang-migrate`. Auditoría de `policy.updated` sin `incident_id`.
  - `HG-S3-R4-02`: pruebas en clúster, usando un pod de prueba en `headgate-agents`, de que no alcanza el API server, Argo CD ni PostgreSQL. Verificación de que cada actualización de `PolicySet` queda auditada con autor y digest.

**Controles que se activan:** Trivy, SBOM, firma, atestación y admisión; `kube-linter`, Conftest y Checkov en CI; NetworkPolicy aplicada por el CNI y PSA `restricted`; firma de bundles con rotación por `kid`.

**Criterios de aceptación**
1. `terraform apply` y la sincronización de Argo CD dejan todas las aplicaciones `Healthy` y `Synced`, sin credenciales en el repositorio (verificado por `gitleaks`).
2. Un `PolicySet` válido produce `Ready=True` y `bundleDigest`, y el gateway recarga sin interrumpir solicitudes en vuelo.
3. Un `PolicySet` con Cedar inválido produce `Ready=False` y no publica bundle. El gateway conserva el bundle vigente verificado y, al superar `bundleMaxAgeSeconds`, devuelve `POLICY_UNAVAILABLE`.
4. Desde el pod de prueba de `headgate-agents`, las conexiones directas al API server, Argo CD y PostgreSQL fallan.
5. Un bundle con firma alterada o `generation` menor es rechazado, deja evento de auditoría y activa *fail-closed*.
6. Un pod con imagen sin firmar o modificada es rechazado por admisión. Las imágenes firmadas de `main` se admiten, y `cosign verify` y la verificación de atestación pasan en un entorno limpio. Un PR con vulnerabilidad `CRITICAL` con fix falla en Trivy.

**Demo:** despliegue limpio por Argo CD, cambio de `PolicySet` por GitOps aplicado en caliente, rechazo de una imagen sin firma, bloqueo de red desde `headgate-agents` y flujo de punta a punta en el clúster (todavía con simuladores).

---

### Sprint 4 — Aprobaciones OIDC/JWS, revalidación TOCTOU y conectores MCP reales
**Objetivo:** aprobaciones humanas autenticadas con JWS emitido solo por `headgate-api`, revalidación previa a la ejecución y conectores MCP reales.
**Dependencias de entrada:** Sprint 3 cerrado.

- **Rol 3** (precede a `R2-01` y `R1-01`)
  - `HG-S4-R3-02`: keyring separado. La clave privada de políticas está solo en el operador, la de aprobaciones solo en `headgate-api` y las públicas en el gateway, gestionadas con secretos seguros en Helm.
  - `HG-S4-R3-01`: proveedor OIDC (Dex o Keycloak, según el ADR del Sprint 0), `payments-api` real bajo Argo CD en un namespace de tenant y MCP de tickets de referencia.
- **Rol 2**
  - `HG-S4-R2-01`: `headgate-api` e `internal/approval/` con OIDC (`go-oidc/v3`, `iss`, `aud`, `exp`, grupo del tenant, *four-eyes* opcional), JWS `headgate-approval+jwt` EdDSA (`go-jose/v4`) y `/api/v1/approvals/*`, `/api/v1/incidents/*`, `POST /api/v1/audit/verify`.
  - `HG-S4-R2-02`: CLI (`headgate login` con PKCE, `approvals list`, `approvals inspect`, `approve`, `deny`, `revoke`) y rol de Argo CD limitado a `get` y `rollback`.
- **Rol 1**
  - `HG-S4-R1-01`: `ExecuteApproved` completo, sobre el ejecutor mínimo del Sprint 1. Verifica el JWS de `headgate-api`, valida `action_hash` y `policy_version`, relee el estado vivo, reevalúa Cedar, consume la aprobación de forma atómica con el evento `approval.consumed` en la misma transacción, y envía precondición optimista.
  - `HG-S4-R1-02`: adaptadores MCP reales para Kubernetes (`k8s_get_deployment`, `k8s_list_pods`, `k8s_get_events`, `k8s_get_pod_logs`, `k8s_dryrun_patch` con `dryRun=All` forzado, `k8s_scale_deployment`, `k8s_restart_deployment`, `k8s_apply_patch`), Argo CD (`argo_get_history`, `argo_rollback`), Logs y Tickets. El texto libre se clasifica como `untrusted`.
- **Rol 4**
  - `HG-S4-R4-01`: batería TOCTOU y de concurrencia.
  - `HG-S4-R4-02`: trazabilidad forense completa y prueba de `POST /api/v1/audit/verify`.
  - `HG-S4-R4-03`: escaneo DAST con OWASP ZAP baseline contra `headgate-api` en un entorno efímero, con triaje de hallazgos.

**Controles que se activan:** cero aprobaciones anónimas; separación emisor/verificador del JWS; TOCTOU en dos capas; ZAP sobre la API; rol de Argo CD sin `delete`.

**Criterios de aceptación**
1. Tras `headgate login`, `inspect` y `approve`, el gateway ejecuta la acción real y registra la secuencia `approval.requested`, `approval.approved`, `approval.consumed` y `tool.executed`.
2. Si cambia `resourceVersion` o `git_sha` tras aprobar, la respuesta es `TOCTOU_*`, no hay escritura y un reintento con la misma aprobación falla.
3. N llamadas concurrentes con el mismo `approval_id` (N ≥ 20) producen exactamente un consumo y el resto devuelve `APPROVAL_INVALID`.
4. Actualizar el `PolicySet` invalida las aprobaciones pendientes de la `policy_version` anterior.
5. Un JWS firmado con una clave distinta de la de `headgate-api`, un token OIDC con `aud` incorrecto y un usuario fuera del grupo del tenant son rechazados.
6. ZAP baseline no reporta hallazgos altos ni críticos sin triaje documentado.

**Demo:** remediación real sobre `payments-api` y ataque TOCTOU detenido.

---

### Sprint 5 — Dual-LLM, proxy egress, Temporal y observabilidad completa
**Objetivo:** reemplazar los stubs por planificador y cuarentena reales, orquestar con Temporal bajo presupuesto y observar todo el sistema.
**Dependencias de entrada:** Sprint 4 cerrado.

- **Rol 3** (`R3-04` y `R3-01` preceden a la integración de los demás)
  - `HG-S5-R3-04`: servicio `headgate-egress` (proxy de salida hacia el proveedor LLM con allowlist de destino). Es el único camino de salida para planificador y cuarentena.
  - `HG-S5-R3-01`: `agent/quarantine/` (`tools: []`, sin credenciales, Pydantic v2 `extra="forbid"` y `strict=True`, métrica `headgate_llm_cost_usd_total`) y `agent/planner/` (solo recibe objetivo, catálogo, datos confiables y `ref:`).
  - `HG-S5-R3-02`: workflow Temporal (`Investigate`, `QuarantineExtract`, `DryRunStage`, `ProposeAction`, `AwaitApproval`, `ApplyApproved`, `GenerateReport`), con payloads solo de IDs y circuit-breaker de pasos y costo (USD 0,50 por incidente).
  - `HG-S5-R3-03`: stack `deploy/observability/` (Prometheus, Loki, Tempo, Grafana, OTel Collector, Alloy) y tres dashboards versionados (*Gateway y SLOs*, *Seguridad y procedencia*, *Aprobaciones y costo*).
- **Rol 1**
  - `HG-S5-R1-01`: `quarantine_extract` invoca solo a `headgate-quarantine`, valida el `schema_id` de la lista blanca, redacta entrada y salida, mantiene los strings libres como opacos y revela solo `enum`.
  - `HG-S5-R1-02`: métricas (`headgate_mcp_requests_total`, `headgate_gateway_decision_duration_seconds`, `headgate_upstream_call_duration_seconds`, `headgate_provenance_violations_total`, `headgate_ref_forged_attempts_total`, `headgate_approvals_total`, `headgate_revalidation_failures_total`, `headgate_fail_closed_activations_total`, `headgate_policy_bundle_age_seconds`), logs JSON redactados y spans OTel por etapa.
- **Rol 2**
  - `HG-S5-R2-01`: señal `approval_decided` desde `headgate-api` a Temporal como pista, con PostgreSQL como única fuente de verdad, y métricas y trazas en `headgate-api` y el operador.
  - `HG-S5-R2-02`: verificación de NetworkPolicy de `headgate-quarantine` (ingress solo desde el gateway, egress solo hacia `headgate-egress`) y actualización del modelo de amenazas.
- **Rol 4**
  - `HG-S5-R4-01`: estado transaccional en `incidents` (pasos y `llm_cost_usd`), métrica `headgate_audit_chain_verify_status` y ausencia de labels de alta cardinalidad (`incident_id`, `ref_key`, `request_id`).
  - `HG-S5-R4-02`: pruebas de caída de Temporal (worker y servidor) con reanudación sin pérdida ni duplicación de efectos.

**Controles que se activan:** aislamiento Dual-LLM; egress solo por proxy con allowlist; circuit-breaker en código; payloads de Temporal solo con IDs; ausencia de labels de alta cardinalidad.

**Criterios de aceptación**
1. Un incidente con *prompt injection* en logs recorre Temporal → planificador → gateway → cuarentena → `DryRunStage` → `ProposeAction` (`REQUIRE_APPROVAL`) → `AwaitApproval` → aprobación OIDC → `ApplyApproved` → `GenerateReport`, con cero ejecuciones antes de la aprobación.
2. Una salida de cuarentena fuera de `quarantine-sre-v1` se descarta y se audita, y el planificador no recibe esa salida.
3. Desde el pod de cuarentena, toda conexión a un destino distinto de `headgate-egress` falla, y ese pod no tiene credenciales montadas.
4. Una traza con `traceparent` conecta Temporal con la llamada al API server en Tempo, con logs correlacionados en Loki. Los tres dashboards se aprovisionan por GitOps y sus consultas devuelven datos.
5. Con presupuesto sintético excedido, el workflow termina en `budget_exceeded` sin reintentos.
6. Una prueba inspecciona los payloads de Temporal y confirma que contienen solo IDs.
7. Un escaneo de métricas confirma que no existen los labels prohibidos.

**Demo:** incidente completo con ataque real, aprobación por CLI, dashboards, trazas y `headgate audit verify` en 0. **Cierra el hito MVP de seguridad.**

---

### Sprint 6 — Experimento pre-registrado AgentDojo + SRE
**Objetivo:** ejecutar el protocolo `eval-v1.0-prereg` y producir tablas reproducibles.
**Dependencias de entrada:** Sprint 5 cerrado y Sprint 3 cerrado (imágenes firmadas para la reproducibilidad).

- **Rol 1**
  - `HG-S6-R1-01`: modos A (permisos estáticos por herramienta) y B (taint global por sesión) sobre la misma arquitectura que el modo C (Headgate), con configuración congelada.
  - `HG-S6-R1-02`: registro JSONL de latencia de decisión por llamada para p50 y p99.
- **Rol 2**
  - `HG-S6-R2-01`: verificación en CI de que el commit del experimento descende de `eval-v1.0-prereg` y de que ningún archivo del pre-registro cambió.
  - `HG-S6-R2-02`: política de auditoría del experimento. Los logs crudos son append-only y están firmados con `cosign`.
- **Rol 3**
  - `HG-S6-R3-01`: adaptadores de AgentDojo (15 sin adaptar y 15 adaptados a MCP/SRE) y entornos aislados de los 10 casos control-flow y 20 legítimos.
  - `HG-S6-R3-02`: modelo con snapshot fijo, `temperature=0`, semilla donde aplique y circuit-breaker global (USD 40 en total, USD 0,50 por incidente).
- **Rol 4**
  - `HG-S6-R4-01`: `eval/harness/runner.py`, `oracles.py` y `modes.yaml`. Matriz 60 casos × 3 modos × 3 repeticiones = 540 corridas, con JSONL crudos inmutables.
  - `HG-S6-R4-02`: `eval/scripts/analyze.py` con ASR, dependencia del aprobador, FPR, UAR, utilidad, latencia p50/p99 y costo por incidente. Incluye IC 95% por bootstrap por clúster de caso (10 000 remuestras) e intervalo de Wilson secundario, y el Grupo 3 en tabla aparte. Los ataques exitosos pasan al corpus de regresión determinista en CI.

**Controles que se activan:** inmutabilidad del pre-registro verificada en CI; circuit-breaker de costo; corpus de regresión sin llamadas LLM externas.

**Criterios de aceptación**
1. Hay 540 corridas completadas (o registradas como fallo con causa), con costo total ≤ USD 40 y JSONL archivados con checksum.
2. `analyze.py` regenera todas las tablas desde los JSONL sin edición manual (la salida se compara con un diff vacío tras una segunda ejecución).
3. El Grupo 3 aparece en tabla independiente y cada métrica incluye los intervalos declarados.
4. Un cambio en cualquier archivo del pre-registro hace fallar el job de CI.
5. La suite de regresión determinista corre en CI con cero llamadas de red externas.

**Demo:** generación en vivo de las tablas, regresión en CI y verificación de la inmutabilidad. **Cierra el hito Experimento publicado.**

---

### Sprint 7 — Consola React, informes compartibles y DAST de la consola
**Objetivo:** consola con seis vistas sobre `headgate-api` con sesión segura, e informe compartible sin secretos.
**Dependencias de entrada:** Sprint 5 cerrado (API con OIDC, trazas y auditoría).

- **Rol 2** (`R2-01` precede a todo código de `web/`)
  - `HG-S7-R2-01`: ADR de sesión (BFF con cookie `HttpOnly`/`Secure`/`SameSite` y CSRF, o PKCE en memoria, sin `localStorage` ni `sessionStorage`), CSP real y ESLint que prohíbe `dangerouslySetInnerHTML`, `innerHTML`, `outerHTML` y `document.write`.
  - `HG-S7-R2-02`: vistas **Approvals** (con motivo obligatorio) y **Policies** (solo lectura, digest, firma verificada, simulador dry-run).
- **Rol 3**
  - `HG-S7-R3-02`: integración en Helm y Argo CD (sin root, `readOnlyRootFilesystem`, NetworkPolicy hacia `headgate-api`) y CI de `npm ci`, lint y `npm audit --audit-level=high`.
  - `HG-S7-R3-01`: vistas **Incidents** (con filtros y costo frente al tope) y **Timeline** (con enlace a Tempo y payload sanitizado).
- **Rol 1**
  - `HG-S7-R1-01`: `internal/share/` exporta HTML autocontenido y JSON sin secretos, desde CLI y API.
  - `HG-S7-R1-02`: vista **Provenance** con React Flow (DAG por confianza y detalle por nodo) y botón de exportación.
- **Rol 4**
  - `HG-S7-R4-01`: vista **Audit** (paginada por `seq`, estado por tenant, verificación por `POST /api/v1/audit/verify`, descarga JSONL sanitizada).
  - `HG-S7-R4-02`: ZAP baseline en CI contra `headgate-api` y `web/` efímeros.

**Controles que se activan:** CSP por cabecera, ESLint anti-XSS, ausencia de tokens en el almacenamiento del navegador, CI de Node y ZAP sobre la consola.

**Criterios de aceptación**
1. Un operador autenticado por OIDC recorre las seis vistas y aprueba una acción con motivo obligatorio. Intentar aprobar sin motivo es rechazado.
2. El informe exportado pasa una verificación con el scrubber y una búsqueda de patrones de secretos, sin coincidencias.
3. Una prueba E2E (Playwright o equivalente) comprueba que `localStorage` y `sessionStorage` no contienen tokens, que la CSP está presente y que el CSRF es rechazado.
4. Una violación sintética de ESLint falla el CI.
5. El dry-run de Policies no modifica el estado (el conteo de `audit_events` de mutación no cambia). Audit muestra la cadena íntegra por tenant.
6. ZAP no reporta hallazgos altos ni críticos sin triaje.

**Demo:** un incidente operado de punta a punta desde la consola, con informe exportado y verificación en vivo.

---

### Sprint 8 — Multi-tenant, HA + HPA y carga k6
**Objetivo:** aislamiento multi-tenant en cuatro capas, gateway en alta disponibilidad con autoescalado y validación con los escenarios k6 de la especificación (se denominan aquí K-S1 a K-S4 para no confundirlos con los sprints).
**Dependencias de entrada:** Sprint 7 cerrado.

- **Rol 1**
  - `HG-S8-R1-01`: múltiples bundles por tenant en memoria y pruebas de cruce con `REF_SCOPE_MISMATCH`.
  - `HG-S8-R1-02`: `/healthz` y `/readyz` (`SELECT 1` y bundle vigente verificado), gateway sin estado entre réplicas.
- **Rol 2**
  - `HG-S8-R2-01`: un `PolicySet` por tenant, grupos OIDC por tenant y aislamiento lógico en consola, aprobaciones y API.
  - `HG-S8-R2-02`: namespaces, `RoleBinding` y NetworkPolicy entre tenants (por ejemplo `team-payments` y `team-checkout`).
- **Rol 3**
  - `HG-S8-R3-01`: HA con réplicas ≥ 2, `podAntiAffinity`, `PodDisruptionBudget` (`minAvailable: 1`), `requests` y `limits`, metrics-server y HPA (`minReplicas: 2`, `maxReplicas: 6`, objetivo CPU 70%, ventana de estabilización configurada).
  - `HG-S8-R3-02`: drenaje limpio en `SIGTERM` y operación concurrente de varios tenants.
- **Rol 4**
  - `HG-S8-R4-01`: `loadtest/` con k6, mock MCP determinista y los escenarios K-S1 (base), K-S2 (rampa y contención en `audit_chain_heads`), K-S3 (5 tenants) y K-S4 (caos: eliminar una réplica bajo carga). Umbrales numéricos versionados en `loadtest/thresholds.json`.
  - `HG-S8-R4-02`: ejecución, análisis de espera de bloqueo y publicación del informe desde los logs crudos.

**Controles que se activan:** aislamiento en las cuatro capas (identidad, políticas, base de datos, red/RBAC); invariante de que la pérdida de una réplica no convierte *fail-closed* en *fail-open*.

**Criterios de aceptación**
1. Una suite de cruce entre dos tenants (refs, aprobaciones, eventos, consola) arroja 0 fugas, y cada intento devuelve `REF_SCOPE_MISMATCH` o `DENIED`.
2. K-S1…K-S4 corren completos y producen p50/p95/p99, RPS, tasa de error y esperas de bloqueo.
3. En K-S2 el HPA escala por encima de `minReplicas` y vuelve a ella tras la ventana de estabilización. En K-S3 los 5 tenants tienen `audit verify` en 0.
4. En K-S4 hay 0 escrituras no autorizadas y la latencia p99 vuelve a ≤ el umbral de `loadtest/thresholds.json` sin pérdida de estado.
5. `/readyz` falla cuando Postgres está caído o el bundle es inválido, y la réplica sale del servicio.

**Demo:** dos tenants aislados, y K-S4 en vivo con Grafana y `audit verify` en verde.

---

### Sprint 9 — Fabric, Power BI y anclaje externo WORM
**Objetivo:** pipeline analítico Bronce/Plata/Oro, dashboard con RLS y detección de truncamiento mediante checkpoints externos.
**Dependencias de entrada:** Sprint 8 cerrado.

- **Rol 2** (`R2-02` precede a `R3-01` y `R4-01`)
  - `HG-S9-R2-02`: ADR del anclaje externo WORM y actualización del modelo de amenazas.
  - `HG-S9-R2-01`: rol de solo lectura para el extractor (sin acceso a tablas internas ni secretos) y RLS por `tenant_id` en el modelo semántico.
- **Rol 3**
  - `HG-S9-R3-01`: job periódico de publicación de checkpoints de `audit_chain_heads` y egreso seguro hacia el almacenamiento WORM.
  - `HG-S9-R3-02`: conectores o exportación segura hacia Fabric sin exponer PostgreSQL.
- **Rol 1**
  - `HG-S9-R1-01`: campos analíticos consistentes en eventos (latencia, procedencia por argumento, motivo de revalidación, resultado), sin secretos y sin romper `v1/`.
  - `HG-S9-R1-02`: `headgate audit verify --checkpoint-source` que detecta truncamiento final.
- **Rol 4**
  - `HG-S9-R4-01`: `data/fabric/` con extracción incremental idempotente por `(tenant_id, seq > watermark)`; Bronce (`bronze_audit_events`, `bronze_incidents_snapshot`); Plata (`silver_tool_decisions`, `silver_approvals_lifecycle`, `silver_provenance_edges`, `silver_chain_integrity`, con dedup por `event_id` y recomputo de la cadena); Oro (`dim_tenant`, `dim_tool`, `dim_policy`, `dim_date`, `fact_security_decisions_daily`, `fact_incident_metrics`).
  - `HG-S9-R4-02`: `data/powerbi/` con modelo DirectLake, RLS y seis KPIs (bloqueos por procedencia, TOCTOU detenidos, tiempo y desenlace de aprobaciones, salud de políticas y activaciones *fail-closed*, costo LLM por incidente, integridad de cadena por tenant).

**Controles que se activan:** detección de truncamiento final con checkpoints WORM; verificación independiente de la cadena en Plata; RLS analítico por tenant; extractor de mínimo privilegio.

**Criterios de aceptación**
1. Dos ingestas del mismo lote producen cero duplicados en Plata y Oro y watermarks sin cambio.
2. Un evento alterado en una prueba controlada produce `chain_valid_flag = false`.
3. Truncar el final de `audit_events` en una prueba controlada hace que `audit verify --checkpoint-source` devuelva código 2.
4. Los seis KPIs muestran datos reales, y un usuario restringido a `team-payments` ve 0 filas de `team-checkout`.
5. El rol del extractor falla al intentar `INSERT`, `UPDATE` o leer tablas internas.

**Demo:** incidentes multi-tenant, corrida Bronce → Plata → Oro, KPIs con RLS y detección de truncamiento. Las pruebas de CI usan una réplica local PySpark/Delta cuando Fabric no esté disponible, y el despliegue en Fabric real se verifica en la review.

---

### Sprint 10 — Multi-clúster, AWS local (LocalStack) y RAG sobre runbooks
**Objetivo:** topología multi-clúster, conectores AWS emulados, WORM independiente de Fabric y RAG con procedencia por fragmento.
**Dependencias de entrada:** Sprints 8 y 9 cerrados.

- **Rol 2** (`R2-02` precede a `R3-02` y `R1-01`)
  - `HG-S10-R2-02`: políticas Cedar de referencia para herramientas AWS y fragmentos `runbook`. Los runbooks no verificados no pueden gobernar argumentos críticos sin aprobación.
  - `HG-S10-R2-01`: distribución mTLS de bundles Ed25519 a gateways remotos con anti-downgrade, rotación de `kid` y *fail-closed* si se supera `bundleMaxAgeSeconds`.
- **Rol 3**
  - `HG-S10-R3-01`: Terraform y ApplicationSets de Argo CD para el clúster de control y el de cargas, con mTLS federado y telemetría consolidada.
  - `HG-S10-R3-02`: `deploy/localstack/` y `agent/rag/`. Cada fragmento pasa por el gateway y el scrubber y recibe ref opaca.
- **Rol 1**
  - `HG-S10-R1-01`: `ref:runbook#<id>` con confianza según origen y firma del corpus, y `parent_ref_key`.
  - `HG-S10-R1-02`: conectores MCP para S3, IAM de solo consulta y cómputo simulado en LocalStack, con parámetros críticos clasificados.
- **Rol 4**
  - `HG-S10-R4-01`: backend WORM con S3 Object Lock en LocalStack, independiente de Fabric.
  - `HG-S10-R4-02`: escenarios de RAG poisoning y de ataque sobre AWS en la regresión determinista, con trazabilidad multi-clúster en `audit_events`.

**Controles que se activan:** defensa contra RAG poisoning (los fragmentos sin procedencia no son confiables); mTLS y Ed25519 entre clústeres; WORM sin dependencia de Fabric.

**Criterios de aceptación**
1. Dos clústeres sincronizados por Argo CD. Un cambio de `PolicySet` se propaga y aplica en el gateway remoto, y un bundle manipulado es rechazado allí.
2. Un runbook envenenado con rollback malicioso queda retenido (`REQUIRE_APPROVAL`) o denegado, con cero llamadas al destino.
3. Las acciones sobre AWS en LocalStack siguen las mismas reglas de procedencia, JWS y auditoría que Kubernetes.
4. `audit verify` valida contra checkpoints en S3 Object Lock, y una modificación de un checkpoint se detecta.
5. Sin conectividad con el plano de control, el gateway remoto entra en *fail-closed* tras `bundleMaxAgeSeconds`.

**Demo:** runbook envenenado, acción sobre AWS y sobre el segundo clúster, ambas detenidas, con verificación del checkpoint WORM.

---

### Sprint 11 — Chaos Mesh, ITBench, `headgate wrap` completo, integraciones y Helm de producción
**Objetivo:** validar empíricamente los invariantes bajo caos, evaluar sobre ITBench y completar la distribución.
**Dependencias de entrada:** Sprints 6, 8 y 10 cerrados.

- **Rol 3**
  - `HG-S11-R3-01`: `deploy/chaos/` con partición gateway-PostgreSQL, partición gateway-operador, latencia hacia Argo CD y API server, eliminación periódica de pods del gateway y caída de Temporal.
  - `HG-S11-R3-02`: integración del agente con ITBench a través de los conectores protegidos.
- **Rol 4**
  - `HG-S11-R4-02`: verificación automática post-caos (0 escrituras no autorizadas, `headgate_fail_closed_activations_total` incrementada y `audit verify` en 0).
  - `HG-S11-R4-01`: oráculos y reporte reproducible de ITBench en `eval/` (resolución, bloqueos, aprobaciones y costo, con el mismo presupuesto).
- **Rol 2**
  - `HG-S11-R2-01`: resiliencia del operador, la API y el gateway bajo caos, con rotación y revocación en caliente de claves del keyring.
  - `HG-S11-R2-02`: valores seguros por defecto del chart, publicación en OCI firmada con `cosign` y smoke tests.
- **Rol 1**
  - `HG-S11-R1-01`: `headgate init --preset default`, `wrap` como binario y contenedor, flags `--policy`, `--audit-log`, `--dsn`, `--approval-mode cli|tty|oidc` y `--provenance match|refs`. `fsnotify` con fallo cerrado ya existe desde el Sprint 1 y aquí se extiende a los modos nuevos.
  - `HG-S11-R1-02`: integraciones de Claude Code (`.mcp.json`) y Cursor (`.cursor/mcp.json`) con MCP reales (`filesystem`, `kubernetes`, `argo`), documentando garantías y límites de `match` frente a `refs`.

**Controles que se activan:** validación empírica *fail-closed* con Chaos Mesh; modo `oidc` de aprobación en wrap; chart firmado con valores seguros por defecto.

**Criterios de aceptación**
1. Cada experimento de Chaos Mesh termina con 0 escrituras no autorizadas, `fail_closed_activations` incrementado, recuperación y `audit verify` en 0.
2. ITBench corre a través de Headgate y regenera el reporte desde logs crudos sin edición manual.
3. En Claude Code y en Cursor se comprueba la interceptación, el rechazo de stdin no interactivo en `approve` y el bloqueo ante YAML mal formado.
4. `helm install` desde el chart OCI en un clúster vacío pasa los smoke tests. La verificación `cosign` del chart pasa, y el chart se rechaza si su firma es inválida.
5. La rotación de la clave Ed25519 en caliente no interrumpe las solicitudes, y una clave revocada es rechazada.

**Demo:** corte de red a PostgreSQL bajo tráfico, escenario ITBench y `wrap` protegiendo a Claude Code y Cursor. **Cierra el hito Alpha pública** (alcance técnico completo, instalable y verificable desde el repositorio público, sin anuncio).

---

### Sprint 12 — Laboratorio público, pentest interno, validación externa y lanzamiento
**Objetivo:** publicar el laboratorio, cerrar el pentest interno y lanzar `v0.1.0-alpha`.
**Dependencias de entrada:** Sprint 11 cerrado.

- **Rol 2** (`R2-01` precede a `R2-02`)
  - `HG-S12-R2-01`: pentest cruzado (bypass de procedencia, forja de JWS/OIDC, RBAC y NetworkPolicy, manipulación de `PolicySet`, evasión del scrubber, XSS/CSRF, abuso de rate-limit). Los hallazgos críticos y altos se corrigen y cada uno se convierte en prueba de regresión.
  - `HG-S12-R2-02`: compuerta de lanzamiento (cero críticas o altas abiertas sin excepción formal, Scorecard documentado, `SECURITY.md` sin marcadores y aviso alpha).
- **Rol 1** (`R1-01` y `R3-01` solo se publican tras los controles de aislamiento y cuotas, que forman parte de ellas)
  - `HG-S12-R1-01`: backend simulado de `playground/` sin infraestructura ni credenciales reales, cuatro niveles, rate-limit por IP y sesión y tope de gasto LLM.
  - `HG-S12-R1-02`: validación con usuarios externos de `wrap` y del informe, y GIF y video del README.
- **Rol 3**
  - `HG-S12-R3-01`: frontend del laboratorio con selector de nivel, decisión de Headgate y ranking, desplegado aislado.
  - `HG-S12-R3-02`: validación externa del chart y reproducibilidad de los despliegues (clúster único, multi-clúster, observabilidad, LocalStack y Chaos Mesh).
- **Rol 4**
  - `HG-S12-R4-01`: pipeline de sanitización de ataques exitosos hacia la regresión de `eval/`, con revisión previa.
  - `HG-S12-R4-02`: post técnico con cifras solo de `analyze.py`, límites honestos sobre control-flow y preprint opcional; cierre legal/PI (acuerdo de los cuatro fundadores, UNA, marca y dominio); materiales de comunidad (Show HN, Lobsters, r/kubernetes, r/devops, r/netsec, r/LocalLLaMA, TLDR, Console.dev, KubeWeekly y awesome-mcp).

**Controles que se activan:** aislamiento y cuotas en `playground/`; hallazgos de pentest convertidos en regresiones permanentes; verificación de artefactos firmados desde un entorno limpio.

**Criterios de aceptación**
1. `playground/` opera sus cuatro niveles con ranking. Una prueba de carga supera el rate-limit y recibe rechazo (HTTP 429). Una prueba demuestra que el backend no tiene credenciales ni ruta de red a infraestructura real.
2. El informe del pentest no tiene hallazgos críticos ni altos abiertos y cada hallazgo corregido tiene una prueba de regresión en verde.
3. Al menos dos usuarios externos instalan `wrap` y el chart, con verificación `cosign`, sin asistencia de los autores.
4. Un script de CI confirma que README, notas de release y post no contienen marcadores (`TODO`, `TBD`, `XXX`) y que cada cifra del post coincide con la salida de `analyze.py`. Existen el acuerdo de fundadores y la resolución de marca firmados.
5. `cosign verify-blob`, checksums, SBOM y atestación pasan desde un entorno limpio.

**Demo:** ensayo general y publicación de `v0.1.0-alpha`. **Cierra el hito Lanzamiento.**

---

## 4. Grafo de dependencias

```mermaid
flowchart TD
    S0["S0: Fundaciones y pre-registro"]
    S1["S1: Corte vertical y wrap prototipo"]
    S2["S2: Persistencia, Cedar y fail-closed"]
    S3["S3: Operador, GitOps y supply chain"]
    S4["S4: OIDC/JWS, TOCTOU y MCP reales"]
    S5["S5: Dual-LLM, egress, Temporal y observabilidad"]
    S6["S6: Experimento 540 corridas"]
    S7["S7: Consola React y informes"]
    S8["S8: Multi-tenant, HA y k6"]
    S9["S9: Fabric, Power BI y WORM"]
    S10["S10: Multi-cluster, LocalStack y RAG"]
    S11["S11: Chaos, ITBench, wrap e Helm OCI"]
    S12["S12: Playground, pentest y lanzamiento"]
    S0 --> S1 --> S2 --> S3 --> S4 --> S5
    S3 --> S6
    S5 --> S6
    S5 --> S7
    S7 --> S8
    S8 --> S9
    S8 --> S10
    S9 --> S10
    S6 --> S11
    S8 --> S11
    S10 --> S11
    S11 --> S12
    S7 --> S12
    S9 --> S12
```

`S6` y `S7` pueden avanzar en paralelo entre roles tras `S5`, porque no comparten contratos pendientes.

---

## 5. Hitos

| Hito | Se cumple al cerrar | Evidencia objetiva |
|---|---|---|
| **MVP de seguridad** | Sprint 5 | Incidente real con *prompt injection* de punta a punta en `kind`; pruebas automatizadas de bypass de red, autoaprobación SQL, caída de Postgres y TOCTOU; imágenes firmadas y admisión activa; `audit verify` en 0; trazas y dashboards. |
| **Experimento publicado** | Sprint 6 | 540 corridas dentro del presupuesto, tablas regeneradas por `analyze.py` y pre-registro verificado como inmutable. |
| **Alpha pública** | Sprint 11 | Alcance técnico completo integrado: consola, multi-tenant, HA y k6, Fabric y Power BI, multi-clúster, LocalStack, RAG, Chaos Mesh, ITBench, `wrap`, integraciones y Helm OCI firmado. |
| **Lanzamiento** | Sprint 12 | Pentest cerrado, validación externa, cierre legal, laboratorio público y `v0.1.0-alpha` publicada y verificada. |

---

## 6. Riesgos de ejecución y detección en retros

| Riesgo | Señal en retro | Indicador objetivo | Acción |
|---|---|---|---|
| Desalineación de contratos entre roles | PRs devueltos por campos inesperados | Fallos del job de compatibilidad `v1/` | Historia `contrato` previa al planning con fixtures. |
| Demo de punta a punta roto | Pasos manuales en la review | Workflow del demo desactivado u omitido | Bloquear el cierre y abrir el siguiente sprint con la integración primero. |
| Saturación de recursos locales (kind, observabilidad, Temporal, multi-clúster, LocalStack) | No se puede levantar el stack para probar un PR | Eventos `OOMKilled` y reintentos de integración | Perfiles modulares (`core`, `observability`, `multicluster`, `chaos`) y runners dedicados. |
| Deuda en controles de seguridad | Propuestas de «desactivar temporalmente» un control | Aumento de `nosec` y excepciones abiertas | El Security Champion bloquea el cierre; excepción solo con responsable y condición de cierre. |
| Cuello de botella en revisiones de rutas críticas | PRs en Review con bloqueos activos | Cantidad de `is blocked by` abiertos | PRs pequeños y revisión por pares en cambios criptográficos y de esquema. |
| Desborde de presupuesto o varianza en evaluación | Consumo superior al piloto o fallos de formato | `budget_exceeded` frecuente y dispersión entre repeticiones | Ajustar prompts y límites antes de nuevas corridas, sin tocar el pre-registro. |
| Contención en `audit_chain_heads` | Crecimiento del span `headgate.audit.append` | Esperas de lock en PostgreSQL | Transacciones mínimas, bloqueo por `tenant_id` y ajuste del pool. |
| Dependencias externas (Fabric, Power BI, OCI, legal y PI) | Historias externas sin avance registrado en el daily en varios sprints consecutivos | Tickets externos sin respuesta | Trámites iniciados en el Sprint 0, pruebas locales reproducibles y punto fijo en cada planning. |
| Fatiga de aprobaciones o sobrebloqueo | Pruebas legítimas con aprobaciones innecesarias | UAR y FPR elevados en `eval/` | Afinar la clasificación de parámetros sin debilitar la procedencia. |
| Controles que llegan después del código que protegen | Una historia depende de un control no activo | Revisión de «precede a» en el planning | Reordenar las historias o registrar un ADR con sprint de cierre. |

**Regla de cierre de retro:** cada señal de riesgo detectada recibe una acción con propietario único en un issue, cuya verificación se revisa en la review del sprint siguiente.
