package core

import "github.com/pkg/errors"

var (
	ErrNotFoundPokemon     = errors.New("not found pokemon")
	ErrNotFoundPokemonType = errors.New("not found pokemon type")
	ErrSelfEvolution       = errors.New("a pokemon cannot evolve into itself")
)
