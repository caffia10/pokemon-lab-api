# Decisiones

## 2026-12-05 — "No encontrado" responde 404; el id del GET se valida como UUID

**Contexto:** el repositorio ya devolvía `core.ErrNotFoundPokemon` (envuelto en un
`MetadataError`), pero el error handler traducía cualquier `MetadataError` a 409 "An unexpected
error happened". El BFF lo convertía en 500 y la UI mostraba una pantalla de error en lugar de
"no existe". Un id que no era UUID fallaba en el driver y también salía como 409.

**Decisión:**
- `middlewares/errorHandler.go` mapea `ErrNotFoundPokemon` y `ErrNotFoundPokemonType` a 404 con
  `errors.Is` sobre toda la cadena: matchea esté o no envuelto en un `MetadataError`. Los 4xx se
  loguean como `Warn`.
- `GET /api/pokemons/:id` valida el UUID como ya lo hacía el `DELETE` (`pokemonIdParam`): 400.
- Primer test del servicio: `errorHandler_test.go`, tabla de error → status.

**Alternativas descartadas:**
- Devolver `fiber.NewError(404)` desde el handler: la traducción a HTTP vive en el middleware;
  el handler no debería conocer qué errores del dominio significan qué.

**Consecuencias:** el resto de los `MetadataError` sigue saliendo como 409 (TODO en el
middleware); la mayoría son fallas internas y deberían ser 500.

## 2026-12-05 — Las fallas internas responden 500, no 409

**Contexto:** el error handler respondía 409 a cualquier `MetadataError` sin mapeo propio. Ese
caso cubre solo fallas del repositorio (driver, Scylla caída, `ErrSomePokemonTypesFail`): nada de
eso es un conflicto con el estado del recurso. `POST /api/pokemon-types` respondía
`fiber.ErrConflict` ante cualquier error del `Create` y además lo descartaba, sin log.

**Decisión:**
- Un `MetadataError` sin mapeo propio queda en 500 "An unexpected error happened" (el log conserva
  metadata y stack).
- El alta de tipos envuelve el error en un `MetadataError`, como el resto de los handlers: 500 y
  queda logueado. El `Create` genera un UUID nuevo por inserción, así que no existe el caso
  "duplicado" que podría justificar un 409.

**Alternativas descartadas:**
- 503 cuando Scylla no responde: requiere distinguir errores de conexión de gocql; hoy nadie
  reintenta según el status.

**Consecuencias:** el BFF ya trataba cualquier status que no fuera 400/404 como su propio 500, así
que la UI no cambia. Un 409 vuelve a tener sentido solo si aparece un conflicto real (p. ej.
nombre único).

## 2026-12-06 — Evoluciones en pokedex: `evolution_ids SET<UUID>`, solo la arista "evoluciona a"

**Contexto:** las evoluciones vivían en el localStorage de la UI: no se compartían entre
navegadores y no las veía ningún otro servicio. Son un dato de la especie, así que entran en la
responsabilidad de pokedex (las regiones no: esas son de `geo`).

**Decisión:**
- `core.Pokemon.EvolutionIds`: ids de las especies en las que evoluciona. "Evoluciona de" no se
  guarda; quien lo necesite lo deriva buscando el id en `EvolutionIds` de los demás.
- Columna `evolution_ids SET<UUID>`. El repositorio agrega la columna al arrancar si falta
  (`addColumnIfMissing`, leyendo la metadata del keyspace), porque `CREATE TABLE IF NOT EXISTS` no
  migra una tabla existente y CQL no tiene `ADD ... IF NOT EXISTS`.
- Reglas: ids que no son UUID → 400 en la capa HTTP (como `pokemonIdParam`); evolucionar en sí
  mismo → `core.ErrSelfEvolution`, regla del dominio en `Pokemon.Validate`, 400 desde el
  middleware. Los duplicados se compactan en el request.
- La respuesta siempre trae `EvolutionIds` como lista (`[]` para filas viejas con el SET en null).

**Alternativas descartadas:**
- Guardar también "evoluciona de": dos escrituras que pueden quedar inconsistentes sin
  transacciones entre particiones.
- Tabla aparte `pokemon_evolution (from_id, to_id)`: permitiría consultar el lado inverso por
  clave, pero la UI ya tiene el listado completo y hoy no hace falta.
- Validar que los ids existan: N lecturas por escritura, y el borrado igual deja referencias
  colgadas (ver abajo).

**Consecuencias:** borrar un pokémon no lo saca de `evolution_ids` de los demás: limpiarlo pide
un full scan (no hay índice sobre el SET). Los lectores ignoran ids que no resuelven, y la UI
los descarta en el próximo guardado.
