package core

import (
	"errors"
	"testing"
)

func TestPokemonValidate(t *testing.T) {
	cases := []struct {
		name string
		pkm  Pokemon
		want error
	}{
		{"no evolutions", Pokemon{Id: "a"}, nil},
		{"evolves into another", Pokemon{Id: "a", EvolutionIds: []string{"b"}}, nil},
		{"evolves into itself", Pokemon{Id: "a", EvolutionIds: []string{"b", "a"}}, ErrSelfEvolution},
		// On create the id does not exist yet, so there is nothing to compare against.
		{"new pokemon", Pokemon{EvolutionIds: []string{"b"}}, nil},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if err := tc.pkm.Validate(); !errors.Is(err, tc.want) {
				t.Errorf("Validate() = %v, want %v", err, tc.want)
			}
		})
	}
}
