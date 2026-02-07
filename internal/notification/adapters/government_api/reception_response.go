package governmentapi

import "encoding/xml"

// Define structs for the SOAP response
type SoapResponseEnvelope struct {
	XMLName xml.Name         `xml:"http://schemas.xmlsoap.org/soap/envelope/ Envelope"`
	Body    SoapResponseBody `xml:"http://schemas.xmlsoap.org/soap/envelope/ Body"`
}

type SoapResponseBody struct {
	ValidarComprobanteResponse ValidarComprobanteResponse `xml:"http://ec.gob.sri.ws.recepcion validarComprobanteResponse"`
}

type ValidarComprobanteResponse struct {
	RespuestaRecepcionComprobante RespuestaSolicitud `xml:"RespuestaRecepcionComprobante"`
}

type RespuestaSolicitud struct {
	Estado       string       `xml:"estado"`
	Comprobantes Comprobantes `xml:"comprobantes"`
}

type Comprobantes struct {
	Comprobante []Comprobante `xml:"comprobante"`
}

type Comprobante struct {
	ClaveAcceso string   `xml:"claveAcceso"`
	Mensajes    Mensajes `xml:"mensajes"`
}

type Mensajes struct {
	Mensaje []Mensaje `xml:"mensaje"`
}

type Mensaje struct {
	Identificador        string `xml:"identificador"`
	Mensaje              string `xml:"mensaje"`
	InformacionAdicional string `xml:"informacionAdicional"`
	Tipo                 string `xml:"tipo"`
}
