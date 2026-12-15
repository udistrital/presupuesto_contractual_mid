package routers

import (
	beego "github.com/beego/beego/v2/server/web"
	"github.com/beego/beego/v2/server/web/context/param"
)

func init() {

	beego.GlobalControllerRouter["github.com/udistrital/presupuesto_contractual_mid/controllers:CdpController"] = append(beego.GlobalControllerRouter["github.com/udistrital/presupuesto_contractual_mid/controllers:CdpController"],
		beego.ControllerComments{
			Method:           "GetAll",
			Router:           `/`,
			AllowHTTPMethods: []string{"get"},
			MethodParams:     param.Make(),
			Filters:          nil,
			Params:           nil})

	beego.GlobalControllerRouter["github.com/udistrital/presupuesto_contractual_mid/controllers:CdpController"] = append(beego.GlobalControllerRouter["github.com/udistrital/presupuesto_contractual_mid/controllers:CdpController"],
		beego.ControllerComments{
			Method:           "GetNumerosDisponibilidad",
			Router:           `/numeros-disponibilidad`,
			AllowHTTPMethods: []string{"get"},
			MethodParams:     param.Make(),
			Filters:          nil,
			Params:           nil})

}
