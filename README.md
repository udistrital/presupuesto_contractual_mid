# presupuesto_contractual_mid

API MID de presupuesto contractual (ARGO) construida con Beego v2. Consulta los certificados de disponibilidad presupuestal (CDP) en el servicio financiero (FinancieraJBPM) y los entrega con el formato de respuesta de las APIs de la OATI. No tiene base de datos y solo expone consultas.

## Especificaciones Técnicas

### Tecnologías Implementadas y Versiones

* [Golang](https://github.com/udistrital/introduccion_oas/blob/master/instalacion_de_herramientas/golang.md) 1.25
* [BeeGo](https://github.com/udistrital/introduccion_oas/blob/master/instalacion_de_herramientas/beego.md) v2.3.10 (`github.com/beego/beego/v2`) y Bee CLI v2.3.0
* [utils_oas](https://github.com/udistrital/utils_oas) v2 (`github.com/udistrital/utils_oas/v2`)
* [Docker](https://docs.docker.com/engine/install/ubuntu/)
* [Docker Compose](https://docs.docker.com/compose/)

### Variables de Entorno

```shell
PRESUPUESTO_CONTRACTUAL_MID_HTTP_PORT=[puerto de ejecución, por defecto 8080]
PRESUPUESTO_CONTRACTUAL_MID_RUN_MODE=[modo de ejecución: dev | prod, por defecto prod]
PARAMETER_STORE=[prefijo del Parameter Store de AWS, para X-Ray; vacío en local]
ENDP_INFO_CDP_FINANCIERA=[recurso informacion_cdp de FinancieraJBPM, ej: http://host:puerto/wso2eiserver/services/servicio/informacion_cdp]
ENDP_CONSULTA_CDP_FINANCIERA=[recurso cdp_vigencia_unidad de FinancieraJBPM, ej: http://host:puerto/wso2eiserver/services/servicio/cdp_vigencia_unidad]
```

**NOTA:** Las variables se pueden ver en el fichero [conf/app.conf](conf/app.conf). Las dos `ENDP_...` son obligatorias y van sin barra final; el servicio les agrega los parámetros de la ruta. Si falta alguna, el servicio arranca, lo avisa en el log y responde 502 en las consultas que la usan.

### Endpoints

| Método | Ruta | Parámetros (obligatorios) | Recurso de FinancieraJBPM |
|---|---|---|---|
| GET | `/v1/cdps` | `vigencia`, `numero_disponibilidad`, `unidad_ejecutora` | `informacion_cdp/{vigencia}/{numero}/{unidad}` |
| GET | `/v1/cdps/numeros-disponibilidad` | `vigencia`, `unidad_ejecutora` | `cdp_vigencia_unidad/{vigencia}/{unidad}` |
| GET | `/` | — | — (estado del servicio) |

`vigencia` lleva cuatro dígitos; los demás parámetros, solo dígitos. Ejemplo:

```shell
curl "http://localhost:8080/v1/cdps?vigencia=2024&numero_disponibilidad=14&unidad_ejecutora=01"
```

```json
{ "Success": true, "Status": 200, "Message": "CDP Encontrado", "Data": [{ "numero_disponibilidad": "14", "...": "..." }] }
```

| Caso | Código | Data |
|---|---|---|
| Con CDP | 200 | Lista con los CDP, con los campos tal como llegan de la fuente |
| Sin CDP | 200 | `[]` |
| Parámetro faltante o inválido | 400 | `null` |
| La fuente falla o responde algo inesperado | 502 | `null` (el detalle queda en el log) |
| La fuente no responde en 30 segundos | 504 | `null` |

De forma temporal también se aceptan las rutas sin `/v1` y los parámetros `numeroDisponibilidad` y `unidadEjecutora` ([routers/legacy.go](routers/legacy.go)).

### Ejecución del Proyecto

```shell
#1. Clonar el repositorio
git clone https://github.com/udistrital/presupuesto_contractual_mid

#2. Moverse a la carpeta del repositorio
cd presupuesto_contractual_mid

#3. Descargar las dependencias del proyecto
go mod download

#4. Instalar Bee CLI (si no está instalado)
go install github.com/beego/bee/v2@v2.3.0

#5. Alimentar todas las variables de entorno que utiliza el proyecto y ejecutar
PRESUPUESTO_CONTRACTUAL_MID_HTTP_PORT=[puerto] PRESUPUESTO_CONTRACTUAL_MID_RUN_MODE=[dev|prod] ENDP_INFO_CDP_FINANCIERA=[recurso] ENDP_CONSULTA_CDP_FINANCIERA=[recurso] bee run -downdoc=true -gendoc=true
```

En modo `dev` la documentación Swagger queda disponible en `http://localhost:[puerto]/swagger/`.

### Ejecución Dockerfile

```shell
# Compilar el binario (el Dockerfile copia el ejecutable "main" y conf/app.conf)
GOOS=linux GOARCH=amd64 go build -o main

# Construir la imagen
docker build --tag=presupuesto_contractual_mid . --no-cache

# Ejecutar el contenedor
docker run -p 8080:8080 --env-file .env presupuesto_contractual_mid
```

### Ejecución docker-compose

```shell
#1. Crear un fichero con el nombre **.env** con las variables de entorno descritas arriba

#2. Crear la network **back_end** para los contenedores
docker network create back_end

#3. Ejecutar el compose del contenedor
docker compose up --build

#4. Comprobar que el contenedor esté en ejecución
docker ps
```

### Ejecución Pruebas

Pruebas unitarias (simulan la fuente; no requieren red):

```shell
go test ./... -v
```

Cobertura:

```shell
go test ./... -coverpkg=./... -coverprofile=coverage.out
go tool cover -func=coverage.out
```

## Licencia

This file is part of presupuesto_contractual_mid.

presupuesto_contractual_mid is free software: you can redistribute it and/or modify it under the terms of the GNU General Public License as published by the Free Software Foundation, either version 3 of the License, or (at your option) any later version.

presupuesto_contractual_mid is distributed in the hope that it will be useful, but WITHOUT ANY WARRANTY; without even the implied warranty of MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE. See the GNU General Public License for more details.

You should have received a copy of the GNU General Public License along with presupuesto_contractual_mid. If not, see https://www.gnu.org/licenses/.
