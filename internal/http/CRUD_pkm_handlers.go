package http

import (
	"errors"
	"pokemon-lab-api/internal/core"
	"pokemon-lab-api/pkg/mderrors"
	"slices"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

type pokemonRequest struct {
	Id       string               `json:"id"`
	Name     string               `json:"name"`
	Weight   string               `json:"weight"`
	Category string               `json:"category"`
	ImgUrl   string               `json:"imgUrl"`
	Types    []pokemonTypeRequest `json:"types"`
	// Absent and empty both mean "no evolutions": PUT replaces the whole pokemon.
	EvolutionIds []string `json:"evolutionIds"`
}

// validate rejects what the storage cannot hold: evolution ids reference the UUID partition
// key, so anything else would fail in the driver and surface as a 500.
func (req *pokemonRequest) validate() error {
	for _, id := range req.EvolutionIds {
		if _, err := uuid.Parse(id); err != nil {
			return fiber.NewError(fiber.StatusBadRequest, "evolutionIds must be UUIDs: "+id)
		}
	}
	return nil
}

// toPokemon maps the request and applies the domain rules.
func (req *pokemonRequest) toPokemon() (*core.Pokemon, error) {
	if err := req.validate(); err != nil {
		return nil, err
	}
	pkm := &core.Pokemon{
		Id:       req.Id,
		Name:     req.Name,
		Category: req.Category,
		Weight:   req.Weight,
		ImgUrl:   req.ImgUrl,
		Types:    make([]core.PokemonType, 0, len(req.Types)),
	}

	// Scylla stores them in a SET, which dedupes and sorts anyway; doing it here keeps the
	// model the same whatever repository receives it.
	pkm.EvolutionIds = slices.Clone(req.EvolutionIds)
	slices.Sort(pkm.EvolutionIds)
	pkm.EvolutionIds = slices.Compact(pkm.EvolutionIds)

	for _, v := range req.Types {
		pkm.Types = append(pkm.Types, (core.PokemonType)(v))
	}

	if err := pkm.Validate(); err != nil {
		return nil, err
	}

	return pkm, nil
}

// parseBody parses the request body and keeps the parser's error detail
// instead of masking it behind a generic 400.
func parseBody(ctx *fiber.Ctx, out any) error {
	err := ctx.BodyParser(out)
	if err == nil {
		return nil
	}

	var fe *fiber.Error
	if errors.As(err, &fe) {
		// e.g. 422 when the Content-Type is missing or not supported
		return fiber.NewError(fe.Code, fe.Message+": expected Content-Type application/json, got '"+string(ctx.Request().Header.ContentType())+"'")
	}

	return fiber.NewError(fiber.StatusBadRequest, "invalid request body: "+err.Error())
}

func makeCreatePokemonHandler(repo core.PokemonRepository) fiber.Handler {

	return func(ctx *fiber.Ctx) error {

		req := new(pokemonRequest)
		if err := parseBody(ctx, req); err != nil {
			return err
		}

		pkm, err := req.toPokemon()
		if err != nil {
			return err
		}

		errC := repo.Create(pkm)

		if errC != nil {
			return mderrors.NewMetadataError(errC)
		}

		return ctx.SendStatus(fiber.StatusOK)
	}
}

func makeRetrieveAllPokemonHandler(repo core.PokemonRepository) fiber.Handler {
	return func(ctx *fiber.Ctx) error {

		pkmts, errR := repo.RetrieveAll()

		if errR != nil {
			return mderrors.NewMetadataError(errR)
		}

		return ctx.JSON(pkmts)
	}
}

// pokemonIdParam reads the :id param. The partition key is a UUID: anything else is rejected
// here instead of letting the driver fail to marshal it and surface as a 500.
func pokemonIdParam(ctx *fiber.Ctx) (string, error) {
	id := ctx.Params("id")
	if _, err := uuid.Parse(id); err != nil {
		return "", fiber.NewError(fiber.StatusBadRequest, "id must be a UUID: "+id)
	}
	return id, nil
}

func makeRetrievePokemonHandler(repo core.PokemonRepository) fiber.Handler {
	return func(ctx *fiber.Ctx) error {

		id, err := pokemonIdParam(ctx)
		if err != nil {
			return err
		}

		pkmts, errR := repo.RetriveById(id)

		if errR != nil {
			return mderrors.NewMetadataError(errR)
		}

		return ctx.JSON(pkmts)
	}
}

func makeUpdatePokemonHandler(repo core.PokemonRepository) fiber.Handler {
	return func(ctx *fiber.Ctx) error {

		req := new(pokemonRequest)
		if err := parseBody(ctx, req); err != nil {
			return err
		}

		if req.Id == "" {
			return fiber.NewError(fiber.StatusBadRequest, "id is required to update a pokemon")
		}

		pkm, err := req.toPokemon()
		if err != nil {
			return err
		}

		errC := repo.Update(pkm)

		if errC != nil {
			return mderrors.NewMetadataError(errC)
		}

		return ctx.SendStatus(fiber.StatusOK)
	}
}

func makeDeletePokemonHandler(repo core.PokemonRepository) fiber.Handler {
	return func(ctx *fiber.Ctx) error {

		id, err := pokemonIdParam(ctx)
		if err != nil {
			return err
		}

		if err := repo.Delete(id); err != nil {
			return mderrors.NewMetadataError(err)
		}

		return ctx.SendStatus(fiber.StatusOK)
	}
}
