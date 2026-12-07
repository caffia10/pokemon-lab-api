package core

import "slices"

type Pokemon struct {
	Id       string
	Name     string
	Weight   string
	Category string
	ImgUrl   string
	Types    []PokemonType
	// Species this one evolves into. Only the forward edge is stored: "evolves from" is the
	// reverse lookup over these ids.
	EvolutionIds []string
}

// Validate checks the rules that hold for any pokemon, whatever stores it.
func (p *Pokemon) Validate() error {
	if p.Id != "" && slices.Contains(p.EvolutionIds, p.Id) {
		return ErrSelfEvolution
	}
	return nil
}

type PokemonRepository interface {
	RetriveById(id string) (*Pokemon, error)
	RetrieveAll() ([]Pokemon, error)
	Create(pkm *Pokemon) error
	Update(pkm *Pokemon) error
	Delete(id string) error
	CreateMany(pkms []Pokemon) error
}
