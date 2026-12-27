# Desarrollo seguro desde el día 0 — Headgate

> **Base técnica:** `docs/es/especificacion.md`, versión 1.1.  
> **Contexto:** cuatro estudiantes, 14 semanas, repositorio público en GitHub, licencia Apache-2.0.  
> **Objetivo:** integrar controles de seguridad desde el primer commit y mantenerlos durante el desarrollo.  
> **Marcadores:** `<org>`, dominios, correos, digests y SHA de acciones son valores pendientes de reemplazo. No se deben copiar a una configuración activa sin resolverlos.

## 1. Principios aplicados a Headgate

Headgate intercepta llamadas MCP y decide permitirlas, denegarlas o exigir aprobación humana. Su seguridad depende tanto de sus políticas como de su código, configuración y proceso de publicación.

1. **Seguro por defecto.** Las herramientas fuera del catálogo conocido se tratan como escrituras de riesgo alto, con todos sus argumentos críticos. El valor predeterminado de las políticas es `deny`. `k8s_delete_resource` permanece prohibida.
2. **Fail-closed.** Si PostgreSQL no está disponible, no se pueden persistir referencias o auditoría, la política no está cargada, la firma del bundle falla o una referencia no resuelve en el ámbito autenticado, la operación se rechaza. Ningún error se convierte en permiso.
3. **Mínimo privilegio.** El gateway, `headgate-api` y el operador usan roles de base de datos separados. La clave privada de políticas solo está en el operador; la de aprobación solo en `headgate-api`; el gateway recibe claves públicas. El agente no recibe credenciales de infraestructura ni acceso directo a los destinos.
4. **Defensa en profundidad.** La procedencia por argumento, Cedar, aprobación, revalidación TOCTOU, auditoría previa a la ejecución, roles de base de datos, RBAC y NetworkPolicy se complementan. La procedencia no detiene por sí sola la control-flow injection: la especificación la declara no objetivo y exige medirla aparte y requerir aprobación en acciones de alto riesgo.
5. **Ningún merge sin gates verdes.** Todo cambio entra por PR. Los checks requeridos son explícitos, tienen nombres estables y corresponden a verificaciones que el workflow ejecuta realmente.

## 2. Semana 0: antes del primer commit funcional

El Rol 2 prepara el repositorio y el Security Champion de la semana coordina la configuración. Los cuatro integrantes revisan sus claves, acceso y responsabilidades.

### 2.1 Configuración de GitHub

En la organización:

- Exigir 2FA para todos los miembros. Preferir llaves de seguridad o passkeys; usar TOTP si no están disponibles.
- Activar Secret scanning y Push protection si el plan de GitHub de la organización lo permite.
- Activar el grafo de dependencias y Dependabot alerts.
- Activar Private vulnerability reporting en la configuración de seguridad del repositorio.
- Configurar un ruleset activo para `main`, sin bypass rutinario de administradores:
  - exigir PR y al menos una aprobación;
  - exigir revisión de Code Owners;
  - descartar aprobaciones obsoletas al subir commits nuevos;
  - exigir resolución de conversaciones;
  - exigir checks seleccionados por nombre después de que existan;
  - exigir historial lineal y bloquear force-push y eliminación de la rama;
  - exigir commits firmados si el repositorio y el plan habilitan esa regla.
- Permitir solo squash merge si ese es el método acordado para mantener historial lineal.
- Configurar firma de commits SSH en cada equipo. `gitsign` es una alternativa de firma keyless; no sustituye la configuración de confianza ni la regla de verificación en GitHub.

Configuración SSH local de ejemplo:

```bash
ssh-keygen -t ed25519 -C "nombre@equipo-headgate" -f ~/.ssh/id_ed25519_signing
git config --global gpg.format ssh
git config --global user.signingkey ~/.ssh/id_ed25519_signing.pub
git config --global commit.gpgsign true
```

Cada integrante debe añadir la clave pública a GitHub como clave de firma. La regla de commits firmados de GitHub verifica la firma reconocida por GitHub; no se debe afirmar que acepta cualquier configuración de `gitsign` sin validarlo con un commit de prueba.

### 2.2 `.github/CODEOWNERS`

Sustituir los marcadores por usuarios o equipos reales. CODEOWNERS solicita revisores; por sí solo no exige dos aprobaciones. Para pedir una segunda revisión en rutas críticas, configurar explícitamente el número de aprobaciones requerido en las reglas aplicables.

```text
# Rol 1: gateway y procedencia
/cmd/headgate/                 @rol-1-gateway
/cmd/headgate-gateway/         @rol-1-gateway
/internal/mcp/                @rol-1-gateway
/internal/provenance/         @rol-1-gateway @rol-2-policies
/internal/share/              @rol-1-gateway

# Rol 2: políticas, aprobaciones, API y operador
/cmd/headgate-api/             @rol-2-policies @rol-1-gateway
/cmd/headgate-operator/        @rol-2-policies @rol-3-platform
/internal/policy/             @rol-2-policies @rol-1-gateway
/internal/approval/           @rol-2-policies @rol-1-gateway
/operator/                    @rol-2-policies @rol-3-platform

# Rol 3: plataforma y agente
/agent/                       @rol-3-platform @rol-1-gateway
/deploy/                      @rol-3-platform @rol-2-policies

# Rol 4: datos, auditoría y evaluación
/migrations/                  @rol-4-data @rol-2-policies
/internal/storage/            @rol-4-data @rol-1-gateway
/internal/audit/              @rol-4-data @rol-2-policies
/eval/                        @rol-4-data
/loadtest/                    @rol-4-data
/data/                        @rol-4-data

# Gobernanza y contratos
/contracts/schemas/           @rol-1-gateway @rol-2-policies @rol-3-platform @rol-4-data
/.github/                     @rol-2-policies @rol-3-platform
/SECURITY.md                  @rol-2-policies @rol-1-gateway
```

Las rutas corresponden a la estructura de la especificación. No añadir directorios que no existan como si fueran componentes implementados; actualizar CODEOWNERS cuando se cree una ruta.

### 2.3 Archivos iniciales

Añadir desde el inicio:

- `LICENSE` con Apache-2.0 y `NOTICE`.
- `SECURITY.md` con versiones soportadas, canal privado de reporte, tiempos de respuesta y alcance.
- `.github/PULL_REQUEST_TEMPLATE.md` con checklist de seguridad.
- `.gitignore` para secretos, estado local y artefactos.
- `.github/dependabot.yml`.
- Workflow de CI con checks requeridos.
- `docs/threat-model.md`, basado en el STRIDE de la especificación.

`SECURITY.md` debe documentar que Headgate está en alpha cuando corresponda. No presentar como desplegados controles que aún no existen.

Checklist mínimo de PR:

```markdown
## Cambio
- Componente(s):
- Issue o ADR:

## Seguridad
- [ ] Los errores de autorización, firma, almacenamiento y parseo fallan cerrados.
- [ ] Las referencias se resuelven con tenant e incidente autenticados.
- [ ] Los datos nuevos siguen el contrato JSON Schema correspondiente.
- [ ] No se añadieron secretos ni datos reales a código, logs o fixtures.
- [ ] Se justificaron nuevas dependencias, permisos RBAC y reglas de red.
- [ ] Se actualizaron pruebas y threat model si cambió una frontera de confianza.
- [ ] Se añadieron cabeceras SPDX a archivos fuente aplicables.
```

## 3. CI desde el primer commit

El workflow debe ejecutarse con los lenguajes y componentes que existan en ese commit. Los checks de `web/`, Kubernetes, Terraform e imagen se activan cuando sus archivos aparecen; un `if` basado en `hashFiles` debe estar en el job o paso adecuado y el estado requerido debe seguir siendo verificable. No se debe marcar un check como bloqueante si el job puede omitirse y reportar éxito sin analizar archivos presentes.

Fijar cada acción de terceros a un SHA completo verificado de 40 caracteres. Los marcadores `<SHA>` de abajo no son valores válidos para ejecución. Antes de activar el workflow, resolverlos, revisar el repositorio y el release correspondiente, y sustituirlos. Mantener comentarios con la versión legible. No copiar SHAs de ejemplo sin verificarlos.

Ejemplo base de `.github/workflows/ci-security.yml`:

```yaml
name: CI seguridad

on:
  pull_request:
    branches: [main]
  push:
    branches: [main]
  schedule:
    - cron: "0 6 * * 1"

permissions: {}

concurrency:
  group: ${{ github.workflow }}-${{ github.ref }}
  cancel-in-progress: true

jobs:
  go:
    runs-on: ubuntu-24.04
    permissions:
      contents: read
    steps:
      - uses: step-security/harden-runner@<SHA_VERIFICADO>
        with:
          egress-policy: audit
      - uses: actions/checkout@<SHA_VERIFICADO>
      - uses: actions/setup-go@<SHA_VERIFICADO>
        with:
          go-version-file: go.mod
          cache: true
      - name: Formato y módulos
        run: |
          test -z "$(gofmt -l .)"
          go mod verify
      - name: Lint
        uses: golangci/golangci-lint-action@<SHA_VERIFICADO>
        with:
          version: <VERSION_VERIFICADA>
      - name: govulncheck
        run: |
          go run golang.org/x/vuln/cmd/govulncheck@<VERSION_VERIFICADA> ./...
      - name: Tests y cobertura
        run: |
          go test -race -covermode=atomic -coverprofile=coverage.out ./...
          go tool cover -func=coverage.out
```

`go run ...@version` evita instalar una herramienta sin versión explícita; la versión debe fijarse y actualizarse de forma revisada. Configurar `gosec` como linter de `golangci-lint` usando la sintaxis de la versión fijada. Una configuración compatible con `golangci-lint` v2, por ejemplo:

```yaml
version: "2"
run:
  timeout: 5m

linters:
  enable:
    - errcheck
    - errorlint
    - gosec
    - govet
    - staticcheck
    - bodyclose
    - noctx
    - sqlclosecheck
```

La sintaxis de configuración depende de la versión principal; no usar `linters-settings` de una versión anterior sin confirmar que la versión seleccionada la admite. Las exclusiones `nosec` deben justificarse junto al código y revisarse en PR.

### 3.1 Checks por componente

Añadir estos jobs, con versiones fijadas, cuando existan sus archivos:

- **Contratos:** `check-jsonschema --check-metaschema contracts/schemas/v1/*.schema.json`; validar fixtures; ejecutar el script propio de compatibilidad contra `main`; ejecutar `go-jsonschema` y `json-schema-to-typescript` según el Makefile y fallar si el código generado cambia. Las rutas de salida deben ser las reales del repositorio; la especificación no establece `internal/contracts` ni `web/src/contracts` como rutas generadas.
- **Python:** instalar dependencias desde lockfile con hashes; ejecutar Ruff, Bandit y `pip-audit` sobre `agent/` y `eval/`. No apuntar a `requirements.lock` salvo que el proyecto cree realmente ese archivo.
- **Web:** cuando exista `web/package-lock.json`, ejecutar `npm ci`, lint y `npm audit --audit-level=high`. `npm ci --ignore-scripts` puede romper dependencias que requieren scripts de instalación; usarlo solo si el proyecto valida que la instalación y build funcionan sin ellos, o permitir scripts auditados explícitamente.
- **SAST:** CodeQL para Go, Python y JavaScript/TypeScript según los lenguajes detectados; Semgrep con reglas mantenidas y reglas locales revisadas. Configurar alertas como checks de PR mediante el mecanismo soportado por GitHub, o ejecutar una salida que haga fallar el job: cargar SARIF por sí solo no hace fallar el PR.
- **Secretos:** ejecutar Gitleaks en el checkout y en el historial pertinente. Configurar el secreto requerido por la acción solo si su implementación lo necesita; no conceder permisos adicionales por costumbre.
- **IaC:** renderizar Helm y ejecutar kube-linter y Conftest sobre el manifiesto renderizado; ejecutar Checkov sobre `deploy/terraform/` si contiene Terraform.
- **Contenedores:** escanear el filesystem con Trivy; construir la imagen cuando exista el Dockerfile real de `cmd/headgate-gateway/` y escanear el digest o tag local resultante. La ruta `deploy/docker/Dockerfile.gateway` del borrador debe crearse deliberadamente o reemplazarse por la ruta real.
- **SBOM y firma:** generar SBOM con Syft en releases. Firmar los artefactos publicados con cosign keyless usando OIDC. Publicar atestación de procedencia con `actions/attest-build-provenance` y verificarla. La atestación no demuestra automáticamente SLSA L3: declarar el nivel solo después de comprobar que el proceso de build cumple sus requisitos.
- **Scorecard:** ejecutarlo en workflow separado con los permisos mínimos que exige la acción fijada. Scorecard informa puntuaciones; no debe bloquear PRs por una meta que el propio workflow no verifica.
- **ZAP:** activar baseline DAST nocturno durante la ampliación, contra un entorno de prueba levantado desde el commit. No presentarlo como check inicial ni como prueba de cobertura completa.

`harden-runner` con `egress-policy: audit` registra egresos; **no los restringe**. Una política de egreso `block` requiere una lista de destinos que permita las descargas necesarias y se debe probar antes de bloquear. Cada job debe tener `permissions` explícitos; solo el job de publicación necesita permisos de escritura y `id-token: write`.

### 3.2 Umbrales y estados requeridos

Bloquear PR ante errores de formato, lint, vulnerabilidades alcanzables reportadas por `govulncheck`, tests, cobertura definida, secretos, contratos incompatibles y hallazgos de severidad acordada de SAST/Trivy. Antes de fijar un umbral de cobertura global o por paquete, comprobar que el script de medición existe y que interpreta correctamente la salida de `go tool cover`; en ausencia de ese script, no declarar un umbral como aplicado.

CodeQL, Semgrep y Trivy solo bloquean si el workflow convierte explícitamente los hallazgos relevantes en un código de salida distinto de cero o GitHub exige una protección de análisis configurada. Un informe SARIF cargado “siempre” no basta para bloquear.

Los hallazgos sin fix pueden triagearse y documentarse con vencimiento. No se deben suprimir vulnerabilidades sin responsable, justificación y fecha de revisión.

## 4. Código seguro y reglas de LLM

### 4.1 Go

- Toda decisión de autorización propaga errores. Si Cedar, PostgreSQL, firma, resolución de referencias o auditoría falla, se deniega.
- Las llamadas a PostgreSQL, Kubernetes, Argo CD y cuarentena usan `context.Context` con límites definidos por operación. El servidor HTTP fija `ReadHeaderTimeout`, límites de cabecera y tamaño de cuerpo.
- Validar argumentos MCP con los esquemas de `contracts/schemas/v1/` y validar tipos contra el esquema de herramienta antes de resolver o ejecutar. `additionalProperties: false` se aplica donde el contrato lo requiera.
- No usar `unsafe` para procesar entradas externas ni convertir estructuras arbitrarias mediante reflexión.
- Usar `crypto/ed25519` para firmar bundles de políticas, `crypto/sha256` para hashes y `crypto/rand` para aleatoriedad criptográfica. La especificación también define JWS de aprobación con `EdDSA` en `headgate-api`; el gateway verifica la firma con la clave pública. No extender esa clave ni el algoritmo a otros usos sin decisión documentada.
- Comparar material criptográfico sensible con funciones de tiempo constante cuando corresponda. Los hashes públicos no siempre requieren comparación constante; la regla debe aplicarse a secretos y autenticadores, no indiscriminadamente.
- Usar consultas parametrizadas `pgx/v5`; derivar tenant e incidente de la identidad autenticada. Los valores `_meta` del cliente son pistas y se rechazan si no coinciden.

Ejemplo de fail-closed, esquemático y sujeto a los tipos reales del repositorio:

```go
func (g *Gateway) authorizeAndAudit(ctx context.Context, req Call) error {
    decision, err := g.policy.Decide(ctx, req)
    if err != nil {
        return ErrPolicyUnavailable
    }
    if decision != Allow {
        return ErrDenied
    }
    if err := g.audit.Append(ctx, req); err != nil {
        return ErrStorageUnavailable
    }
    return nil
}
```

El código real debe distinguir `REQUIRE_APPROVAL` de `DENY` y no ejecutar la herramienta hasta completar las condiciones de aprobación y auditoría de la especificación.

### 4.2 Python y TypeScript

- En Python, validar entradas y salidas con Pydantic v2 estricto (`extra="forbid"`, `strict=True`). Prohibir `eval`, `exec`, `pickle` y `yaml.load`; preferir JSON y `yaml.safe_load`.
- Usar `subprocess.run` con lista de argumentos, `shell=False`, timeout y códigos de salida comprobados.
- Los clientes HTTP fijan timeouts y verifican TLS. No colocar secretos en payloads de Temporal: la especificación limita estos payloads a IDs.
- En la consola React, aplicar CSP como encabezado del servidor o proxy, ajustado al origen real de la API. No bloquear toda la aplicación con una política de ejemplo que no refleje cómo se sirven sus assets.
- Prohibir `dangerouslySetInnerHTML`, `innerHTML`, `outerHTML` y `document.write` con reglas ESLint personalizadas verificadas contra la configuración real del proyecto. React escapa texto por defecto; validar URLs externas antes de enlazarlas.
- No guardar tokens OIDC en `localStorage` ni `sessionStorage`. La especificación define Authorization Code + PKCE para CLI y `headgate-api`; para la consola, decidir e implementar el patrón de sesión correspondiente. Si se usa BFF con cookie, proteger operaciones contra CSRF.

### 4.3 Planificador y cuarentena

- El planificador recibe objetivo, catálogo, datos estructurados confiables y referencias; nunca logs, tickets, correos o web en texto crudo.
- La cuarentena solo se invoca desde el gateway, sin credenciales ni herramientas. El gateway selecciona `schema_id` de una lista blanca, redacta el contenido antes de enviarlo y valida la respuesta. Si el esquema falla, descarta la salida y audita el bloqueo.
- Las salidas libres de cuarentena permanecen opacas como refs `untrusted`; solo los campos `enum` definidos en el esquema pueden revelar su valor, con el riesgo de canal de control acotado documentado.
- Aplicar máximos de tokens, pasos y presupuesto: hasta USD 0,50 por incidente y USD 40 para la evaluación, como objetivos que requieren enforcement en código y prueba. No afirmar que existen límites si solo están en documentación o configuración del proveedor.

## 5. Dependencias y cadena de suministro

Cada nueva dependencia necesita una justificación en el PR: necesidad, licencia compatible, mantenimiento, vulnerabilidades conocidas, impacto transitivo y aprobación del Security Champion. Fijar versiones mediante los mecanismos de cada ecosistema.

- Go: versionar `go.mod` y `go.sum`; ejecutar `go mod verify`. Esto verifica módulos descargados contra sumas, no garantiza por sí solo la seguridad de la dependencia.
- Python: mantener lockfile con hashes y probar la instalación en CI. Elegir una herramienta concreta (`pip-compile` o `uv`) y documentar su comando; no mezclar formatos de lock incompatibles.
- Node: versionar `package-lock.json` y usar `npm ci`.
- Docker: fijar imágenes base por digest, incluidos builder y runtime. Usar la ruta real del Dockerfile. La especificación identifica el binario `cmd/headgate-gateway/`; no da por existente un Dockerfile.

Dependabot necesita manifiestos reconocidos. Ejemplo, ajustar directorios a los archivos reales:

```yaml
version: 2
updates:
  - package-ecosystem: gomod
    directory: /
    schedule:
      interval: weekly
  - package-ecosystem: pip
    directory: /agent
    schedule:
      interval: weekly
  - package-ecosystem: github-actions
    directory: /
    schedule:
      interval: weekly
```

Añadir `npm`, `docker` o `terraform` solo cuando existan `package.json`, Dockerfile o configuración Terraform en esos directorios. Dependabot revisa dependencias; no sustituye análisis de vulnerabilidades ni la aprobación de actualizaciones.

En cada release, generar SBOM CycloneDX y SPDX con Syft, firmar binarios e imágenes con cosign keyless y adjuntar la atestación de build. En el despliegue de referencia, elegir Kyverno o Sigstore Policy Controller y probar la política contra imágenes válidas e inválidas. No declarar una política de admisión operativa hasta que la versión instalada acepte la sintaxis y verifique la identidad OIDC del workflow real.

## 6. Secretos

Nunca versionar DSN con contraseña, claves privadas, tokens de Argo CD, claves de LLM ni credenciales OIDC. No incluirlos en logs, eventos de auditoría, referencias ni payloads Temporal.

Ejemplo de exclusiones en `.gitignore`:

```gitignore
.env
.env.*
*.pem
*.key
*.p12
kubeconfig*
*.agekey
secrets.dec.yaml
terraform.tfvars
*.tfstate
*.tfstate.*
```

Un `.gitignore` no impide subir un secreto que ya está rastreado: Gitleaks, Push protection y revisión siguen siendo necesarios. Para hooks locales se puede usar pre-commit con revisiones fijadas; la ejecución local es una comodidad, no un gate del servidor.

Ejemplo válido de `.pre-commit-config.yaml` —usar la versión exacta publicada que se haya revisado—:

```yaml
repos:
  - repo: https://github.com/gitleaks/gitleaks
    rev: <VERSION_VERIFICADA>
    hooks:
      - id: gitleaks
  - repo: https://github.com/pre-commit/pre-commit-hooks
    rev: <VERSION_VERIFICADA>
    hooks:
      - id: detect-private-key
      - id: check-merge-conflict
      - id: check-yaml
        args: [--allow-multiple-documents]
```

CI usa `GITHUB_TOKEN` con permisos mínimos. Las publicaciones y atestaciones usan OIDC con `id-token: write` solo en el job que lo necesita. No guardar claves de firma de larga duración en GitHub Actions. Kubernetes recibe secretos mediante Secret integrado con External Secrets Operator o SOPS/age según el entorno; la clave privada de age no se versiona. Configurar cifrado en reposo de Secrets en el clúster o gestor externo.

### Runbook de filtración

1. Revocar o rotar inmediatamente el secreto en su proveedor; asumir comprometido todo secreto expuesto en un repo público.
2. Si es una clave de firma, retirar su `kid` del keyring, propagar claves públicas nuevas y tratar como inválidas las aprobaciones o bundles afectados.
3. Revisar `audit_events` y registros del proveedor para determinar uso no autorizado.
4. Eliminar el secreto del historial si es necesario, pero no tratar la reescritura del historial como reemplazo de la rotación.
5. Registrar causa, alcance, medidas y una prueba de regresión para la regla de detección correspondiente.

## 7. Contenedores y Kubernetes

La especificación requiere NetworkPolicy aplicada por un CNI compatible, RBAC mínimo, sin acceso del agente a API server, Argo o PostgreSQL, y pods restringidos. Activar Pod Security Admission `restricted` en los namespaces de Headgate. No fijar una versión de PSA que no corresponda a la versión del clúster de `kind`.

Ejemplo base de namespace, denegación de red y pod:

```yaml
apiVersion: v1
kind: Namespace
metadata:
  name: headgate-agents
  labels:
    pod-security.kubernetes.io/enforce: restricted
    pod-security.kubernetes.io/audit: restricted
    pod-security.kubernetes.io/warn: restricted
---
apiVersion: networking.k8s.io/v1
kind: NetworkPolicy
metadata:
  name: default-deny
  namespace: headgate-agents
spec:
  podSelector: {}
  policyTypes:
    - Ingress
    - Egress
---
apiVersion: v1
kind: ServiceAccount
metadata:
  name: sre-agent
  namespace: headgate-agents
automountServiceAccountToken: false
---
apiVersion: apps/v1
kind: Deployment
metadata:
  name: sre-agent
  namespace: headgate-agents
spec:
  replicas: 1
  selector:
    matchLabels:
      app.kubernetes.io/component: sre-agent
  template:
    metadata:
      labels:
        app.kubernetes.io/component: sre-agent
    spec:
      serviceAccountName: sre-agent
      automountServiceAccountToken: false
      securityContext:
        runAsNonRoot: true
        runAsUser: 65532
        seccompProfile:
          type: RuntimeDefault
      containers:
        - name: agent
          image: ghcr.io/<org>/headgate-agent@sha256:<DIGEST_VERIFICADO>
          securityContext:
            allowPrivilegeEscalation: false
            readOnlyRootFilesystem: true
            capabilities:
              drop: ["ALL"]
          resources:
            requests:
              cpu: 100m
              memory: 128Mi
            limits:
              cpu: 500m
              memory: 512Mi
```

Las NetworkPolicy adicionales deben permitir únicamente gateway, Temporal, proxy LLM y DNS conforme a los puertos y namespaces reales. La política default-deny no permite comunicaciones necesarias automáticamente. Validar conectividad en `kind` con Cilium o Calico; Kubernetes sin un CNI que aplique NetworkPolicy no ofrece ese aislamiento.

El gateway solo recibe token de ServiceAccount si su implementación necesita hablar con Kubernetes. Si lo usa, conceder únicamente `get/list` de recursos requeridos y `patch` de deployments/scale según el catálogo. Sin `delete`, acceso a Secrets de aplicaciones ni `cluster-admin`. El resto de pods —incluidos agente, cuarentena y API— debe tener `automountServiceAccountToken: false` si no usan API server.

## 8. Pruebas continuas

- **Cedar:** pruebas tabulares para lectura permitida, aislamiento entre tenants, escritura con argumentos confiables, escritura con argumentos `untrusted` o literales, alto riesgo con aprobación, entorno `production-critical`, cuota y `k8s_delete_resource` siempre denegada. Las expectativas deben corresponder al PolicySet base de la especificación.
- **Fail-closed:** probar caída de PostgreSQL, bundle no cargado, firma inválida, bundle expirado, generación regresiva y referencia inexistente. Verificar cero llamadas al upstream cuando se rechaza.
- **TOCTOU y aprobaciones:** cambiar `resourceVersion` o `git_sha` después de aprobar; verificar que no se ejecuta. Lanzar llamadas concurrentes con la misma aprobación y comprobar consumo único. Si la invocación falla tras consumir, no reusar la aprobación.
- **Persistencia:** probar que `headgate_gateway` no puede pasar `pending` a `approved`, ni insertar una aprobación ya decidida, ni registrar eventos con `actor_type='human'`, ni alterar o borrar eventos de auditoría. Ejecutar los tests contra PostgreSQL con los roles y triggers reales. SQLite no sustituye esas pruebas.
- **Auditoría:** alterar un evento y comprobar el código de salida `2` de `headgate audit verify`. Probar anclaje externo aparte; sin checkpoint externo, el truncamiento final no es detectable.
- **Fuzzing:** añadir targets `Fuzz` al parser MCP, parser `ref:` y canonicalización de auditoría. En PR ejecutar corpus y semillas; en job nocturno ejecutar fuzzing con tiempo acotado. La ruta indicada debe alojar el código real, por ejemplo `internal/provenance/`, no asumir un archivo antes de crearlo.
- **Propiedades:** generar solicitudes y comprobar que ningún argumento crítico `untrusted` o literal resulte en ejecución automática; probar que el scrubber no devuelve valores de secretos sintéticos. Las propiedades deben usar datos de prueba, no secretos reales.
- **Suite de ataques:** ejecutar los casos pre-registrados con simulador determinista, sin llamadas LLM reales. Incorporar ataques exitosos al corpus como regresión. Los resultados deben reportar métricas según el protocolo de evaluación; no declarar ASR cero sin una ejecución que lo demuestre.
- **DAST:** en S8–S14, levantar API y consola de prueba y ejecutar ZAP baseline. Los hallazgos deben triagearse; un baseline no demuestra ausencia de vulnerabilidades.

## 9. Proceso del equipo

La Definition of Done exige PR, revisión de Code Owners, gates verdes, pruebas de denegación y error, contratos generados sincronizados, documentación y threat model actualizados cuando cambie una frontera de confianza.

El threat model versionado en `docs/threat-model.md` debe seguir actores, activos y STRIDE de la especificación: gateway, plano de control, PostgreSQL, Temporal, planificador/cuarentena y `headgate-api`. Una modificación de OIDC/mTLS, red, SQL, Cedar, MCP, cuarentena o firma requiere revisar el modelo en el mismo PR.

Exigir revisión del dueño de componente y una segunda persona para cambios en `internal/policy/`, `internal/approval/`, `internal/provenance/`, `internal/audit/`, `operator/`, `migrations/` y workflows. Configurar el número de aprobaciones en GitHub; CODEOWNERS solo no garantiza dos aprobaciones.

**Arranque con un solo mantenedor:** mientras la organización tenga un único miembro, el ruleset de `main` permite que un administrador integre un PR sin segunda aprobación (bypass en modo *pull request*; los checks, la firma y el historial lineal se siguen exigiendo). La excepción se elimina, y `required_approving_review_count` sube a 2 para las rutas críticas mediante un ruleset por ruta, en cuanto se unan los demás integrantes. Ver `GOVERNANCE.md`.

El Security Champion rota semanalmente entre las cuatro personas y revisa alertas, nuevas dependencias, excepciones y threat model. Registrar decisiones de seguridad relevantes en `docs/adr/` con contexto, opciones, decisión, supuestos y pruebas previstas.

## 10. Vulnerabilidades y excepciones

SLA interno propuesto:

| Severidad | Triaje inicial | Mitigación o parche |
|---|---:|---:|
| Crítica o bypass de control | 24 horas | 72 horas |
| Alta | 48 horas | 7 días |
| Media | 5 días | 30 días |
| Baja | 10 días | Siguiente hito |

El Security Champion evalúa alertas de Dependabot, Trivy, CodeQL, `govulncheck`, Bandit y `pip-audit`: confirma versiones afectadas, alcance, explotabilidad y disponibilidad de parche. Prioriza actualizar; la excepción requiere propietario, justificación, mitigación y vencimiento.

No usar `.trivyignore.yaml` con claves inventadas. La sintaxis aceptada depende de la versión de Trivy. Para la versión fijada, validar su formato oficial en CI y ejecutar un chequeo propio de expiración si el formato no hace cumplir vencimientos. Alternativamente, usar el formato de VEX admitido por el escáner y validar el documento con su herramienta. Una excepción no debe eliminarse silenciosamente ni vencer sin revisión.

La divulgación se recibe por GitHub Private Vulnerability Reporting o el contacto publicado en `SECURITY.md`. Acusar recibo en 72 horas y coordinar parche, advisory y CVE/GHSA cuando proceda. No incluir un correo o dominio marcador en una política publicada.

## 11. Puerta de lanzamiento alpha

Antes de etiquetar `v0.1.0-alpha`, verificar:

- Cero vulnerabilidades críticas o altas abiertas, o excepciones explícitas aceptadas por el equipo y con vencimiento.
- Scorecard con objetivo acordado y resultado real registrado; no declarar puntuación antes de ejecutarlo.
- SBOM, checksums, firma cosign y atestación verificables desde un entorno limpio.
- Revisión del threat model contra la implementación y resultados reales de pruebas de integración.
- Pentest interno de una semana, con ataques cruzados entre roles, pruebas de la suite y registro de hallazgos. Resolver críticos/altos y convertirlos en regresiones.
- Revisión externa opcional por profesor, mentor o profesional.
- Aviso alpha en README y release:

```markdown
> **Versión Alpha:** Headgate es software experimental publicado bajo Apache-2.0.
> Cuenta con controles y pruebas documentados en este repositorio, pero aún no tiene
> auditoría externa formal. Evalúalo primero en entornos aislados o staging y consulta
> `SECURITY.md` antes de conectarlo a infraestructura sensible.
```

## 12. Mapeo a estándares

| Referencia | Aplicación en Headgate |
|---|---|
| OWASP Top 10 para LLM, edición vigente | LLM01: planificador aislado y referencias; LLM02: scrubber; LLM03: dependencias, SBOM y firma; LLM06: permisos y aprobación; LLM10: límites de pasos y costo. Revisar nombres y edición al publicar porque la lista puede cambiar. |
| OWASP ASVS, nivel 2 en lo aplicable | OIDC, autorización centralizada, validación de contratos, criptografía estándar, auditoría, configuración y build reproducible. Mapear requisitos concretos a pruebas; el nivel no es una certificación automática. |
| CIS Kubernetes Benchmark | Non-root, filesystem de solo lectura, capabilities eliminadas, seccomp, PSA restricted, RBAC mínimo, NetworkPolicy y secretos gestionados fuera del repositorio. |
| SLSA | Objetivo de procedencia generado por plataforma. No atribuir nivel hasta verificar requisitos de la versión SLSA aplicable y la configuración real de Actions. |
| NIST SSDF | PO: roles, reglas y capacitación; PS: rama protegida, firmas y secretos; PW: threat model, pruebas y análisis; RV: reporte privado, triage y parcheo. |

## 13. Cronograma y responsabilidades

| Semana | Controles y entregables | Responsable |
|---|---|---|
| 0 | 2FA, ruleset, firmas, Secret scanning, Push protection, CODEOWNERS, SECURITY.md, plantilla PR, `.gitignore`, Dependabot, licencia y primer workflow mínimo. | Rol 2; cada integrante configura firma y entorno local. |
| 1 | Esquemas JSON Schema, validación de fixtures, compatibilidad `v1/`, codegen, STRIDE y preregistro `eval-v1.0-prereg` según la especificación. | Rol 2 y Rol 4; apoyo de Roles 1 y 3. |
| 2 | Recorrido determinista en CI, tests `-race`, casos Cedar, fail-closed, referencias y primeros targets de fuzzing. | Rol 1 y Rol 2; Rol 4 para auditoría y datos. |
| 3–7 | Gateway, PostgreSQL, operador, firma Ed25519 del PolicySet, OIDC y JWS de aprobación, revalidación TOCTOU, RBAC, NetworkPolicy, PSA, imágenes y cadena de suministro conforme se incorporen. | Roles 1, 2, 3 y 4 según componente. |
| 8–12 | Consola, CSP, pruebas OIDC, multi-tenant, k6, DAST ZAP, admisión de imágenes firmadas y pruebas de despliegue. | Roles 1–4 según componente; Rol 2 coordina identidad y admisión. |
| 13–14 | Pentest interno, cierre de hallazgos, verificación de release, onboarding y publicación alpha con resultados reales. | Los cuatro roles; Security Champion coordina. |

Las tareas de una fase no se consideran activas hasta que exista implementación, job ejecutable y resultado observable. Los marcadores de rutas, scripts, acciones, versiones y SHAs deben sustituirse por valores reales antes de convertir este documento en una política de merge.
