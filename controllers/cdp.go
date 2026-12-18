package controllers

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"

	"github.com/beego/beego/v2/core/logs"
	"github.com/beego/beego/v2/core/validation"

	"github.com/udistrital/presupuesto_contractual_mid/services"
)

// estadoSinCdp es el código cuando la consulta no trae CDP. Para conservar el
// 404 del servicio anterior basta con cambiarlo a http.StatusNotFound.
const estadoSinCdp = http.StatusOK

// parametrosDetalle son los parámetros de GetAll. label es el nombre en la URL.
type parametrosDetalle struct {
	Vigencia             string `label:"vigencia" valid:"Required;Numeric;Length(4)"`
	NumeroDisponibilidad string `label:"numero_disponibilidad" valid:"Required;Numeric"`
	UnidadEjecutora      string `label:"unidad_ejecutora" valid:"Required;Numeric"`
}

// parametrosLista son los parámetros de GetNumerosDisponibilidad.
type parametrosLista struct {
	Vigencia        string `label:"vigencia" valid:"Required;Numeric;Length(4)"`
	UnidadEjecutora string `label:"unidad_ejecutora" valid:"Required;Numeric"`
}

// CdpController consulta los certificados de disponibilidad presupuestal (CDP)
type CdpController struct {
	BaseController
}

// URLMapping ...
func (c *CdpController) URLMapping() {
	c.Mapping("GetAll", c.GetAll)
	c.Mapping("GetNumerosDisponibilidad", c.GetNumerosDisponibilidad)
}

// GetAll ...
// @Title Get All
// @Description Consulta la información de un CDP por vigencia, número de disponibilidad y unidad ejecutora. Data trae un elemento por cada rubro o solicitud del CDP, y es una lista vacía si el CDP no existe
// @Param	vigencia				query	string	true	"Vigencia del CDP, cuatro dígitos. Ej: 2024"
// @Param	numero_disponibilidad	query	string	true	"Número de disponibilidad, solo dígitos. Ej: 2314"
// @Param	unidad_ejecutora		query	string	true	"Código de la unidad ejecutora, solo dígitos. Ej: 01"
// @Success 200 {object} models.RespuestaCdpDetalle
// @Failure 400 parámetro faltante o inválido
// @Failure 502 el servicio financiero falló o respondió algo inesperado
// @Failure 504 el servicio financiero no respondió a tiempo
// @router / [get]
func (c *CdpController) GetAll() {
	p := parametrosDetalle{
		Vigencia:             c.GetString("vigencia"),
		NumeroDisponibilidad: c.GetString("numero_disponibilidad"),
		UnidadEjecutora:      c.GetString("unidad_ejecutora"),
	}
	if !c.validar(p) {
		return
	}
	cdps, err := services.ConsultarCdp(c.Ctx.Request.Context(), p.Vigencia, p.NumeroDisponibilidad, p.UnidadEjecutora)
	c.responderCdps(cdps, err, "CDP Encontrado", "CDP no encontrado")
}

// GetNumerosDisponibilidad ...
// @Title Get Numeros Disponibilidad
// @Description Lista los números de disponibilidad de una vigencia y una unidad ejecutora, con el estado de cada CDP. Data es una lista vacía si no hay CDP
// @Param	vigencia			query	string	true	"Vigencia de los CDP, cuatro dígitos. Ej: 2024"
// @Param	unidad_ejecutora	query	string	true	"Código de la unidad ejecutora, solo dígitos. Ej: 01"
// @Success 200 {object} models.RespuestaCdpLista
// @Failure 400 parámetro faltante o inválido
// @Failure 502 el servicio financiero falló o respondió algo inesperado
// @Failure 504 el servicio financiero no respondió a tiempo
// @router /numeros-disponibilidad [get]
func (c *CdpController) GetNumerosDisponibilidad() {
	p := parametrosLista{
		Vigencia:        c.GetString("vigencia"),
		UnidadEjecutora: c.GetString("unidad_ejecutora"),
	}
	if !c.validar(p) {
		return
	}
	cdps, err := services.ListarNumerosDisponibilidad(c.Ctx.Request.Context(), p.Vigencia, p.UnidadEjecutora)
	c.responderCdps(cdps, err, "Se encontraron CDPs", "No se encontraron CDPs")
}

// validar revisa los parámetros con las reglas de sus etiquetas valid. Si alguno
// no cumple, responde 400 con el primero y devuelve false.
func (c *CdpController) validar(parametros any) bool {
	v := validation.Validation{}
	if ok, err := v.Valid(parametros); err != nil {
		logs.Error("error al validar los parámetros: %v", err)
		c.responder(http.StatusInternalServerError, "No fue posible validar los parámetros", nil)
		return false
	} else if ok {
		return true
	}
	primero := v.Errors[0]
	regla := "debe tener solo dígitos"
	if primero.Value == "" {
		regla = "es obligatorio"
	} else if primero.Label == "vigencia" {
		regla = "debe tener cuatro dígitos"
	}
	c.responder(http.StatusBadRequest, fmt.Sprintf("El parámetro %s %s", primero.Label, regla), nil)
	return false
}

func (c *CdpController) responderCdps(cdps []json.RawMessage, err error, conDatos, sinDatos string) {
	if err != nil {
		// El detalle queda solo en el log: trae direcciones y errores internos de la fuente.
		logs.Error("error consultando el servicio financiero: %v", err)
		if errors.Is(err, services.ErrTiempoAgotado) {
			c.responder(http.StatusGatewayTimeout, "El servicio financiero no respondió a tiempo", nil)
			return
		}
		c.responder(http.StatusBadGateway, "No fue posible consultar el servicio financiero", nil)
		return
	}
	if len(cdps) == 0 {
		c.responder(estadoSinCdp, sinDatos, json.RawMessage("[]"))
		return
	}
	data, err := json.Marshal(cdps)
	if err != nil {
		logs.Error("error al serializar los CDP: %v", err)
		c.responder(http.StatusBadGateway, "No fue posible consultar el servicio financiero", nil)
		return
	}
	c.responder(http.StatusOK, conDatos, data)
}
