// Package services consulta los CDP en FinancieraJBPM.
package services

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/url"
	"strings"
	"time"

	"github.com/beego/beego/v2/core/logs"
	beego "github.com/beego/beego/v2/server/web"
	"github.com/udistrital/utils_oas/v2/request"
)

// Claves de conf/app.conf con la dirección de cada recurso de la fuente.
const (
	ClaveInfoCdp     = "EndpInfoCdpFinanciera"
	ClaveConsultaCdp = "EndpConsultaCdpFinanciera"
)

// ErrTiempoAgotado indica que la fuente no respondió dentro de TiempoEspera.
var ErrTiempoAgotado = errors.New("la fuente no respondió a tiempo")

// TiempoEspera es el máximo que se espera a la fuente.
var TiempoEspera = 30 * time.Second

// ConsultarCdp trae la información de un CDP. Devuelve una lista vacía si no existe.
func ConsultarCdp(ctx context.Context, vigencia, numero, unidad string) ([]json.RawMessage, error) {
	return consultar(ctx, ClaveInfoCdp, "informacion_cdp", vigencia, numero, unidad)
}

// ListarNumerosDisponibilidad trae los CDP de una vigencia y una unidad ejecutora.
func ListarNumerosDisponibilidad(ctx context.Context, vigencia, unidad string) ([]json.RawMessage, error) {
	return consultar(ctx, ClaveConsultaCdp, "cdps_vigencia", vigencia, unidad)
}

// AvisarConfiguracionFaltante deja en el log las direcciones de la fuente que no
// están configuradas: sin ellas el servicio arranca, pero responde 502.
func AvisarConfiguracionFaltante() {
	for _, clave := range []string{ClaveInfoCdp, ClaveConsultaCdp} {
		if beego.AppConfig.DefaultString(clave, "") == "" {
			logs.Error("falta configurar %s (ver conf/app.conf)", clave)
		}
	}
}

// consultar llama a {recurso}/{parametros...} y saca la lista de {"<envoltorio>": {"cdp": [...]}}.
// Cada CDP se devuelve crudo, para no perder ni renombrar campos de la fuente.
func consultar(ctx context.Context, clave, envoltorio string, parametros ...string) ([]json.RawMessage, error) {
	recurso := strings.TrimRight(beego.AppConfig.DefaultString(clave, ""), "/")
	if recurso == "" {
		return nil, fmt.Errorf("falta configurar %s", clave)
	}
	for _, p := range parametros {
		recurso += "/" + url.PathEscape(p)
	}

	ctx, cancelar := context.WithTimeout(sinToken(ctx), TiempoEspera)
	defer cancelar()

	var cuerpo map[string]json.RawMessage
	if _, err := request.GetWithContext(ctx, recurso, &cuerpo); err != nil {
		var errRed net.Error
		if errors.Is(err, context.DeadlineExceeded) || (errors.As(err, &errRed) && errRed.Timeout()) {
			return nil, fmt.Errorf("%w: %w", ErrTiempoAgotado, err)
		}
		return nil, fmt.Errorf("GET %s: %w", recurso, err)
	}

	contenido, ok := cuerpo[envoltorio]
	if !ok {
		return nil, fmt.Errorf("GET %s: la respuesta no trae %s", recurso, envoltorio)
	}
	var resultado struct {
		Cdp json.RawMessage `json:"cdp"`
	}
	if err := json.Unmarshal(contenido, &resultado); err != nil {
		return nil, fmt.Errorf("GET %s: %s no tiene la forma esperada: %w", recurso, envoltorio, err)
	}
	cdps, err := comoLista(resultado.Cdp)
	if err != nil {
		return nil, fmt.Errorf("GET %s: %w", recurso, err)
	}
	return cdps, nil
}

// comoLista acepta lo que WSO2 entrega en cdp: una lista, un solo objeto o nada.
func comoLista(cdp json.RawMessage) ([]json.RawMessage, error) {
	cdp = bytes.TrimSpace(cdp)
	if len(cdp) == 0 || string(cdp) == "null" {
		return nil, nil
	}
	if cdp[0] == '{' {
		return []json.RawMessage{cdp}, nil
	}
	var lista []json.RawMessage
	if err := json.Unmarshal(cdp, &lista); err != nil {
		return nil, fmt.Errorf("cdp no es una lista: %w", err)
	}
	return lista, nil
}

// sinToken oculta el token que auditoria deja en el contexto, porque
// request.GetWithContext lo reenvía y la fuente financiera no debe recibirlo.
func sinToken(ctx context.Context) context.Context {
	//nolint:staticcheck // utils_oas usa esta misma clave de tipo string
	return context.WithValue(ctx, "Authorization", "")
}
