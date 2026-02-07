package governmentapi

import (
	"encoding/xml"
	"time"
)

type SoapAuthorizationResponseEnvelope struct {
	XMLName xml.Name                      `xml:"http://schemas.xmlsoap.org/soap/envelope/ Envelope"`
	Body    SoapAuthorizationResponseBody `xml:"http://schemas.xmlsoap.org/soap/envelope/ Body"`
}

type SoapAuthorizationResponseBody struct {
	AutorizacionComprobanteResponse AutorizacionComprobanteResponse `xml:"http://ec.gob.sri.ws.autorizacion autorizacionComprobanteResponse"`
}

type AutorizacionComprobanteResponse struct {
	RespuestaAutorizacionComprobante RespuestaComprobante `xml:"RespuestaAutorizacionComprobante"`
}

type RespuestaComprobante struct {
	ClaveAccesoConsultada string         `xml:"claveAccesoConsultada"`
	NumeroComprobantes    string         `xml:"numeroComprobantes"`
	Autorizaciones        Autorizaciones `xml:"autorizaciones"`
}

type Autorizaciones struct {
	Autorizacion []Autorizacion `xml:"autorizacion"`
}

type Autorizacion struct {
	Estado             string               `xml:"estado"`
	NumeroAutorizacion string               `xml:"numeroAutorizacion"`
	FechaAutorizacion  time.Time            `xml:"fechaAutorizacion"`
	Ambiente           string               `xml:"ambiente"`
	Comprobante        string               `xml:"comprobante"`
	Mensajes           MensajesAutorizacion `xml:"mensajes"`
}

type MensajesAutorizacion struct {
	Mensaje []MensajeAutorizacion `xml:"mensaje"`
}

type MensajeAutorizacion struct {
	Identificador        string `xml:"identificador"`
	Mensaje              string `xml:"mensaje"`
	InformacionAdicional string `xml:"informacionAdicional"`
	Tipo                 string `xml:"tipo"`
}
