package services

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/beego/beego/v2/server/web"

	"github.com/udistrital/presupuesto_contractual_mid/services"
)

func apuntar(t *testing.T, responder http.HandlerFunc) {
	t.Helper()
	srv := httptest.NewServer(responder)
	t.Cleanup(srv.Close)
	for _, clave := range []string{services.ClaveInfoCdp, services.ClaveConsultaCdp} {
		if err := web.AppConfig.Set(clave, srv.URL); err != nil {
			t.Fatal(err)
		}
	}
}

// auditoria.InitMiddleware deja el token en el contexto con la clave
// "Authorization", y request.GetWithContext de utils_oas lo reenvía.
func TestElTokenNoSeReenviaALaFuente(t *testing.T) {
	llamadas := 0
	apuntar(t, func(w http.ResponseWriter, r *http.Request) {
		llamadas++
		if v, ok := r.Header["Authorization"]; ok {
			t.Errorf("la fuente recibió Authorization: %v", v)
		}
		_, _ = w.Write([]byte(`{"informacion_cdp":{},"cdps_vigencia":{}}`))
	})
	//nolint:staticcheck // la misma clave que usa utils_oas
	ctx := context.WithValue(context.Background(), "Authorization", "Bearer prueba")
	if _, err := services.ConsultarCdp(ctx, "2024", "14", "01"); err != nil {
		t.Error(err)
	}
	if _, err := services.ListarNumerosDisponibilidad(ctx, "2024", "01"); err != nil {
		t.Error(err)
	}
	if llamadas != 2 {
		t.Errorf("se esperaban 2 llamadas, llegaron %d", llamadas)
	}
}

// Aunque el controlador ya valida, el servicio no deja salir de la ruta del recurso.
func TestLosParametrosSeEscapan(t *testing.T) {
	apuntar(t, func(w http.ResponseWriter, r *http.Request) {
		if ruta := r.URL.EscapedPath(); ruta != "/2024/..%2F..%2Flista%3Fa=1/01" {
			t.Errorf("ruta inesperada: %s", ruta)
		}
		_, _ = w.Write([]byte(`{"informacion_cdp":{}}`))
	})
	if _, err := services.ConsultarCdp(context.Background(), "2024", "../../lista?a=1", "01"); err != nil {
		t.Error(err)
	}
}

func TestTiempoAgotado(t *testing.T) {
	apuntar(t, func(_ http.ResponseWriter, r *http.Request) {
		select {
		case <-r.Context().Done():
		case <-time.After(2 * time.Second):
		}
	})
	ctx, cancelar := context.WithTimeout(context.Background(), 30*time.Millisecond)
	defer cancelar()
	if _, err := services.ConsultarCdp(ctx, "2024", "14", "01"); !errors.Is(err, services.ErrTiempoAgotado) {
		t.Errorf("se esperaba ErrTiempoAgotado, llegó %v", err)
	}
}

func TestAvisarConfiguracionFaltante(t *testing.T) {
	_ = web.AppConfig.Set(services.ClaveInfoCdp, "")
	services.AvisarConfiguracionFaltante() // solo deja el aviso en el log
}
