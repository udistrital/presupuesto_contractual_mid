package controllers

// LEGACY #434: borrar junto con routers/legacy.go.

import (
	"net/http"
	"testing"
)

func TestContratoAnterior(t *testing.T) {
	for ruta, fuente := range map[string]string{
		"/cdps?vigencia=2024&numeroDisponibilidad=14&unidadEjecutora=01":                              "/informacion_cdp/2024/14/01",
		"/cdps?vigencia=2024&numero_disponibilidad=14&unidad_ejecutora=01":                            "/informacion_cdp/2024/14/01",
		"/v1/cdps?vigencia=2024&numeroDisponibilidad=14&unidadEjecutora=01":                           "/informacion_cdp/2024/14/01",
		"/v1/cdps?vigencia=2024&numeroDisponibilidad=99&numero_disponibilidad=14&unidad_ejecutora=01": "/informacion_cdp/2024/14/01",
		"/cdps/numeros-disponibilidad?vigencia=2024&unidadEjecutora=01":                               "/cdp_vigencia_unidad/2024/01",
		"/v1/cdps/numeros-disponibilidad?vigencia=2024&unidadEjecutora=01":                            "/cdp_vigencia_unidad/2024/01",
	} {
		f := simularFuente(t, 200, `{"informacion_cdp":{"cdp":[{"a":1}]},"cdps_vigencia":{"cdp":[{"a":1}]}}`)
		codigo, r := solicitar(t, http.MethodGet, ruta)
		if codigo != 200 || string(r.Status) != "200" || string(r.Data) != `[{"a":1}]` {
			t.Errorf("%s: llegó %d %s %s", ruta, codigo, r.Status, r.Data)
		}
		if p := f.recibidas(); len(p) != 1 || p[0].URL.Path != fuente {
			t.Errorf("%s: se esperaba una llamada a %s, llegó %+v", ruta, fuente, p)
		}
	}
}

func TestContratoAnteriorTambienValida(t *testing.T) {
	simularFuente(t, 200, `{}`)
	ruta := "/cdps?vigencia=2024&numeroDisponibilidad=../../lista/2024&unidadEjecutora=01"
	codigo, r := solicitar(t, http.MethodGet, ruta)
	comprobar(t, ruta, codigo, r, 400, "El parámetro numero_disponibilidad debe tener solo dígitos", "null")
	ruta = "/cdps?vigencia=2024"
	codigo, r = solicitar(t, http.MethodGet, ruta)
	comprobar(t, ruta, codigo, r, 400, "El parámetro numero_disponibilidad es obligatorio", "null")
}

func TestSoloSeConviertenLasRutasDeCdps(t *testing.T) {
	for _, ruta := range []string{"/cdpsx", "/otra/cdps"} {
		codigo, r := solicitar(t, http.MethodGet, ruta)
		comprobar(t, ruta, codigo, r, 404, "Recurso no encontrado", "null")
	}
}
