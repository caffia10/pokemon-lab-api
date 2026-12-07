package middlewares

import (
	"errors"
	"io"
	"net/http/httptest"
	"testing"

	"pokemon-lab-api/internal/core"
	"pokemon-lab-api/pkg/mderrors"

	"github.com/gofiber/fiber/v2"
	"go.uber.org/zap"
)

func TestErrorHandlerStatus(t *testing.T) {
	cases := []struct {
		name string
		err  error
		want int
	}{
		{"not found wrapped in metadata", mderrors.NewMetadataError(core.ErrNotFoundPokemon, mderrors.MakeIdMetaData("x")), fiber.StatusNotFound},
		{"not found, bare sentinel", core.ErrNotFoundPokemonType, fiber.StatusNotFound},
		{"domain rule broken", core.ErrSelfEvolution, fiber.StatusBadRequest},
		{"fiber error keeps its code", fiber.NewError(fiber.StatusBadRequest, "bad"), fiber.StatusBadRequest},
		{"repository failure", mderrors.NewMetadataError(errors.New("gocql: no hosts available")), fiber.StatusInternalServerError},
		{"unknown error", errors.New("boom"), fiber.StatusInternalServerError},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			app := fiber.New(fiber.Config{ErrorHandler: MakeErrorHandler(zap.NewNop())})
			app.Get("/", func(*fiber.Ctx) error { return tc.err })

			resp, err := app.Test(httptest.NewRequest("GET", "/", nil))
			if err != nil {
				t.Fatal(err)
			}
			body, _ := io.ReadAll(resp.Body)
			if resp.StatusCode != tc.want {
				t.Errorf("status = %d, want %d (body %q)", resp.StatusCode, tc.want, body)
			}
		})
	}
}
