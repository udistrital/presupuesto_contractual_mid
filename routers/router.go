// @APIVersion 1.0.0
// @Title presupuesto_contractual_mid
// @Description API MID de presupuesto contractual (ARGO): consulta los CDP en el servicio financiero
// @Contact computo@udistrital.edu.co
// @License GPL-3.0
// @LicenseUrl https://www.gnu.org/licenses/gpl-3.0.html
package routers

import (
	"github.com/udistrital/presupuesto_contractual_mid/controllers"

	beego "github.com/beego/beego/v2/server/web"
)

func init() {
	ns := beego.NewNamespace("/v1",

		beego.NSNamespace("/cdps",
			beego.NSInclude(
				&controllers.CdpController{},
			),
		),
	)
	beego.AddNamespace(ns)
}
