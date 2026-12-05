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
