package governmentapi

import (
	"electrodocs/internal/notification/app/model"
	"electrodocs/internal/notification/app/ports"
	b64 "encoding/base64"
	"encoding/xml"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

type SRIGovernmentAPI struct {
	httpClient *http.Client
	accessData model.ServiceAccessData
}

func NewGovernmentPublicAPI(serverAccessData model.ServiceAccessData) ports.GovernmentPublicAPI {
	return &SRIGovernmentAPI{
		httpClient: &http.Client{
			Timeout: 15 * time.Second, // Reducido para evitar bloqueos largos
		},
		accessData: serverAccessData,
	}
}

// Notify sends the signed invoice to the SRI government API and returns the response
func (api *SRIGovernmentAPI) Notify(invoice model.SignedInvoice) (ports.GovermentApiResponse, error) {
	claveAcceso, err := api.extractClaveAccesoFromXML(invoice.Bytes)
	if err != nil {
		return api.buildNotifyErrorResponse([]string{fmt.Sprintf("failed to extract claveAcceso: %v", err)}),
			fmt.Errorf("failed to extract claveAcceso: %w", err)
	}

	invoiceStr := string(invoice.Bytes)
	soapRequest := api.buildReceptionSoapRequest(invoiceStr)

	url := api.accessData.GetURL()
	url = url + "/comprobantes-electronicos-ws/RecepcionComprobantesOffline"
	fmt.Printf("Target URL: %s\n", url)

	// Retry con límite máximo
	var resp *http.Response
	var httpErr error
	maxRetries := 5
	
	for attempt := 1; attempt <= maxRetries; attempt++ {
		// Crear nueva request para cada intento
		req, err := http.NewRequest("POST", url, strings.NewReader(soapRequest))
		if err != nil {
			return api.buildNotifyErrorResponse([]string{fmt.Sprintf("failed to create HTTP request: %v", err)}),
				fmt.Errorf("failed to create HTTP request: %w", err)
		}

		req.Header.Set("Content-Type", "text/xml; charset=utf-8")
		req.Header.Set("SOAPAction", "")
		
		if attempt > 1 {
			// Backoff progresivo más rápido: 2s, 5s, 10s, 20s
			waitTime := time.Duration(attempt*2) * time.Second
			if waitTime > 20*time.Second {
				waitTime = 20 * time.Second
			}
			
			fmt.Printf("[SRI] Reintentando en %v (intento %d/%d)...\n", waitTime, attempt, maxRetries)
			time.Sleep(waitTime)
		}
		
		fmt.Printf("[SRI] Enviando factura al SRI (intento %d/%d)...\n", attempt, maxRetries)
		resp, httpErr = api.httpClient.Do(req)
		
		if httpErr == nil {
			fmt.Printf("[SRI] Conexión exitosa en intento %d\n", attempt)
			break // Éxito, salir del loop
		}
		
		fmt.Printf("[SRI] Error en intento %d: %v\n", attempt, httpErr)
		
		// Si es el último intento, retornar error
		if attempt == maxRetries {
			return api.buildNotifyErrorResponse([]string{fmt.Sprintf("failed after %d attempts: %v", maxRetries, httpErr)}),
				fmt.Errorf("failed after %d attempts: %w", maxRetries, httpErr)
		}
	}
	defer resp.Body.Close()
	fmt.Printf("HTTP response received. Status Code: %d\n", resp.StatusCode)

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		fmt.Printf("Error reading response: %v\n", err)
		return api.buildNotifyErrorResponse([]string{fmt.Sprintf("error reading response: %v", err)}), err
	}

	if resp.StatusCode != 200 {
		fmt.Printf("ERROR: Non-200 status code: %d\n", resp.StatusCode)
		errorMessages := api.parseSoapFault(body, resp.StatusCode)
		return api.buildNotifyErrorResponse(errorMessages),
			fmt.Errorf("server returned status code %d", resp.StatusCode)
	}

	// Unmarshal the response
	var soapResponse SoapResponseEnvelope
	err = xml.Unmarshal(body, &soapResponse)
	if err != nil {
		fmt.Printf("Error unmarshaling response: %v\n", err)
		return api.buildNotifyErrorResponse([]string{fmt.Sprintf("error unmarshaling response: %v", err)}), err
	}

	respuesta := soapResponse.Body.ValidarComprobanteResponse.RespuestaRecepcionComprobante

	// Check if document was returned (rejected)
	if respuesta.Estado == "DEVUELTA" {
		var errorMessages []string

		for _, comprobante := range respuesta.Comprobantes.Comprobante {
			for _, mensaje := range comprobante.Mensajes.Mensaje {
				errorMsg := fmt.Sprintf("Tipo: %s, Mensaje: %s, Identificador: %s, Info Adicional: %s",
					mensaje.Tipo, mensaje.Mensaje, mensaje.Identificador, mensaje.InformacionAdicional)
				errorMessages = append(errorMessages, errorMsg)
			}
		}

		return api.buildNotifyErrorResponse(errorMessages),
			fmt.Errorf("document rejected by SRI: %s", respuesta.Estado)
	}

	successResponse := ports.GovermentApiResponse{
		Status: true,
		Data: map[string]string{
			"Estado":     respuesta.Estado,
			"DocumentId": claveAcceso,
		},
		Messages: []string{fmt.Sprintf("Document received successfully. Estado: %s", respuesta.Estado)},
	}

	return successResponse, nil
}

// extractClaveAccesoFromXML parses the signed XML and extracts the claveAcceso field
func (api *SRIGovernmentAPI) extractClaveAccesoFromXML(xmlBytes []byte) (string, error) {
	type InfoTributaria struct {
		ClaveAcceso string `xml:"claveAcceso"`
	}

	type Factura struct {
		InfoTributaria InfoTributaria `xml:"infoTributaria"`
	}

	var factura Factura
	err := xml.Unmarshal(xmlBytes, &factura)
	if err != nil {
		return "", fmt.Errorf("failed to parse XML: %w", err)
	}

	if factura.InfoTributaria.ClaveAcceso == "" {
		return "", fmt.Errorf("claveAcceso not found in XML")
	}

	return factura.InfoTributaria.ClaveAcceso, nil
}

func (api *SRIGovernmentAPI) buildReceptionSoapRequest(signedXML string) string {
	base64SignedXML := b64.StdEncoding.EncodeToString([]byte(signedXML))

	requestBody := fmt.Sprintf(`<?xml version="1.0" encoding="UTF-8"?>
    <soap:Envelope xmlns:soap="http://schemas.xmlsoap.org/soap/envelope/"
        xmlns:tns="http://ec.gob.sri.ws.recepcion">
    <soap:Body>
        <tns:validarComprobante>
        <xml>%s</xml>
        </tns:validarComprobante>
    </soap:Body>
    </soap:Envelope>`, base64SignedXML)

	return requestBody
}

func (api *SRIGovernmentAPI) CheckDocumentStatus(docuID string) (ports.CheckDocumentStatusResponse, error) {
	time.Sleep(2 * time.Second) // Reducido para mejor rendimiento

	soapRequest := api.buildAuthorizationSoapRequest(docuID)

	url := api.accessData.GetURL()
	url = url + "/comprobantes-electronicos-ws/AutorizacionComprobantesOffline"
	fmt.Printf("Target URL: %s\n", url)

	// Retry con límite para verificación
	var resp *http.Response
	var httpErr error
	maxRetries := 3
	
	for attempt := 1; attempt <= maxRetries; attempt++ {
		// Crear nueva request para cada intento
		req, err := http.NewRequest("POST", url, strings.NewReader(soapRequest))
		if err != nil {
			fmt.Printf("ERROR creating HTTP request: %v\n", err)
			return api.buildErrorResponse([]string{err.Error()}), err
		}

		req.Header.Set("Content-Type", "text/xml; charset=utf-8")
		req.Header.Set("SOAPAction", "")
		
		if attempt > 1 {
			waitTime := 5 * time.Second // Reducido a 5 segundos
			fmt.Printf("[SRI] Reintentando verificación en %v (intento %d/%d)...\n", waitTime, attempt, maxRetries)
			time.Sleep(waitTime)
		}
		
		fmt.Printf("[SRI] Verificando autorización (intento %d/%d)...\n", attempt, maxRetries)
		resp, httpErr = api.httpClient.Do(req)
		
		if httpErr == nil {
			fmt.Printf("[SRI] Verificación exitosa en intento %d\n", attempt)
			break
		}
		
		fmt.Printf("[SRI] Error en verificación (intento %d): %v\n", attempt, httpErr)
		
		// Si es el último intento, retornar error
		if attempt == maxRetries {
			return api.buildErrorResponse([]string{fmt.Sprintf("failed verification after %d attempts: %v", maxRetries, httpErr)}),
				fmt.Errorf("failed verification after %d attempts: %w", maxRetries, httpErr)
		}
	}
	defer resp.Body.Close()

	// Read response body first
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		fmt.Printf("ERROR reading response body: %v\n", err)
		return api.buildErrorResponse([]string{fmt.Sprintf("error reading response: %v", err)}), err
	}

	fmt.Println(string(body))

	// Handle non-200 status codes
	if resp.StatusCode != 200 {
		fmt.Printf("ERROR: Non-200 status code: %d\n", resp.StatusCode)

		// Try to parse SOAP fault if present
		errorMessages := api.parseSoapFault(body, resp.StatusCode)

		return api.buildErrorResponse(errorMessages),
			fmt.Errorf("server returned status code %d", resp.StatusCode)
	}

	// Unmarshal the authorization response
	var soapResponse SoapAuthorizationResponseEnvelope
	err = xml.Unmarshal(body, &soapResponse)
	if err != nil {
		fmt.Printf("ERROR unmarshaling response: %v\n", err)
		fmt.Printf("Failed XML content:\n%s\n", string(body))
		return api.buildErrorResponse([]string{fmt.Sprintf("error unmarshaling response: %v", err)}), err
	}

	respuesta := soapResponse.Body.AutorizacionComprobanteResponse.RespuestaAutorizacionComprobante

	// Check if there are any authorizations
	if len(respuesta.Autorizaciones.Autorizacion) == 0 {
		fmt.Println("ERROR: No authorization found in response")
		return api.buildErrorResponse([]string{"no authorization found for the document"}),
			fmt.Errorf("no authorization found")
	}

	// Get the first authorization
	autorizacion := respuesta.Autorizaciones.Autorizacion[0]

	// Collect messages if any
	messages := api.extractAuthorizationMessages(autorizacion.Mensajes)

	// Check authorization status
	if autorizacion.Estado != "AUTORIZADO" {
		fmt.Printf("Document not authorized. Estado: %s\n", autorizacion.Estado)
		return api.buildErrorResponse(messages),
			fmt.Errorf("document not authorized: %s", autorizacion.Estado)
	}

	// Construir el XML oficial de autorización según la norma del SRI
	autorizacionXML := fmt.Sprintf(`<?xml version="1.0" encoding="UTF-8"?>
<autorizacion>
  <estado>%s</estado>
  <numeroAutorizacion>%s</numeroAutorizacion>
  <fechaAutorizacion class="fechaAutorizacion">%s</fechaAutorizacion>
  <comprobante><![CDATA[%s]]></comprobante>
  <mensajes/>
</autorizacion>`, 
		autorizacion.Estado, 
		autorizacion.NumeroAutorizacion, 
		autorizacion.FechaAutorizacion, 
		autorizacion.Comprobante)

	// Success response
	fmt.Println("Building success response")
	successResponse := api.buildSuccessResponse(autorizacionXML, messages)
	fmt.Printf("Success response: %+v\n", successResponse)

	return successResponse, nil
}

func (api *SRIGovernmentAPI) buildAuthorizationSoapRequest(docId string) string {

	requestBody := fmt.Sprintf(`<?xml version="1.0" encoding="UTF-8"?>
	<soap:Envelope xmlns:soap="http://schemas.xmlsoap.org/soap/envelope/"
		xmlns:tns="http://ec.gob.sri.ws.autorizacion">
	<soap:Body>
		<tns:autorizacionComprobante>
		<claveAccesoComprobante>%s</claveAccesoComprobante>
		</tns:autorizacionComprobante>
	</soap:Body>
	</soap:Envelope>`, docId)

	return requestBody
}

// parseSoapFault attempts to parse SOAP fault from error responses
func (api *SRIGovernmentAPI) parseSoapFault(body []byte, statusCode int) []string {
	type SoapFault struct {
		XMLName xml.Name `xml:"http://schemas.xmlsoap.org/soap/envelope/ Envelope"`
		Body    struct {
			Fault struct {
				FaultCode   string `xml:"faultcode"`
				FaultString string `xml:"faultstring"`
				Detail      struct {
					Message string `xml:",innerxml"`
				} `xml:"detail"`
			} `xml:"http://schemas.xmlsoap.org/soap/envelope/ Fault"`
		} `xml:"http://schemas.xmlsoap.org/soap/envelope/ Body"`
	}

	var soapFault SoapFault
	err := xml.Unmarshal(body, &soapFault)

	if err != nil {
		fmt.Printf("Could not parse as SOAP fault: %v\n", err)
		// Return generic error message
		return []string{
			fmt.Sprintf("HTTP Status: %d", statusCode),
			fmt.Sprintf("Response body: %s", string(body)),
		}
	}

	messages := []string{
		fmt.Sprintf("HTTP Status: %d", statusCode),
		fmt.Sprintf("Fault Code: %s", soapFault.Body.Fault.FaultCode),
		fmt.Sprintf("Fault String: %s", soapFault.Body.Fault.FaultString),
	}

	if soapFault.Body.Fault.Detail.Message != "" {
		messages = append(messages, fmt.Sprintf("Detail: %s", soapFault.Body.Fault.Detail.Message))
	}

	return messages
}

func (api *SRIGovernmentAPI) buildErrorResponse(messages []string) ports.CheckDocumentStatusResponse {
	return ports.CheckDocumentStatusResponse{
		Status:   false,
		Data:     nil,
		Messages: messages,
	}
}

func (api *SRIGovernmentAPI) buildSuccessResponse(data interface{}, messages []string) ports.CheckDocumentStatusResponse {
	return ports.CheckDocumentStatusResponse{
		Status:   true,
		Data:     data,
		Messages: messages,
	}
}

// buildNotifyErrorResponse creates a GovermentApiResponse for error cases in Notify
func (api *SRIGovernmentAPI) buildNotifyErrorResponse(messages []string) ports.GovermentApiResponse {
	fmt.Printf("Building notify error response with messages: %v\n", messages)
	return ports.GovermentApiResponse{
		Status:   false,
		Data:     nil,
		Messages: messages,
	}
}

// extractAuthorizationMessages extracts and formats messages from authorization response
func (api *SRIGovernmentAPI) extractAuthorizationMessages(mensajes MensajesAutorizacion) []string {
	var messages []string
	for _, mensaje := range mensajes.Mensaje {
		messages = append(messages, fmt.Sprintf("Tipo: %s, Mensaje: %s, Identificador: %s, Info: %s",
			mensaje.Tipo, mensaje.Mensaje, mensaje.Identificador, mensaje.InformacionAdicional))
	}
	return messages
}
