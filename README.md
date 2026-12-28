# Flenoq CLI

Cliente independiente de la API pública de Flenoq. No necesita Go en la máquina
cliente si se instala un binario, ni acceso a PostgreSQL o Kubernetes.

## Desarrollo

Requiere Go 1.24+. Desde este repositorio:

```sh
go build -o .dev/bin/flenoq ./cmd/flenoq
go test -race ./...
go vet ./...
```

## Formato de salida

Los comandos muestran tablas o campos legibles por defecto. Para automatización,
solicita JSON explícitamente con la opción global antes del comando:

```sh
flenoq status
flenoq -o json status
flenoq -o json messages list
```

Las exportaciones de archivos, como `contacts export`, mantienen su formato CSV.
Los errores y el progreso se escriben en stderr.

## Conexión interactiva

```sh
flenoq login --url https://emails.example.com
flenoq workspace list
flenoq use-context Acme Production
flenoq templates list
```

Para usar los listados y contextos por nombre con una cuenta local, usa
`login --headless` (con la misma URL). El login de navegador solicita
consentimiento y selección de workspace; no proporciona la sesión de identidad
necesaria para descubrir todos los contextos. Por defecto
solo se piden permisos de lectura. Para enviar o configurar, solicita
explícitamente los permisos necesarios:

```sh
flenoq login --profile production --url https://emails.example.com \
  --scopes 'messages:read messages:send templates:read templates:write providers:read'
flenoq profile list
flenoq profile use production
flenoq messages send --to recipient@example.com --template-version VERSION_UUID \
  --var Name=Ana --idempotency-key welcome-001
flenoq logout
```

Cada login autoriza un workspace. Repite login con el mismo perfil para
autorizar otro. Con una sesión de identidad local, `workspace use NOMBRE`
selecciona el contexto y solicita consentimiento al usarlo por primera vez.
`profile add NAME --url URL`, `profile use NAME` y `profile remove NAME`
administran perfiles. Logout revoca la concesión del workspace actual.
Las credenciales se guardan en el keyring del sistema, no en el JSON de
configuración. Linux requiere Secret Service disponible; macOS usa Keychain y
Windows Credential Manager. Si no hay keyring, no se guarda una copia en texto.
Se exige HTTPS excepto en loopback. `FLENOQ_NO_BROWSER=1` imprime el enlace sin
abrir navegador; el callback requiere un navegador en la misma máquina.

Para el Compose local, configura la CA de desarrollo antes de iniciar sesión:

```sh
export FLENOQ_CA_FILE="/Users/mariopdev/Repos/Flenoq/repos/flenoq-server/.dev/certs/ca.crt"
flenoq login --url https://flenoq.localhost:8443
```

La variable se aplica también al intercambio y renovación OAuth y a la API.
Usa una ruta absoluta a tu CA confiable; no desactives la verificación TLS.
En instancias con certificados públicos normalmente no hace falta configurarla.

## Automatización

Para CI usa una clave de workspace de mínimo privilegio mediante
`FLENOQ_API_URL`, `FLENOQ_TENANT_ID`, `FLENOQ_WORKSPACE_ID` y
`FLENOQ_API_KEY` (inyectada por el gestor de secretos). Opcionalmente
`FLENOQ_CA_FILE` añade una CA confiable. No versionar claves. Los comandos
existentes siguen aceptando JSON de mensaje por stdin.

## Distribución

`python3 scripts/package.py 1.0.0` construye archivos para macOS, Linux y
Windows (amd64/arm64) y checksums SHA-256 en `dist/`. El workflow manual
produce artefactos, **no publica releases**. Tras autorizar y publicar una
versión y sus archivos, genera la fórmula para un tap:

```sh
python3 scripts/homebrew.py 1.0.0 Flenoq/flenoq-cli dist/checksums.txt > flenoq.rb
```

La fórmula debe publicarse en un tap autorizado antes de que `brew install`
funcione. Verificar los checksums y firmar los artefactos en el proceso de
publicación. No hay un tap o release publicado por este repositorio.

## Contactos y listas

Solicita `contacts:read`, `contacts:write`, `lists:read` y/o `lists:write`
en el login según las operaciones necesarias. Ejemplos:

```sh
flenoq contacts list --search example
printf '%s' '{"email":"ana@example.test","profile":{"first_name":"Ana"}}' | flenoq contacts upsert
flenoq contacts lists
printf '%s' '{"name":"Noticias","public":true}' | flenoq contacts save-list
printf '%s' '{"status":"subscribed","source":"consentimiento-verificado"}' | flenoq contacts subscribe CONTACT_UUID LIST_UUID
flenoq contacts timeline CONTACT_UUID
flenoq contacts timeline CONTACT_UUID --limit 50 --cursor CURSOR
flenoq contacts export > contacts.csv
flenoq contacts validate < contacts.csv
flenoq contacts import < contacts.csv
# Opcional: clave estable para reintentos o una importación nueva intencionada
flenoq contacts import --idempotency-key 7da39e76-34ab-4586-90ae-467f59251029 < contacts.csv
```

La importación acepta `email,profile_json`, hasta 1.000 filas y 1 MiB por lote.
`validate` no escribe; devuelve errores por fila y duplicados. `import` informa
del progreso por stderr y el resultado JSON por stdout. Los correos se
normalizan y se conserva la primera fila válida de cada uno. Por defecto, el
contenido exacto identifica el lote: reintentar no reaplica filas confirmadas,
aunque el contacto se haya editado después. Para volver a aplicar el mismo
archivo intencionadamente, usa una clave nueva. Reutilizar una clave con otro
contenido produce un conflicto. No modifica suscripciones.
Un alta administrativa exige evidencia real de
consentimiento; no debe usarse para reactivar bajas sin autorización.

## Eventos y segmentos dinámicos

Solicita `events:read` / `events:write` y `segments:read` /
`segments:write` según las operaciones. Para leer miembros también hace falta
`contacts:read`. Para reglas de eventos/RFM o listas también se necesitan
`events:read` o `lists:read`, respectivamente. Los documentos JSON se pasan por stdin:

```sh
printf '%s' '{"contact_id":"CONTACT_UUID","name":"purchase","external_id":"order-123","properties":{"source":"shop"},"goal":{"type":"purchase","value":49.9,"currency":"EUR"}}' | flenoq events create
flenoq events list CONTACT_UUID
printf '%s' '{"name":"Compradores","rules":{"op":"and","rules":[{"field":"event","op":"exists","event":"purchase","within_days":30}]}}' | flenoq segments create
printf '%s' '{"rules":{"op":"and","rules":[{"field":"event","op":"exists","event":"purchase","within_days":30}]}}' | flenoq segments preview
flenoq segments list
flenoq segments get SEGMENT_UUID
flenoq segments members SEGMENT_UUID --cursor CURSOR
flenoq segments members SEGMENT_UUID --eligible-only
flenoq segments delete SEGMENT_UUID
```

`segments update SEGMENT_UUID` acepta el mismo JSON que `segments create`.
Los listados aceptan `--cursor` para continuar una página.

## Entregabilidad y tracking

Solicita `tracking:read` / `tracking:manage` según necesidad. Para SES se
requiere `providers:read` / `providers:manage`; consultar un mensaje requiere
también `messages:read`.

```sh
flenoq delivery settings
printf '%s' '{"track_opens":true,"track_clicks":true,"allowed_hosts":["news.example.com"]}' | flenoq delivery set-settings
printf '%s' '{"allowed":true,"source":"explicit consent"}' | flenoq delivery consent CONTACT_UUID
printf '%s' '{"topic_arn":"arn:aws:sns:eu-west-1:123456789012:ses-events"}' | flenoq delivery set-ses PROVIDER_UUID
flenoq delivery get-ses PROVIDER_UUID
flenoq delivery metrics
flenoq delivery message MESSAGE_UUID
printf '%s' '{"domain":"track.example.com"}' | flenoq delivery set-domain
flenoq delivery domain
flenoq delivery verify-domain
```

El envío admite `"tracking":true` en el JSON o `--tracking` junto a los
argumentos de `messages send`. No activa tracking por sí solo: requiere
configuración del workspace y consentimiento del contacto. Véase la guía
operativa del servidor para configurar SNS y el dominio.
# Envío transaccional de prueba

Usa una sesión OAuth con los permisos `messages:send` y `test:manage`:

```bash
flenoq login --url https://flenoq.example.com --scopes 'messages:send test:manage'
flenoq messages test --idempotency-key prueba-001 --to recipient@example.com \
  --template-version VERSION_UUID --var Name=Ana
```

También se acepta el JSON de `messages send` por stdin. La prueba es un envío
real si el modo pruebas está desactivado; si está activo queda retenida. No
admite CC/BCC y queda auditada. Reutiliza la misma clave al reintentar sin
cambiar el contenido. No permite cambiar el modo ni liberar mensajes por CLI.

## Operación ampliada

La CLI incluye grupos `automations`, `web-analytics`, `webhooks`,
`assets`, `audit`, `retention` y `diagnostics`. Solicita los scopes
correspondientes al iniciar sesión. Por ejemplo:

```sh
flenoq diagnostics list --type incoming
flenoq delivery web-version get
flenoq config campaign-data-sources list
flenoq messages test --idempotency-key example-test-001 < message.json
```

El envío de prueba requiere `messages:send` y `test:manage` de una sesión
humana. Si el workspace no está en modo pruebas, puede entregar el correo real.
No incluyas secretos en argumentos: las fuentes de datos y otros comandos de
configuración aceptan JSON por entrada estándar.

## Instalación y acceso sin navegador

Para una instalación nueva con usuarios locales:

```sh
flenoq setup --url https://emails.example.com --email owner@example.com \
  --tenant Acme --workspace Production
flenoq login --headless --url https://emails.example.com \
  --scopes 'messages:read messages:send templates:read templates:write providers:read providers:manage'
```

`setup` solicita el token de arranque y la contraseña en el terminal sin
mostrarlos. `--workspace` es opcional; se crea de forma asíncrona. Si hay
varios workspaces autorizados, indica `--tenant Acme --workspace Production` al
iniciar sesión. El login solicita contraseña y código MFA (si corresponde),
muestra los permisos solicitados y pide confirmación. Usa OAuth con PKCE y
el keyring del sistema, igual que el login con navegador. `--approve` evita
la confirmación interactiva de scopes para automatización expresamente
autorizada; no pases secretos como argumentos. Los prompts también aceptan
líneas por stdin (setup: token y contraseña; login: email, contraseña, código
MFA o línea vacía, y confirmación si no se usa `--approve`).
Se requiere HTTPS y, para una CA privada, `FLENOQ_CA_FILE`. El login local
no sustituye OIDC; usa el login normal para identidades OIDC.

Si omitiste el workspace durante `setup`, créalo después con una cuenta
local owner/admin del tenant:

```sh
flenoq workspace create --url https://emails.example.com \
  --tenant Acme --email owner@example.com --name "Production"
flenoq login --headless --url https://emails.example.com
```

La creación solicita contraseña y MFA si corresponde. El aprovisionamiento
es asíncrono; espera a que el workspace esté activo antes del login.

### Login antes de crear un workspace

La identidad local no depende de un workspace. Si no hay ninguno autorizado,
`flenoq login --headless --url URL` conserva la sesión de identidad en el
keyring. Después:

```sh
flenoq tenant list
flenoq workspace create --name "Production"
flenoq login --headless
```

Con un único tenant administrable no hay que indicar su ID. Con varios,
usa `--tenant Acme`. El segundo login reutiliza la sesión local y solicita
consentimiento para los permisos OAuth del workspace una vez esté activo.

### Contextos por nombre

Después de iniciar sesión con `login --headless`:

```sh
flenoq tenant list
flenoq workspace list
flenoq -t Acme workspace list
flenoq use-context Acme Production
flenoq context view
flenoq context view -o json
flenoq messages list
flenoq -t Acme -w Staging messages list
flenoq workspace create --tenant Acme --name Staging
flenoq tenant list -o json
flenoq -o json workspace list
```

El asterisco indica el contexto guardado. `use-context Acme` selecciona
solo el tenant y elimina el workspace predeterminado. `use-context Acme Production`
selecciona ambos. `-t` y `-w` por sí solos solo afectan la invocación.
Con solo `-w` se utiliza el tenant predeterminado; si se cambia de tenant hay
que indicar el workspace salvo que el predeterminado pertenezca a ese tenant.
Los nombres no distinguen mayúsculas y deben ser únicos en su ámbito.
El workspace debe estar activo. Al acceder por primera vez a un workspace,
la CLI solicita consentimiento OAuth para los permisos del último login.
La selección se guarda en el perfil local; los tokens se guardan en el keyring.

`context view` muestra una tabla por defecto; usa `context view -o json` para automatización. Un guion indica que no hay tenant o workspace seleccionado.

### Seleccionar la salida de un mensaje

```sh
# Salida transaccional predeterminada
flenoq messages send --idempotency-key email-001 < message.json
# Proveedor explícito, sin modificar el predeterminado
flenoq messages send --provider "SMTP Sandbox" --idempotency-key email-002 < message.json
```

También se acepta `"provider": "SMTP Sandbox"` en el JSON (no duplicarlo
con la opción). Selecciona un servidor de captura sin relay para evitar
entregas reales. Un SMTP normal puede entregar al destinatario. Si el proveedor
no existe o el nombre es ambiguo, el envío falla; no se usa producción como
fallback. El modo de retención interno, si está activado, sigue aplicándose.
