package sri

import (
	"context"
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"electrodocs/internal/signing/app/ports"
	"encoding/asn1"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"strings"
	"time"

	"github.com/beevik/etree"
	dsig "github.com/russellhaering/goxmldsig"
)

type XMLSigner struct{}

func NewXMLSigner() ports.DocumentSigner {
	return &XMLSigner{}
}

// Update the SignDocumentWithSigner method
func (s *XMLSigner) SignDocumentWithSigner(ctx context.Context, document []byte, signer crypto.Signer, certificate *x509.Certificate) ([]byte, error) {
	if len(document) == 0 {
		return nil, fmt.Errorf("document data is empty")
	}
	if signer == nil {
		return nil, fmt.Errorf("signer is nil")
	}
	if certificate == nil {
		return nil, fmt.Errorf("certificate is nil")
	}

	docID := "comprobante"

	// Generate unique IDs
	signatureID := fmt.Sprintf("xmldsig-%s", s.generateUUID())
	signedInfoID := signatureID + "-signedinfo"
	signatureValueID := fmt.Sprintf("%s-sigvalue", signatureID)
	signedPropertiesID := fmt.Sprintf("%s-signedprops", signatureID)
	referenceID := fmt.Sprintf("%s-ref0", signatureID)
	keyInfoId := fmt.Sprintf("%s-keyinfo", signatureID)

	now := time.Now()
	signingTime := fmt.Sprintf("%s.%03d%s",
		now.Format("2006-01-02T15:04:05"),
		now.Nanosecond()/1000000,
		now.Format("-07:00"),
	)

	issuerName := s.buildIssuerName(certificate)
	serialNumber := certificate.SerialNumber.String()
	certDigestValue := s.calculateSHADigest(certificate.Raw)

	// Build SignedProperties element (without namespaces)
	signedPropertiesElem := s.buildSignedPropertiesXML(
		signedPropertiesID,
		signingTime,
		certDigestValue,
		issuerName,
		serialNumber,
		referenceID,
	)

	// Create QUALIFIED version with namespaces for canonicalization
	qualifiedSignedProperties := s.createQualifiedElement(signedPropertiesElem, true)

	// Canonicalize the QUALIFIED version
	canonicalSignedProperties, err := s.canonicalizeElement(qualifiedSignedProperties)
	if err != nil {
		return nil, fmt.Errorf("failed to canonicalize SignedProperties: %w", err)
	}
	signedPropertiesDigest := s.calculateSHADigest(canonicalSignedProperties)

	// Calculate document digest
	docDigest, err := s.calculateDocumentDigest(document)
	if err != nil {
		return nil, fmt.Errorf("failed to calculate document digest: %w", err)
	}

	// Build KeyInfo
	keyInfoElem := s.buildKeyInfoElement(keyInfoId, base64.StdEncoding.EncodeToString(certificate.Raw), certificate)



	// Build SignedInfo element (without namespaces)
	signedInfoElem := s.buildSignedInfoElement(
		signedInfoID,
		referenceID,
		docID,
		docDigest,
		signedPropertiesID,
		signedPropertiesDigest,
	)

	// Create QUALIFIED version with namespaces for canonicalization
	qualifiedSignedInfo := s.createQualifiedElement(signedInfoElem, false)

	// Canonicalize the QUALIFIED version
	signedInfoCanonical, err := s.canonicalizeElement(qualifiedSignedInfo)
	if err != nil {
		return nil, fmt.Errorf("failed to canonicalize SignedInfo: %w", err)
	}

	// Sign the canonical SignedInfo
	signedInfoHash := sha256.Sum256(signedInfoCanonical)

	rsaPrivateKey, ok := signer.(*rsa.PrivateKey)
	if !ok {
		return nil, fmt.Errorf("signer must be an RSA private key for SRI compliance")
	}

	signature, err := rsa.SignPKCS1v15(nil, rsaPrivateKey, crypto.SHA256, signedInfoHash[:])
	if err != nil {
		return nil, fmt.Errorf("failed to sign digest: %w", err)
	}

	signatureValue := base64.StdEncoding.EncodeToString(signature)

	// Build the complete signature structure
	signatureElem := s.buildCompleteSignature(
		signatureID,
		signedInfoElem,
		signatureValueID,
		signatureValue,
		keyInfoElem,
		signedPropertiesElem,
	)

	// Insert signature into document
	signedDoc := s.insertSignatureIntoDocument(document, signatureElem)

	return signedDoc, nil
}

func (s *XMLSigner) canonicalizeElement(elem *etree.Element) ([]byte, error) {
	c14n := dsig.MakeC14N10RecCanonicalizer()
	return c14n.Canonicalize(elem)
}

func (s *XMLSigner) buildSignedPropertiesXML(
	signedPropsID,
	signingTime,
	certDigest,
	issuerName,
	serialNumber,
	referenceID string,
) *etree.Element {
	const (
		dsNamespace    = "ds"
		xadesNamespace = "xades"
	)

	// Create DigestMethod element
	digestMethod := &etree.Element{
		Space: dsNamespace,
		Tag:   "DigestMethod",
		Attr: []etree.Attr{
			{Key: "Algorithm", Value: "http://www.w3.org/2001/04/xmlenc#sha256"},
		},
	}

	// Create DigestValue element
	digestValue := &etree.Element{
		Space: dsNamespace,
		Tag:   "DigestValue",
	}
	digestValue.SetText(certDigest)

	// Create CertDigest element
	certDigestElem := &etree.Element{
		Space: xadesNamespace,
		Tag:   "CertDigest",
		Child: []etree.Token{digestMethod, digestValue},
	}

	// Create X509IssuerName element
	x509IssuerName := &etree.Element{
		Space: dsNamespace,
		Tag:   "X509IssuerName",
	}
	x509IssuerName.SetText(issuerName)

	// Create X509SerialNumber element
	x509SerialNumber := &etree.Element{
		Space: dsNamespace,
		Tag:   "X509SerialNumber",
	}
	x509SerialNumber.SetText(serialNumber)

	// Create IssuerSerial element
	issuerSerial := &etree.Element{
		Space: xadesNamespace,
		Tag:   "IssuerSerial",
		Child: []etree.Token{x509IssuerName, x509SerialNumber},
	}

	// Create Cert element
	cert := &etree.Element{
		Space: xadesNamespace,
		Tag:   "Cert",
		Child: []etree.Token{certDigestElem, issuerSerial},
	}

	// Create SigningCertificate element
	signingCertificate := &etree.Element{
		Space: xadesNamespace,
		Tag:   "SigningCertificate",
		Child: []etree.Token{cert},
	}

	// Create SigningTime element
	signingTimeElem := &etree.Element{
		Space: xadesNamespace,
		Tag:   "SigningTime",
	}
	signingTimeElem.SetText(signingTime)

	// Create SignedSignatureProperties element
	signedSignatureProperties := &etree.Element{
		Space: xadesNamespace,
		Tag:   "SignedSignatureProperties",
		Child: []etree.Token{signingTimeElem, signingCertificate},
	}

	// Create Description element
	description := &etree.Element{
		Space: xadesNamespace,
		Tag:   "Description",
	}
	description.SetText("FIRMA DIGITAL SRI")

	// Create MimeType element
	mimeType := &etree.Element{
		Space: xadesNamespace,
		Tag:   "MimeType",
	}
	mimeType.SetText("text/xml")

	// Create Encoding element
	encoding := &etree.Element{
		Space: xadesNamespace,
		Tag:   "Encoding",
	}
	encoding.SetText("UTF-8")

	// Create DataObjectFormat element
	dataObjectFormat := &etree.Element{
		Space: xadesNamespace,
		Tag:   "DataObjectFormat",
		Attr: []etree.Attr{
			{Key: "ObjectReference", Value: "#" + referenceID},
		},
		Child: []etree.Token{description, mimeType, encoding},
	}

	// Create SignedDataObjectProperties element
	signedDataObjectProperties := &etree.Element{
		Space: xadesNamespace,
		Tag:   "SignedDataObjectProperties",
		Child: []etree.Token{dataObjectFormat},
	}

	// Create SignedProperties element (root)
	signedProperties := &etree.Element{
		Space: xadesNamespace,
		Tag:   "SignedProperties",
		Attr: []etree.Attr{
			{Key: "Id", Value: signedPropsID},
		},
		Child: []etree.Token{signedSignatureProperties, signedDataObjectProperties},
	}

	return signedProperties
}

func (s *XMLSigner) elementToString(elem *etree.Element) string {
	doc := etree.NewDocument()
	doc.SetRoot(elem)
	doc.WriteSettings.CanonicalEndTags = true
	output, _ := doc.WriteToString()
	return output
}

func (s *XMLSigner) buildKeyInfoElement(keyInfoId string, certData string, certificate *x509.Certificate) *etree.Element {
	const (
		dsNamespace = "ds"
	)

	// Create X509Certificate element
	x509Certificate := &etree.Element{
		Space: dsNamespace,
		Tag:   "X509Certificate",
	}
	x509Certificate.SetText(certData)

	// Create X509Data element
	x509Data := &etree.Element{
		Space: dsNamespace,
		Tag:   "X509Data",
		Child: []etree.Token{x509Certificate},
	}

	// Create KeyInfo element (root)
	keyInfo := &etree.Element{
		Space: dsNamespace,
		Tag:   "KeyInfo",
		// KeyInfo ID is optional in some schemas, but let's keep it if needed or remove if not.
		// The valid XML has KeyInfo but NO ID attribute on it?
		// Wait, the valid XML: <ds:KeyInfo><ds:X509Data>...</ds:X509Data></ds:KeyInfo>
		// It does NOT have an Id attribute.
		Child: []etree.Token{x509Data},
	}

	return keyInfo
}

func (s *XMLSigner) intToBytes(n int) []byte {
	if n == 0 {
		return []byte{0}
	}

	// Calculate number of bytes needed
	bytes := make([]byte, 0, 4)
	for n > 0 {
		bytes = append([]byte{byte(n & 0xFF)}, bytes...)
		n >>= 8
	}
	return bytes
}

func (s *XMLSigner) buildSignedInfoElement(
	signedInfoID,
	docReferenceID,
	docID,
	docDigest,
	signedPropertiesID,
	signedPropertiesDigest string,
) *etree.Element {
	const (
		dsNamespace    = "ds"
		xadesNamespace = "xades"
	)

	const (
		canonicalizationAlgorithm   = "http://www.w3.org/TR/2001/REC-xml-c14n-20010315"
		signatureAlgorithm          = "http://www.w3.org/2001/04/xmldsig-more#rsa-sha256"
		envelopedSignatureAlgorithm = "http://www.w3.org/2000/09/xmldsig#enveloped-signature"
		digestAlgorithm             = "http://www.w3.org/2001/04/xmlenc#sha256"
		signedPropertiesType        = "http://uri.etsi.org/01903#SignedProperties"
	)

	// Create CanonicalizationMethod element
	canonicalizationMethod := &etree.Element{
		Space: dsNamespace,
		Tag:   "CanonicalizationMethod",
		Attr: []etree.Attr{
			{Key: "Algorithm", Value: canonicalizationAlgorithm},
		},
	}

	// Create SignatureMethod element
	signatureMethod := &etree.Element{
		Space: dsNamespace,
		Tag:   "SignatureMethod",
		Attr: []etree.Attr{
			{Key: "Algorithm", Value: signatureAlgorithm},
		},
	}

	// Reference 1: Document reference (with enveloped-signature transform)
	transform := &etree.Element{
		Space: dsNamespace,
		Tag:   "Transform",
		Attr: []etree.Attr{
			{Key: "Algorithm", Value: envelopedSignatureAlgorithm},
		},
	}

	transforms := &etree.Element{
		Space: dsNamespace,
		Tag:   "Transforms",
		Child: []etree.Token{transform},
	}

	digestMethod1 := &etree.Element{
		Space: dsNamespace,
		Tag:   "DigestMethod",
		Attr: []etree.Attr{
			{Key: "Algorithm", Value: digestAlgorithm},
		},
	}

	digestValue1 := &etree.Element{
		Space: dsNamespace,
		Tag:   "DigestValue",
	}
	digestValue1.SetText(docDigest)

	documentReference := &etree.Element{
		Space: dsNamespace,
		Tag:   "Reference",
		Attr: []etree.Attr{
			{Key: "Id", Value: docReferenceID},
			{Key: "URI", Value: "#" + docID},
		},
		Child: []etree.Token{transforms, digestMethod1, digestValue1},
	}

	// Reference 2: SignedProperties reference
	digestMethod2 := &etree.Element{
		Space: dsNamespace,
		Tag:   "DigestMethod",
		Attr: []etree.Attr{
			{Key: "Algorithm", Value: digestAlgorithm},
		},
	}

	digestValue2 := &etree.Element{
		Space: dsNamespace,
		Tag:   "DigestValue",
	}
	digestValue2.SetText(signedPropertiesDigest)

	signedPropertiesReference := &etree.Element{
		Space: dsNamespace,
		Tag:   "Reference",
		Attr: []etree.Attr{
			{Key: "Type", Value: signedPropertiesType},
			{Key: "URI", Value: "#" + signedPropertiesID},
		},
		Child: []etree.Token{digestMethod2, digestValue2},
	}

	// Reference 3: KeyInfo reference - REMOVED per valid XML structure

	// Create SignedInfo element with all references
	// Order matters: Document, SignedProperties
	signedInfo := &etree.Element{
		Space: dsNamespace,
		Tag:   "SignedInfo",
		Child: []etree.Token{
			canonicalizationMethod,
			signatureMethod,
			documentReference,
			signedPropertiesReference,
		},
	}

	return signedInfo
}

func (s *XMLSigner) buildCompleteSignature(signatureID string, signedInfoElem *etree.Element, signatureValueID, signatureValue string, keyInfoElem *etree.Element, signedPropertiesElem *etree.Element) string {
	const (
		dsNamespace    = "ds"
		xadesNamespace = "xades"
	)

	// Parse the XML strings into etree elements
	signedInfoDoc := etree.NewDocument()
	signedInfoDoc.WriteSettings.CanonicalEndTags = true
	err := signedInfoDoc.ReadFromString(s.elementToString(signedInfoElem))
	if err != nil {
		panic(fmt.Sprintf("failed to parse signedInfoXML: %v", err))
	}
	signedInfoElemParsed := signedInfoDoc.Root()

	keyInfoDoc := etree.NewDocument()
	keyInfoDoc.WriteSettings.CanonicalEndTags = true
	err = keyInfoDoc.ReadFromString(s.elementToString(keyInfoElem))
	if err != nil {
		panic(fmt.Sprintf("failed to parse keyInfoXML: %v", err))
	}
	keyInfoElemParsed := keyInfoDoc.Root()

	qualifyingProperties := &etree.Element{
		Space: xadesNamespace,
		Tag:   "QualifyingProperties",
		Attr: []etree.Attr{
			{Space: "xmlns", Key: xadesNamespace, Value: "http://uri.etsi.org/01903/v1.3.2#"},
			{Key: "Target", Value: "#" + signatureID},
		},
		Child: []etree.Token{signedPropertiesElem},
	}

	// Create Object element (root)
	object := &etree.Element{
		Space: dsNamespace,
		Tag:   "Object",
		Attr: []etree.Attr{
			{Key: "Id", Value: "object-" + signatureID},
		},
		Child: []etree.Token{qualifyingProperties},
	}

	// Create SignatureValue element
	signatureValueElem := &etree.Element{
		Space: dsNamespace,
		Tag:   "SignatureValue",
		Attr: []etree.Attr{
			{Key: "Id", Value: signatureValueID},
		},
	}
	signatureValueElem.SetText(signatureValue)

	// Create Signature element (root)
	signature := &etree.Element{
		Space: dsNamespace,
		Tag:   "Signature",
		Attr: []etree.Attr{
			{Space: "xmlns", Key: dsNamespace, Value: "http://www.w3.org/2000/09/xmldsig#"},
			{Key: "Id", Value: signatureID},
		},
		Child: []etree.Token{signedInfoElemParsed, signatureValueElem, keyInfoElemParsed, object},
	}

	return s.elementToString(signature)
}

func (s *XMLSigner) generateUUID() string {
	b := make([]byte, 16)
	rand.Read(b)
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:])
}

func (s *XMLSigner) calculateSHADigest(data []byte) string {
	hash := sha256.Sum256(data)
	return base64.StdEncoding.EncodeToString(hash[:])
}

func (s *XMLSigner) canonicalizeXML(xmlContent string) ([]byte, error) {
	doc := etree.NewDocument()
	if err := doc.ReadFromString(xmlContent); err != nil {
		return nil, fmt.Errorf("failed to parse XML: %w", err)
	}

	c14n := dsig.MakeC14N10RecCanonicalizer()
	return c14n.Canonicalize(doc.Root())
}

func (s *XMLSigner) calculateDocumentDigest(document []byte) (string, error) {
	docStr := string(document)
	docStr = s.removeXMLDeclaration(docStr)

	canonical, err := s.canonicalizeXML(docStr)
	if err != nil {
		return "", fmt.Errorf("canonicalization failed: %w", err)
	}

	hash := sha256.Sum256([]byte(canonical))
	digest := base64.StdEncoding.EncodeToString(hash[:])

	return digest, nil
}

func (s *XMLSigner) removeXMLDeclaration(docStr string) string {
	if idx := strings.Index(docStr, "?>"); idx != -1 {
		return strings.TrimSpace(docStr[idx+2:])
	}
	return docStr
}

func (s *XMLSigner) insertSignatureIntoDocument(document []byte, signatureXML string) []byte {
	// Parse the document
	doc := etree.NewDocument()
	doc.WriteSettings.CanonicalEndTags = true
	err := doc.ReadFromBytes(document)
	if err != nil {
		panic(fmt.Sprintf("failed to parse document: %v", err))
	}

	// Parse the signature XML
	sigDoc := etree.NewDocument()
	sigDoc.WriteSettings.CanonicalEndTags = true
	err = sigDoc.ReadFromString(signatureXML)
	if err != nil {
		panic(fmt.Sprintf("failed to parse signature XML: %v", err))
	}
	signatureElem := sigDoc.Root()

	// Get the root element and append the signature
	root := doc.Root()
	root.AddChild(signatureElem)

	// Write back to bytes with canonical end tags
	result, err := doc.WriteToBytes()
	if err != nil {
		panic(fmt.Sprintf("failed to write document to bytes: %v", err))
	}

	return result
}

func (s *XMLSigner) createQualifiedElement(elem *etree.Element, includeEtsiNamespace bool) *etree.Element {
	const (
		dsNamespace    = "ds"
		xadesNamespace = "xades"
	)

	// Create a copy of the element
	qualified := elem.Copy()

	// Add namespace declarations to make it self-contained
	qualified.Attr = append(qualified.Attr,
		etree.Attr{Space: "xmlns", Key: dsNamespace, Value: "http://www.w3.org/2000/09/xmldsig#"},
	)

	if includeEtsiNamespace {
		qualified.Attr = append(qualified.Attr,
			etree.Attr{Space: "xmlns", Key: xadesNamespace, Value: "http://uri.etsi.org/01903/v1.3.2#"},
		)
	}

	return qualified
}

func (s *XMLSigner) buildIssuerName(cert *x509.Certificate) string {
	var rdns pkixRDNSequence
	if _, err := asn1.Unmarshal(cert.RawIssuer, &rdns); err != nil {
		return cert.Issuer.String()
	}

	var parts []string
	// Iterate in reverse order to match RFC 4514 / XAdES expectations
	for i := len(rdns) - 1; i >= 0; i-- {
		for _, atv := range rdns[i] {
			value, ok := atv.Value.(string)
			if !ok {
				// Handle non-string values if necessary, or skip
				// For now, let's try to handle PrintableString/UTF8String which unmarshal to string
				// If it's not a string, we might need to handle it specifically
				continue
			}

			// Escape special characters in value
			value = s.escapeDNValue(value)

			oidStr := atv.Type.String()
			switch oidStr {
			case "2.5.4.3":
				parts = append(parts, "CN="+value)
			case "2.5.4.11":
				parts = append(parts, "OU="+value)
			case "2.5.4.10":
				parts = append(parts, "O="+value)
			case "2.5.4.6":
				parts = append(parts, "C="+value)
			case "2.5.4.5":
				// SerialNumber: Use OID and hex encoded value as seen in valid XML
				// The valid XML has 2.5.4.5=#130d31373932363031323135303031
				// 13 is PrintableString tag, 0d is length 13.
				// We need to re-marshal the value to get the ASN.1 bytes to hex encode.
				// However, atv.Value is already the Go value.
				// Let's construct the ASN.1 DER encoding of the value.
				derBytes, err := asn1.Marshal(atv.Value)
				if err == nil {
					hexVal := hex.EncodeToString(derBytes)
					parts = append(parts, "2.5.4.5=#"+hexVal)
				} else {
					parts = append(parts, "SERIALNUMBER="+value)
				}
			default:
				parts = append(parts, oidStr+"="+value)
			}
		}
	}

	return strings.Join(parts, ",")
}

func (s *XMLSigner) escapeDNValue(value string) string {
	replacer := strings.NewReplacer(
		",", "\\,",
		"=", "\\=",
		"+", "\\+",
		"<", "\\<",
		">", "\\>",
		"#", "\\#",
		";", "\\;",
	)
	return replacer.Replace(value)
}

type pkixRDNSequence []pkixRelativeDistinguishedName
type pkixRelativeDistinguishedName []pkixAttributeTypeAndValue
type pkixAttributeTypeAndValue struct {
	Type  asn1.ObjectIdentifier
	Value interface{}
}
