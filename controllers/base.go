package controllers

import (
	"encoding/json"
	"net/http"

	"github.com/beego/beego/v2/core/logs"
	beego "github.com/beego/beego/v2/server/web"
)

// Respuesta es el formato de respuesta de las APIs de la OAS. Status es un
// número: el MF lo compara con === 200.
type Respuesta struct {
	Success bool            `json:"Success"`
	Status  int             `json:"Status"`
	Message string          `json:"Message"`
	Data    json.RawMessage `json:"Data"`
}

// BaseController reúne la forma de responder de todos los controladores.
type BaseController struct {
	beego.Controller
}

// responder escribe la respuesta sin pasarla por c.Data: auditoria.LogRequest
// registra c.Data completo, y una lista de CDP pesa cerca de 1 MB.
func (c *BaseController) responder(status int, mensaje string, data json.RawMessage) {
	c.Ctx.Output.SetStatus(status)
	r := Respuesta{Success: status < http.StatusBadRequest, Status: status, Message: mensaje, Data: data}
	if err := c.Ctx.Output.JSON(r, false, false); err != nil {
		logs.Error("error al escribir la respuesta: %v", err)
	}
}
