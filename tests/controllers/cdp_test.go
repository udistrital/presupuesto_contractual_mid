package controllers

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/beego/beego/v2/server/web"

	"github.com/udistrital/presupuesto_contractual_mid/services"
)

const (
	rutaDetalle = "/v1/cdps?vigencia=2024&numero_disponibilidad=14&unidad_ejecutora=01"
	rutaLista   = "/v1/cdps/numeros-disponibilidad?vigencia=2024&unidad_ejecutora=01"

	sinServicio = "No fue posible consultar el servicio financiero"
)

func TestConsultaConDatos(t *testing.T) {
	for _, caso := range []struct{ ruta, envoltorio, mensaje, fuente string }{
		{rutaDetalle, "informacion_cdp", "CDP Encontrado", "/informacion_cdp/2024/14/01"},
		{rutaLista, "cdps_vigencia", "Se encontraron CDPs", "/cdp_vigencia_unidad/2024/01"},
	} {
		f := simularFuente(t, 200, `{"`+caso.envoltorio+`":{"cdp":[{"numero_disponibilidad":"14"},{"numero_disponibilidad":"14"}]}}`)
		codigo, r := solicitar(t, http.MethodGet, caso.ruta)
		comprobar(t, caso.ruta, codigo, r, 200, caso.mensaje, `[{"numero_disponibilidad":"14"},{"numero_disponibilidad":"14"}]`)
		if p := f.recibidas(); len(p) != 1 || p[0].URL.Path != caso.fuente {
			t.Errorf("%s: se esperaba una llamada a %s, llegó %+v", caso.ruta, caso.fuente, p)
		} else if p[0].Header.Get("Accept") != "application/json" {
			t.Errorf("sin Accept la fuente responde XML; llegó %q", p[0].Header.Get("Accept"))
		}
	}
}

// Los campos que el servicio no conoce, los nulos, el orden y los números grandes pasan intactos.
func TestLosCamposPasanIntactos(t *testing.T) {
	cdp := `{"estadocdp":"VIGENTE","campo_nuevo":{"b":1,"a":[null]},"id_necesidad":null,"valor":12345678901234567890.10}`
	simularFuente(t, 200, `{"informacion_cdp":{"cdp":[`+cdp+`]}}`)
	codigo, r := solicitar(t, http.MethodGet, rutaDetalle)
	comprobar(t, rutaDetalle, codigo, r, 200, "CDP Encontrado", "["+cdp+"]")
}

func TestUnSoloCdpComoObjetoLlegaEnLista(t *testing.T) {
	simularFuente(t, 200, `{"informacion_cdp":{"cdp":{"numero_disponibilidad":"14"}}}`)
	codigo, r := solicitar(t, http.MethodGet, rutaDetalle)
	comprobar(t, rutaDetalle, codigo, r, 200, "CDP Encontrado", `[{"numero_disponibilidad":"14"}]`)
}

func TestSinCdpResponde200ConListaVacia(t *testing.T) {
	for _, contenido := range []string{`{}`, `{"cdp":[]}`, `{"cdp":null}`, `null`} {
		simularFuente(t, 200, `{"informacion_cdp":`+contenido+`,"cdps_vigencia":`+contenido+`}`)
		codigo, r := solicitar(t, http.MethodGet, rutaDetalle)
		comprobar(t, rutaDetalle, codigo, r, 200, "CDP no encontrado", "[]")
		codigo, r = solicitar(t, http.MethodGet, rutaLista)
		comprobar(t, rutaLista, codigo, r, 200, "No se encontraron CDPs", "[]")
	}
}

func TestParametrosInvalidosRespondenSinLlamarALaFuente(t *testing.T) {
	f := simularFuente(t, 200, `{}`)
	for ruta, mensaje := range map[string]string{
		"/v1/cdps": "El parámetro vigencia es obligatorio",
		"/v1/cdps?vigencia=2024&unidad_ejecutora=01":                                                   "El parámetro numero_disponibilidad es obligatorio",
		"/v1/cdps?vigencia=2024&numero_disponibilidad=14":                                              "El parámetro unidad_ejecutora es obligatorio",
		"/v1/cdps?vigencia=&numero_disponibilidad=14&unidad_ejecutora=01":                              "El parámetro vigencia es obligatorio",
		"/v1/cdps?vigencia=24&numero_disponibilidad=14&unidad_ejecutora=01":                            "El parámetro vigencia debe tener cuatro dígitos",
		"/v1/cdps?vigencia=2024&numeroDisponibilidad=14&unidadEjecutora=01":                            "El parámetro numero_disponibilidad es obligatorio",
		"/v1/cdps/numeros-disponibilidad?vigencia=2024&unidadEjecutora=01":                             "El parámetro unidad_ejecutora es obligatorio",
		"/v1/cdps?vigencia=202a&numero_disponibilidad=14&unidad_ejecutora=01":                          "El parámetro vigencia debe tener cuatro dígitos",
		"/v1/cdps?vigencia=%20&numero_disponibilidad=14&unidad_ejecutora=01":                           "El parámetro vigencia debe tener cuatro dígitos",
		"/v1/cdps?vigencia=2024&numero_disponibilidad=%20&unidad_ejecutora=01":                         "El parámetro numero_disponibilidad debe tener solo dígitos",
		"/v1/cdps?vigencia=24&numero_disponibilidad=x&unidad_ejecutora=":                               "El parámetro vigencia debe tener cuatro dígitos",
		"/v1/cdps?vigencia=2024&numero_disponibilidad=1a&unidad_ejecutora=01":                          "El parámetro numero_disponibilidad debe tener solo dígitos",
		"/v1/cdps?vigencia=2024&numero_disponibilidad=-1&unidad_ejecutora=01":                          "El parámetro numero_disponibilidad debe tener solo dígitos",
		"/v1/cdps?vigencia=2024&numero_disponibilidad=14&unidad_ejecutora=0x1":                         "El parámetro unidad_ejecutora debe tener solo dígitos",
		"/v1/cdps?vigencia=2024&numero_disponibilidad=14%0A&unidad_ejecutora=01":                       "El parámetro numero_disponibilidad debe tener solo dígitos",
		"/v1/cdps?vigencia=2024&numero_disponibilidad=../../lista/2024&unidad_ejecutora=01":            "El parámetro numero_disponibilidad debe tener solo dígitos",
		"/v1/cdps?vigencia=2024&numero_disponibilidad=..%2F..%2Flista%2F2024&unidad_ejecutora=01":      "El parámetro numero_disponibilidad debe tener solo dígitos",
		"/v1/cdps/numeros-disponibilidad?vigencia=2024":                                                "El parámetro unidad_ejecutora es obligatorio",
		"/v1/cdps/numeros-disponibilidad?unidad_ejecutora=01":                                          "El parámetro vigencia es obligatorio",
		"/v1/cdps/numeros-disponibilidad?vigencia=20245&unidad_ejecutora=01":                           "El parámetro vigencia debe tener cuatro dígitos",
		"/v1/cdps/numeros-disponibilidad?vigencia=2024&unidad_ejecutora=../informacion_cdp/2024/14/01": "El parámetro unidad_ejecutora debe tener solo dígitos",
	} {
		codigo, r := solicitar(t, http.MethodGet, ruta)
		comprobar(t, ruta, codigo, r, 400, mensaje, "null")
	}
	if p := f.recibidas(); len(p) != 0 {
		t.Errorf("la fuente recibió %d peticiones con parámetros inválidos", len(p))
	}
}

func TestFallaDeLaFuenteResponde502(t *testing.T) {
	for nombre, caso := range map[string]struct {
		estado int
		cuerpo string
	}{
		"500":               {500, `{"Fault":{"faultstring":"DATABASE_ERROR en 10.0.0.1"}}`},
		"404":               {404, `{}`},
		"no es JSON":        {200, "OK"},
		"XML":               {200, "<informacion_cdp/>"},
		"vacía":             {200, ""},
		"sin envoltorio":    {200, `{"Fault":{}}`},
		"otra forma":        {200, `{"informacion_cdp":"x","cdps_vigencia":"x"}`},
		"cdp no es lista":   {200, `{"informacion_cdp":{"cdp":"x"},"cdps_vigencia":{"cdp":7}}`},
		"lista en la raíz":  {200, `[]`},
		"JSON interrumpido": {200, `{"informacion_cdp":{"cdp":[{"a":`},
	} {
		t.Run(nombre, func(t *testing.T) {
			simularFuente(t, caso.estado, caso.cuerpo)
			for _, ruta := range []string{rutaDetalle, rutaLista} {
				codigo, r := solicitar(t, http.MethodGet, ruta)
				comprobar(t, ruta, codigo, r, 502, sinServicio, "null")
			}
		})
	}
}

func TestFuenteCaidaOSinConfigurarResponde502(t *testing.T) {
	srv := httptest.NewServer(http.NotFoundHandler())
	srv.Close()
	for _, direccion := range []string{srv.URL, "", "://mal"} {
		configurarFuente(t, direccion, direccion)
		for _, ruta := range []string{rutaDetalle, rutaLista} {
			codigo, r := solicitar(t, http.MethodGet, ruta)
			comprobar(t, ruta, codigo, r, 502, sinServicio, "null")
		}
	}
}

func TestFuenteLentaResponde504(t *testing.T) {
	anterior := services.TiempoEspera
	services.TiempoEspera = 50 * time.Millisecond
	t.Cleanup(func() { services.TiempoEspera = anterior })

	esperar := func(_ http.ResponseWriter, r *http.Request) {
		select {
		case <-r.Context().Done():
		case <-time.After(2 * time.Second):
		}
	}
	for nombre, responder := range map[string]http.HandlerFunc{
		"no contesta": esperar,
		"se queda a mitad del cuerpo": func(w http.ResponseWriter, r *http.Request) {
			_, _ = w.Write([]byte(`{"informacion_cdp":{"cdp":[`))
			w.(http.Flusher).Flush()
			esperar(w, r)
		},
	} {
		t.Run(nombre, func(t *testing.T) {
			simularFuenteCon(t, responder)
			codigo, r := solicitar(t, http.MethodGet, rutaDetalle)
			comprobar(t, rutaDetalle, codigo, r, 504, "El servicio financiero no respondió a tiempo", "null")
		})
	}
}

func TestLaDireccionDeLaFuenteToleraBarraFinal(t *testing.T) {
	f := simularFuente(t, 200, `{"informacion_cdp":{}}`)
	configurarFuente(t, web.AppConfig.DefaultString(services.ClaveInfoCdp, "")+"/", "")
	solicitar(t, http.MethodGet, rutaDetalle)
	if p := f.recibidas(); len(p) != 1 || p[0].URL.Path != "/informacion_cdp/2024/14/01" {
		t.Errorf("la barra final cambió la ruta: %+v", p)
	}
}

func TestRutaOMetodoInexistente(t *testing.T) {
	for _, caso := range []struct {
		metodo, ruta string
		codigo       int
		mensaje      string
	}{
		{http.MethodGet, "/v1/no-existe", 404, "Recurso no encontrado"},
		{http.MethodGet, "/cdps?vigencia=2024&numero_disponibilidad=14&unidad_ejecutora=01", 404, "Recurso no encontrado"},
		{http.MethodGet, "/cdps/numeros-disponibilidad?vigencia=2024&unidad_ejecutora=01", 404, "Recurso no encontrado"},
		{http.MethodPost, "/v1/cdps", 404, "Recurso no encontrado"},
		{"OTRO", "/v1/cdps", 405, "Método no permitido"},
	} {
		codigo, r := solicitar(t, caso.metodo, caso.ruta)
		comprobar(t, caso.metodo+" "+caso.ruta, codigo, r, caso.codigo, caso.mensaje, "null")
	}
}
