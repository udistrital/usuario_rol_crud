// @APIVersion 1.0.0
// @Title beego Test API
// @Description beego has a very cool tools to autogenerate documents for your API
// @Contact astaxie@gmail.com
// @TermsOfServiceUrl http://beego.me/
// @License Apache 2.0
// @LicenseUrl http://www.apache.org/licenses/LICENSE-2.0.html
package routers

import (
	"github.com/udistrital/usuario_rol_crud/controllers"

	"github.com/astaxie/beego"
)

func init() {
	ns := beego.NewNamespace("/v1",

		beego.NSNamespace("/roles",
			beego.NSInclude(
				&controllers.RolController{},
			),
		),

		beego.NSNamespace("/usuarios",
			// Ruta estática registrada antes del NSInclude para que /usuarios/periodos/:documento
			// tenga prioridad sobre la ruta dinámica /usuarios/:id y no sea capturada por ella.
			beego.NSRouter("/periodos/:documento", &controllers.UsuarioController{}, "get:GetPeriodosByDocumento"),
			beego.NSInclude(
				&controllers.UsuarioController{},
			),
		),

		beego.NSNamespace("/periodos-rol-usuarios",
			beego.NSInclude(
				&controllers.PeriodoRolUsuarioController{},
			),
		),
	)
	beego.AddNamespace(ns)
}
