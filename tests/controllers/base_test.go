package controllers

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"sync"
	"testing"

	"github.com/beego/beego/v2/server/web"
	"github.com/udistrital/utils_oas/v2/auditoria"

	"github.com/udistrital/presupuesto_contractual_mid/controllers"
	_ "github.com/udistrital/presupuesto_contractual_mid/routers"
	"github.com/udistrital/presupuesto_contractual_mid/services"
)

func TestMain(m *testing.M) {
	// Lo mismo que autorender = false de conf/app.conf y que main.go.
	web.BConfig.WebConfig.AutoRender = false
	auditoria.InitMiddleware()
	web.ErrorController(&controllers.ErrorController{})
	// Arma la cadena de filtros (routers/legacy.go); en el servicio lo hace beego.Run.
	web.BeeApp.Handlers.Init()
	os.Exit(m.Run())
}

type respuesta struct {
	Success *bool
	// Crudos: las pruebas comparan el tipo con que sale cada campo.
	Status  json.RawMessage
	Message string
	Data    json.RawMessage
}

// fuente simula FinancieraJBPM y guarda las peticiones que recibe.
type fuente struct {
	mu         sync.Mutex
	peticiones []*http.Request
}

func (f *fuente) recibidas() []*http.Request {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.peticiones
}

// simularFuente deja el servicio apuntando a una fuente que responde con estado y cuerpo.
func simularFuente(t *testing.T, estado int, cuerpo string) *fuente {
	t.Helper()
	return simularFuenteCon(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(estado)
		_, _ = w.Write([]byte(cuerpo))
	})
}

func simularFuenteCon(t *testing.T, responder http.HandlerFunc) *fuente {
	t.Helper()
	f := &fuente{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		f.mu.Lock()
		f.peticiones = append(f.peticiones, r)
		f.mu.Unlock()
		responder(w, r)
	}))
	t.Cleanup(srv.Close)
	configurarFuente(t, srv.URL+"/informacion_cdp", srv.URL+"/cdp_vigencia_unidad")
	return f
}

func configurarFuente(t *testing.T, info, consulta string) {
	t.Helper()
	for clave, valor := range map[string]string{services.ClaveInfoCdp: info, services.ClaveConsultaCdp: consulta} {
		if err := web.AppConfig.Set(clave, valor); err != nil {
			t.Fatal(err)
		}
	}
}

func solicitar(t *testing.T, metodo, ruta string, encabezados ...string) (int, respuesta) {
	t.Helper()
	req := httptest.NewRequest(metodo, ruta, nil)
	for i := 0; i+1 < len(encabezados); i += 2 {
		req.Header.Set(encabezados[i], encabezados[i+1])
	}
	rec := httptest.NewRecorder()
	web.BeeApp.Handlers.ServeHTTP(rec, req)
	var r respuesta
	if err := json.Unmarshal(rec.Body.Bytes(), &r); err != nil {
		t.Fatalf("%s: la respuesta no es JSON: %v: %s", ruta, err, rec.Body.String())
	}
	return rec.Code, r
}

// comprobar revisa el contrato completo: código, Success y Status numérico.
func comprobar(t *testing.T, ruta string, codigo int, r respuesta, esperado int, mensaje, data string) {
	t.Helper()
	status, _ := json.Marshal(esperado)
	if codigo != esperado || string(r.Status) != string(status) {
		t.Errorf("%s: se esperaba HTTP y Status %d (número), llegó %d y %s", ruta, esperado, codigo, r.Status)
	}
	if r.Success == nil || *r.Success != (esperado < 400) {
		t.Errorf("%s: Success no corresponde al código %d", ruta, esperado)
	}
	if r.Message != mensaje {
		t.Errorf("%s: se esperaba el mensaje %q, llegó %q", ruta, mensaje, r.Message)
	}
	if string(r.Data) != data {
		t.Errorf("%s: se esperaba Data %s, llegó %s", ruta, data, r.Data)
	}
}
