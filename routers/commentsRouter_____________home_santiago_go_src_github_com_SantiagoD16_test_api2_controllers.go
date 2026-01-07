package routers

import (
	"github.com/astaxie/beego"
	"github.com/astaxie/beego/context/param"
)

func init() {

    beego.GlobalControllerRouter["github.com/SantiagoD16/test_api2/controllers:RolController"] = append(beego.GlobalControllerRouter["github.com/SantiagoD16/test_api2/controllers:RolController"],
        beego.ControllerComments{
            Method: "Post",
            Router: "/",
            AllowHTTPMethods: []string{"post"},
            MethodParams: param.Make(),
            Filters: nil,
            Params: nil})

    beego.GlobalControllerRouter["github.com/SantiagoD16/test_api2/controllers:RolController"] = append(beego.GlobalControllerRouter["github.com/SantiagoD16/test_api2/controllers:RolController"],
        beego.ControllerComments{
            Method: "GetAll",
            Router: "/",
            AllowHTTPMethods: []string{"get"},
            MethodParams: param.Make(),
            Filters: nil,
            Params: nil})

    beego.GlobalControllerRouter["github.com/SantiagoD16/test_api2/controllers:RolController"] = append(beego.GlobalControllerRouter["github.com/SantiagoD16/test_api2/controllers:RolController"],
        beego.ControllerComments{
            Method: "GetOne",
            Router: "/:id",
            AllowHTTPMethods: []string{"get"},
            MethodParams: param.Make(),
            Filters: nil,
            Params: nil})

    beego.GlobalControllerRouter["github.com/SantiagoD16/test_api2/controllers:RolController"] = append(beego.GlobalControllerRouter["github.com/SantiagoD16/test_api2/controllers:RolController"],
        beego.ControllerComments{
            Method: "Put",
            Router: "/:id",
            AllowHTTPMethods: []string{"put"},
            MethodParams: param.Make(),
            Filters: nil,
            Params: nil})

    beego.GlobalControllerRouter["github.com/SantiagoD16/test_api2/controllers:RolController"] = append(beego.GlobalControllerRouter["github.com/SantiagoD16/test_api2/controllers:RolController"],
        beego.ControllerComments{
            Method: "Delete",
            Router: "/:id",
            AllowHTTPMethods: []string{"delete"},
            MethodParams: param.Make(),
            Filters: nil,
            Params: nil})

    beego.GlobalControllerRouter["github.com/SantiagoD16/test_api2/controllers:UsuarioController"] = append(beego.GlobalControllerRouter["github.com/SantiagoD16/test_api2/controllers:UsuarioController"],
        beego.ControllerComments{
            Method: "GetAll",
            Router: "/",
            AllowHTTPMethods: []string{"get"},
            MethodParams: param.Make(),
            Filters: nil,
            Params: nil})

    beego.GlobalControllerRouter["github.com/SantiagoD16/test_api2/controllers:UsuarioController"] = append(beego.GlobalControllerRouter["github.com/SantiagoD16/test_api2/controllers:UsuarioController"],
        beego.ControllerComments{
            Method: "GetOne",
            Router: "/:id",
            AllowHTTPMethods: []string{"get"},
            MethodParams: param.Make(),
            Filters: nil,
            Params: nil})

    beego.GlobalControllerRouter["github.com/SantiagoD16/test_api2/controllers:UsuarioController"] = append(beego.GlobalControllerRouter["github.com/SantiagoD16/test_api2/controllers:UsuarioController"],
        beego.ControllerComments{
            Method: "Put",
            Router: "/:id",
            AllowHTTPMethods: []string{"put"},
            MethodParams: param.Make(),
            Filters: nil,
            Params: nil})

    beego.GlobalControllerRouter["github.com/SantiagoD16/test_api2/controllers:UsuarioController"] = append(beego.GlobalControllerRouter["github.com/SantiagoD16/test_api2/controllers:UsuarioController"],
        beego.ControllerComments{
            Method: "Delete",
            Router: "/:id",
            AllowHTTPMethods: []string{"delete"},
            MethodParams: param.Make(),
            Filters: nil,
            Params: nil})

    beego.GlobalControllerRouter["github.com/SantiagoD16/test_api2/controllers:UsuarioController"] = append(beego.GlobalControllerRouter["github.com/SantiagoD16/test_api2/controllers:UsuarioController"],
        beego.ControllerComments{
            Method: "Post",
            Router: "/usuario",
            AllowHTTPMethods: []string{"post"},
            MethodParams: param.Make(),
            Filters: nil,
            Params: nil})

}
