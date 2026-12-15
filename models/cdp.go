// Package models describe las respuestas para Swagger. El servicio no convierte
// los CDP a estas estructuras: los pasa tal como llegan de la fuente.
package models

// CdpDetalle es la información de un CDP por rubro o solicitud
type CdpDetalle struct {
	Vigencia             string `json:"vigencia"`
	Descripcion          string `json:"descripcion"`
	RubroInterno         string `json:"rubro_interno"`
	Estado               string `json:"estado"`
	Justificacion        string `json:"justificacion"`
	IdSolCdp             string `json:"id_sol_cdp"`
	NombreDependencia    string `json:"nombre_dependencia"`
	FechaRegistro        string `json:"fecha_registro"`
	Observaciones        string `json:"observaciones"`
	NumeroDisponibilidad string `json:"numero_disponibilidad"`
	NumSolAdq            string `json:"num_sol_adq"`
	ValorContratacion    string `json:"valor_contratacion"`
	EstadoCdp            string `json:"estadocdp"`
}

// CdpLista es un número de disponibilidad con el estado de su CDP
type CdpLista struct {
	Vigencia             string `json:"vigencia"`
	NumeroNecesidad      string `json:"numero_necesidad"`
	EstadoNecesidad      string `json:"estado_necesidad"`
	NumeroDisponibilidad string `json:"numero_disponibilidad"`
	EstadoCdp            string `json:"estadocdp"`
	NombreDependencia    string `json:"nombre_dependencia"`
	IdNecesidad          string `json:"id_necesidad"`
}

// RespuestaCdpDetalle es la respuesta de /v1/cdps
type RespuestaCdpDetalle struct {
	Success bool         `json:"Success"`
	Status  int          `json:"Status"`
	Message string       `json:"Message"`
	Data    []CdpDetalle `json:"Data"`
}

// RespuestaCdpLista es la respuesta de /v1/cdps/numeros-disponibilidad
type RespuestaCdpLista struct {
	Success bool       `json:"Success"`
	Status  int        `json:"Status"`
	Message string     `json:"Message"`
	Data    []CdpLista `json:"Data"`
}
