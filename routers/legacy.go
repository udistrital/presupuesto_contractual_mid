package routers

// LEGACY #434: retirar cuando los consumidores usen /v1.
//
// Mantiene el contrato del servicio en NestJS mientras migran sus consumidores:
// acepta las rutas sin /v1 y los parámetros en camelCase, y los convierte a la
// forma nueva antes de que Beego resuelva la ruta. Para retirarlo basta con
// borrar este archivo y tests/controllers/legacy_test.go.

import (
	"strings"

	"github.com/beego/beego/v2/core/logs"
	beego "github.com/beego/beego/v2/server/web"
	"github.com/beego/beego/v2/server/web/context"
)

var parametrosLegacy = map[string]string{
	"numeroDisponibilidad": "numero_disponibilidad",
	"unidadEjecutora":      "unidad_ejecutora",
}

func init() {
	beego.InsertFilterChain("*", func(siguiente beego.FilterFunc) beego.FilterFunc {
		return func(ctx *context.Context) {
			if convertirLegacy(ctx) {
				logs.Warn("LEGACY #434: petición con el contrato anterior a %s", ctx.Request.URL.Path)
			}
			siguiente(ctx)
		}
	})
}

// convertirLegacy devuelve true si la petición usaba el contrato anterior.
func convertirLegacy(ctx *context.Context) bool {
	u := ctx.Request.URL
	legacy := false
	if u.Path == "/cdps" || strings.HasPrefix(u.Path, "/cdps/") {
		u.Path, u.RawPath = "/v1"+u.Path, ""
		legacy = true
	}
	if !strings.HasPrefix(u.Path, "/v1/cdps") {
		return false
	}
	consulta, cambio := u.Query(), false
	for anterior, nuevo := range parametrosLegacy {
		if consulta.Has(anterior) {
			if !consulta.Has(nuevo) {
				consulta[nuevo] = consulta[anterior]
			}
			consulta.Del(anterior)
			cambio = true
		}
	}
	if cambio {
		u.RawQuery = consulta.Encode()
	}
	return legacy || cambio
}
