# Plan De Implementacion: Proxy Bedrock Multi-Version Serio

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Convertir `portal` en un proxy Bedrock multi-version mantenible, donde clientes y backends de distintas versiones puedan convivir sin hacks en `examples/main.go` o `session/`, y donde agregar una nueva version requiera tocar solo la capa de protocolo y su registro.

**Architecture:** El plan adopta un modelo inspirado en ViaVersion: cada sesion se ejecuta contra el protocolo nativo del backend destino, y el proxy construye un camino de traduccion cliente <-> backend a partir de adaptadores entre versiones adyacentes. La logica sensible de login, `StartGame`, handshake inicial y transfer se saca de `examples/main.go` y se concentra en una capa de bootstrap/protocol bridge dentro de `protocol/`.

**Tech Stack:** Go 1.24, `gophertunnel`, paquetes actuales `protocol/`, `session/`, `server/`, `socket/`.

---

## Summary
- Eliminar la doble fuente de verdad actual entre `protocol/registry.go` y `proto924.Protocol.Next`.
- Dejar de depender de `minecraft.DefaultProtocol` como backend fijo en `session/session.go`.
- Introducir metadata de version por backend con estrategia mixta: explicita si viene en config/socket, y autodeteccion por intento controlado si no viene.
- Mover la compatibilidad de `StartGame` y bootstrap fuera de `examples/main.go` a una capa reusable de `protocol/`.
- Mantener `924` y `975` funcionando end-to-end como prueba completa de la nueva arquitectura.
- Dejar la adicion de una tercera version reducida a: nuevo paquete `protocol/protoXXX`, registro en el catalogo y tests de camino/traduccion.

## Current State Analysis
- `examples/main.go` construye `AcceptedProtocols` con `portalprotocol.NewChain(...)`, pero la cadena real depende de `Next` dentro de `proto924.Protocol`, por lo que hoy hay dos fuentes de verdad.
- `protocol/registry.go` ordena versiones y expone `Lookup/Next/Latest`, pero no orquesta una composicion robusta de conversiones de varios pasos.
- `protocol/proto924/protocol.go` asume conversion casi 1:1 y usa `n.ConvertFromLatest(...)[0]`, lo que no escala a `drop/split/merge`.
- `session/session.go` siempre dialea el backend con `minecraft.DefaultProtocol`, asi que hoy solo hay clientes multi-version contra backend efectivo fijo.
- `examples/main.go` contiene un `proxyHandler.HandleStartGame()` que modifica `GameData` para compatibilidad, lo que mezcla bootstrap de protocolo con wiring de ejemplo.
- `server.Server` y `socket/packet/RegisterServer` no modelan version/protocolo del backend, asi que no existe una ruta limpia para soportar backends de distintas versiones.
- `session/packet_handler.go` y `session/translator.go` mezclan traduccion de runtime IDs con compatibilidad de protocolo; la primera debe quedarse, la segunda debe separarse.

## Assumptions & Decisions
- Se permite romper API interna si mejora la base; no se prioriza compatibilidad hacia atras dentro del repo.
- La primera entrega debe cubrir arquitectura completa + flujo probado para `924` y `975`.
- La inspiracion ViaVersion se interpreta asi:
  - No habra una unica version global fija del proxy.
  - La canonia de trafico sera por sesion: el protocolo nativo del backend destino es la verdad wire para esa sesion.
  - El proxy tendra modelos internos propios solo para bootstrap/login/transfer y metadata sensible, no para todos los packets.
- La deteccion mixta del backend se implementa asi:
  - Si `server.Server` trae protocolo/version configurado, se usa directamente.
  - Si no lo trae, el proxy intenta dialear con los protocolos soportados en orden configurable y cachea el resultado al primer exito.
  - La autodeteccion es activa por intento de conexion, no sniffing pasivo.
- `924` y `975` siguen siendo los IDs minimos soportados por la primera implementacion seria.

## Proposed Changes

### 1. Modelo de versiones y metadata de backend
**Archivos a modificar**
- `c:\Users\matias\dev\portal\config.go`
- `c:\Users\matias\dev\portal\server\server.go`
- `c:\Users\matias\dev\portal\server\registry.go`
- `c:\Users\matias\dev\portal\socket\packet\register_server.go`
- `c:\Users\matias\dev\portal\socket\handler_register_server.go`

**Archivos a crear**
- `c:\Users\matias\dev\portal\protocol\version.go`

**Que cambiar**
- Definir un tipo estable de version/protocolo en `protocol/version.go`.
- Extender `server.Server` para almacenar:
  - nombre
  - direccion
  - protocolo explicito opcional
  - version detectada opcional
  - politica de descubrimiento
- Extender `ServerConfig` en `config.go` para incluir `protocol_id` o `game_version`, mas una bandera de `discover_protocol`.
- Extender `socket/packet/RegisterServer` para que un backend registrado dinamicamente pueda informar version explicita y politica de descubrimiento.
- Mantener `server.Registry` como indice por nombre, pero con servidores enriquecidos con metadata de protocolo.

**Por que**
- Sin version backend modelada, no existe forma real de soportar backends multi-version ni de construir rutas cliente <-> backend deterministicas.

**Como**
- Elegir `int32` como identificador principal de protocolo y mantener `Ver()` solo como metadato humano.
- Resolver ambigüedades de config con una regla simple:
  - si viene `protocol_id`, manda eso;
  - si no, intentar resolver desde `game_version`;
  - si no hay ninguno, usar descubrimiento si esta habilitado.

### 2. Catalogo unico y resolucion de caminos de traduccion
**Archivos a modificar**
- `c:\Users\matias\dev\portal\protocol\registry.go`
- `c:\Users\matias\dev\portal\protocol\registry_test.go`
- `c:\Users\matias\dev\portal\protocol\proto924\protocol.go`
- `c:\Users\matias\dev\portal\protocol\proto924\protocol_test.go`
- `c:\Users\matias\dev\portal\protocol\proto975\protocol.go`

**Archivos a crear**
- `c:\Users\matias\dev\portal\protocol\catalog.go`
- `c:\Users\matias\dev\portal\protocol\path.go`
- `c:\Users\matias\dev\portal\protocol\path_test.go`

**Que cambiar**
- Reemplazar el acople manual `Protocol.Next` por un catalogo central con una sola fuente de verdad.
- Hacer que `registry.go` deje de ser una lista con `Next` calculado y pase a ser un catalogo que:
  - registra descriptores de version;
  - expone busqueda por ID y por string de version;
  - construye caminos ascendentes o descendentes entre dos versiones;
  - genera el `[]minecraft.Protocol` para `AcceptedProtocols`.
- Refactorizar `proto924` para que declare solo sus diferencias respecto a la version adyacente siguiente, pero sin conocerla via campo `Next`.
- Mantener `proto975` como implementacion identity del ultimo protocolo soportado, pero registrada por el catalogo y no por wiring manual.

**Por que**
- Hoy `registry.go` y `Protocol.Next` pueden divergir. La nueva base debe garantizar que agregar una version no requiera enlazar manualmente varias piezas.

**Como**
- Introducir una interfaz tipo descriptor/adaptador con:
  - `ID()`
  - `Ver()`
  - `Packets(listener bool)`
  - `NewReader/NewWriter`
  - `Upgrade(pk, conn)` para viejo -> siguiente
  - `Downgrade(pk, conn)` para siguiente -> viejo
- Hacer que `path.go` componga varios pasos y soporte `pass`, `drop`, `split` y `merge` sin indexar `[0]`.

### 3. Pipeline de traduccion por sesion
**Archivos a modificar**
- `c:\Users\matias\dev\portal\session\session.go`
- `c:\Users\matias\dev\portal\session\packet_handler.go`
- `c:\Users\matias\dev\portal\session\translator.go`

**Archivos a crear**
- `c:\Users\matias\dev\portal\protocol\bridge.go`
- `c:\Users\matias\dev\portal\protocol\bridge_test.go`
- `c:\Users\matias\dev\portal\session\runtime_ids.go`

**Que cambiar**
- Separar la traduccion de runtime/entity IDs de la compatibilidad de protocolo.
- Mover el contenido actual de `session/translator.go` a `session/runtime_ids.go`.
- Crear un `protocol.Bridge` por sesion con:
  - protocolo del cliente
  - protocolo del backend
  - camino cliente -> backend
  - camino backend -> cliente
  - helpers para bootstrap/login/transfer
- Actualizar `session/packet_handler.go` para que:
  - `C -> S`: traduzca runtime IDs y luego pase por el bridge hacia el protocolo del backend;
  - `S -> C`: pase por el bridge hacia el protocolo del cliente y luego traduzca runtime IDs cuando corresponda.
- Asegurar que el pipeline procese slices completos de packets y no descarte resultados de varios elementos.

**Por que**
- El soporte serio multi-version requiere separar lo que es identidad de entidades de lo que es compatibilidad de wire format.

**Como**
- Introducir helpers internos `writeServerPackets([]packet.Packet)` y `writeClientPackets([]packet.Packet)` para que `packet_handler.go` no asuma 1 packet por cada input.
- Mantener la logica de bookkeeping de entidades/bossbars/scoreboard despues de la traduccion final que realmente saldra hacia el cliente.

### 4. Seleccion de protocolo y descubrimiento de backend
**Archivos a modificar**
- `c:\Users\matias\dev\portal\session\session.go`
- `c:\Users\matias\dev\portal\server\server.go`
- `c:\Users\matias\dev\portal\examples\main.go`

**Archivos a crear**
- `c:\Users\matias\dev\portal\protocol\discovery.go`
- `c:\Users\matias\dev\portal\protocol\discovery_test.go`

**Que cambiar**
- Reescribir `Session.dial()` para que el protocolo de dial no sea siempre `minecraft.DefaultProtocol`.
- Resolver el protocolo backend asi:
  - usar el configurado en `server.Server`, si existe;
  - si no, intentar descubrirlo usando el catalogo de protocolos soportados;
  - cachear el resultado detectado en `server.Server`.
- Ajustar `ClientData.GameVersion` al protocolo seleccionado para ese backend, no a un valor fijo global.

**Por que**
- Sin esto, el proxy sigue siendo de facto single-backend-version aunque acepte multiples clientes.

**Como**
- Implementar un bucle de descubrimiento ordenado por cercania preferida:
  - primero protocolo configurado;
  - si no existe, probar versiones soportadas de mayor a menor;
  - ante exito, persistir `detectedProtocolID`.
- Si ninguna version conecta, devolver un error enriquecido con los intentos realizados.

### 5. Bootstrap y compatibilidad de login fuera del ejemplo
**Archivos a modificar**
- `c:\Users\matias\dev\portal\session\session.go`
- `c:\Users\matias\dev\portal\session\handler.go`
- `c:\Users\matias\dev\portal\examples\main.go`

**Archivos a crear**
- `c:\Users\matias\dev\portal\protocol\bootstrap.go`
- `c:\Users\matias\dev\portal\protocol\bootstrap_test.go`

**Que cambiar**
- Sacar de `examples/main.go` la mutacion de `GameData`/`StartGame`.
- Crear una capa de bootstrap que reciba:
  - `minecraft.GameData` del backend
  - version backend
  - version cliente
  - capacidades del camino de traduccion
- Esta capa debe producir una version cliente-safe de `GameData` y del `StartGame` inicial.
- `session.login()` debe invocar esta capa antes de `StartGameTimeout`.
- `session.Handler.HandleStartGame` debe quedar como hook opcional de negocio, no como lugar obligatorio de compatibilidad de protocolo.

**Por que**
- El hack actual funciona solo porque esta en el ejemplo y esta pensado para una combinacion puntual de versiones.

**Como**
- Modelar un perfil de bootstrap interno con campos sensibles:
  - `BaseGameVersion`
  - `Dimensions`
  - `UseBlockNetworkIDHashes`
  - `Experiments`
  - `PropertyData`
  - `ServerBlockStateChecksum`
  - `ChunkRadius`
  - `PlayerPermissions`
- Dejar las reglas por version dentro de `protocol/`, no en `main`.

### 6. Transfers entre backends de distinta version
**Archivos a modificar**
- `c:\Users\matias\dev\portal\session\session.go`
- `c:\Users\matias\dev\portal\session\packet_handler.go`
- `c:\Users\matias\dev\portal\socket\handler_transfer_request.go`

**Archivos a crear**
- `c:\Users\matias\dev\portal\protocol\transfer.go`
- `c:\Users\matias\dev\portal\protocol\transfer_test.go`

**Que cambiar**
- Cuando `Session.Transfer()` conecte al nuevo backend, recalcular el `protocol.Bridge` con el nuevo destino.
- Reaplicar bootstrap/compatibilidad de cambio de dimension y swap de conexion usando el nuevo protocolo destino.
- Asegurar que el bookkeeping de runtime IDs se actualice sin mezclarlo con decisiones de version.

**Por que**
- Un proxy multi-version serio no puede funcionar solo al entrar; tiene que sobrevivir cambio de backend con version distinta.

**Como**
- `Transfer()` debe construir el nuevo bridge antes de hacer visible `tempServerConn`.
- `packet_handler.go` debe usar el bridge activo, no asumir que la ruta de traduccion no cambia tras un transfer.
- Si el transfer falla por incompatibilidad de protocolo, devolver error explicito al socket caller.

### 7. Wiring limpio desde `portal` y `examples`
**Archivos a modificar**
- `c:\Users\matias\dev\portal\options.go`
- `c:\Users\matias\dev\portal\portal.go`
- `c:\Users\matias\dev\portal\examples\main.go`

**Que cambiar**
- Permitir inyectar o construir un catalogo de protocolos desde `portal.Options`.
- Hacer que `examples/main.go` solo:
  - cargue config;
  - construya catalogo;
  - registre backends con metadata;
  - arranque `Portal`;
  - no contenga reglas de compatibilidad multi-version.
- Mantener `AcceptedProtocols` derivado del catalogo central.

**Por que**
- El ejemplo debe ser wiring, no una segunda capa de arquitectura.

**Como**
- `portal.New()` debe tener acceso al catalogo o resolverlo desde `ListenConfig`.
- `Accept()` y `session.New()` deben poder leer el protocolo cliente desde `minecraft.Conn` y cruzarlo con el backend elegido.

### 8. Estrategia de pruebas y cobertura de regresion
**Archivos a modificar**
- `c:\Users\matias\dev\portal\protocol\registry_test.go`
- `c:\Users\matias\dev\portal\protocol\proto924\protocol_test.go`

**Archivos a crear**
- `c:\Users\matias\dev\portal\protocol\path_test.go`
- `c:\Users\matias\dev\portal\protocol\bridge_test.go`
- `c:\Users\matias\dev\portal\protocol\bootstrap_test.go`
- `c:\Users\matias\dev\portal\protocol\discovery_test.go`
- `c:\Users\matias\dev\portal\session\session_multiversion_test.go`

**Que probar**
- El catalogo resuelve correctamente el camino `924 <-> 975`.
- El pipeline soporta `drop` y `split` sin asumir `result[0]`.
- `dial()` selecciona el protocolo configurado y cae a descubrimiento cuando falta metadata.
- `bootstrap` transforma `GameData` para `924` y deja `975` como identity cuando corresponde.
- `Transfer()` recalcula bridge al pasar entre backends de distinta version.
- Agregar una nueva version solo exige:
  - registrar descriptor nuevo;
  - agregar tests del nuevo camino;
  - no tocar `session.go`, `packet_handler.go` ni `examples/main.go`.

## Implementation Steps

### Task 1: Introducir metadata de version backend
- [ ] Agregar `protocol/version.go` con el tipo de ID y helpers de resolucion por string/ID.
- [ ] Extender `server.Server` para guardar `ConfiguredProtocolID`, `DetectedProtocolID` y politica de descubrimiento.
- [ ] Extender `config.go` y `socket/packet/register_server.go` con metadata de version.
- [ ] Actualizar `socket/handler_register_server.go` para registrar servidores enriquecidos.
- [ ] Escribir tests de parseo/resolucion de version y defaults de descubrimiento.

### Task 2: Reemplazar la cadena manual por un catalogo central
- [ ] Crear `protocol/catalog.go` y mover ahi la fuente unica de verdad de versiones soportadas.
- [ ] Refactorizar `protocol/registry.go` para resolver caminos entre IDs, no punteros `Next`.
- [ ] Eliminar el uso de `Protocol.Next` en `proto924`.
- [ ] Actualizar tests de `registry` para validar orden, lookup y camino completo.

### Task 3: Construir el pipeline de traduccion
- [ ] Crear `protocol/bridge.go` y `protocol/path.go`.
- [ ] Soportar transformaciones multi-packet y `drop/split/merge`.
- [ ] Mover runtime ID translation a `session/runtime_ids.go`.
- [ ] Actualizar `session/packet_handler.go` para escribir slices de packets traducidos.
- [ ] Cubrir con tests de pipeline y bridge.

### Task 4: Resolver protocolo backend y autodeteccion
- [ ] Crear `protocol/discovery.go`.
- [ ] Reescribir `Session.dial()` para usar protocolo configurado o descubierto.
- [ ] Cachear deteccion exitosa en `server.Server`.
- [ ] Agregar tests de seleccion y fallback.

### Task 5: Mover bootstrap/login a `protocol/`
- [ ] Crear `protocol/bootstrap.go`.
- [ ] Reemplazar el hack de `proxyHandler.HandleStartGame` por bootstrap interno.
- [ ] Dejar `HandleStartGame` como hook opcional despues del ajuste de compatibilidad, no como mecanismo principal.
- [ ] Cubrir `924` y `975` con tests de `GameData`/`StartGame`.

### Task 6: Hacer transfers multi-version
- [ ] Crear `protocol/transfer.go` con helpers del recambio de bridge.
- [ ] Actualizar `Session.Transfer()` para recalcular bridge antes del swap.
- [ ] Validar errores y rollback cuando el backend destino no pueda resolverse.
- [ ] Cubrir el caso `924 -> 975` y `975 -> 924` en tests.

### Task 7: Limpiar wiring final
- [ ] Agregar el catalogo a `portal.Options` y `portal.New()`.
- [ ] Simplificar `examples/main.go` para que no contenga reglas de compatibilidad.
- [ ] Mantener `AcceptedProtocols` como derivado del catalogo central.
- [ ] Ejecutar la suite completa de tests.

## Verification Steps
- Ejecutar `go test ./protocol/...` y verificar verde en catalogo, path, bridge, bootstrap y discovery.
- Ejecutar `go test ./session/...` y verificar verde en login/transfer multi-version.
- Ejecutar `go test ./...` y verificar que no haya regresiones en `socket/`, `server/` y el resto del repo.
- Validar manualmente estos flujos:
  - cliente `924` -> backend `975`
  - cliente `975` -> backend `924`
  - transfer entre backend `924` y `975`
  - registro dinamico por socket con version explicita
  - registro dinamico por socket sin version explicita pero con descubrimiento habilitado
- Confirmar por inspeccion final que agregar una tercera version solo obliga a tocar `protocol/protoXXX`, el catalogo y tests de esa version.

## Acceptance Criteria
- El proxy acepta clientes `924` y `975` contra backends `924` y `975`.
- El protocolo backend ya no depende de `minecraft.DefaultProtocol` fijo.
- No queda logica de compatibilidad multi-version dentro de `examples/main.go`.
- No existe campo `Next` manual dentro de los protocolos concretos.
- La capa de traduccion soporta rutas multi-step y resultados multi-packet.
- Los transfers entre backends de distinta version mantienen la sesion operativa.
- La adicion de una nueva version no requiere cambios en `session/session.go` ni `session/packet_handler.go`.

## Risks To Watch
- Autodeteccion por intentos puede ser lenta si la lista de versiones crece; registrar explicito debe seguir siendo el camino recomendado.
- `gophertunnel` puede imponer limites en el handshake que obliguen a ajustar discovery/bootstrap para ciertas versiones.
- Algunas diferencias reales futuras pueden exigir `split/merge` en packets que hoy no existen en `924/975`; por eso el pipeline debe quedar listo desde ahora.
