package sri

import (
	"context"
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/asn1"
	"encoding/hex"
	"math/big"
	"strings"
	"testing"
)

func TestBuildIssuerName(t *testing.T) {
	// Same test as before, verifying Issuer DN formatting
	serialVal := "1792601215001"
	serialDer, _ := asn1.Marshal(serialVal)

	rdns := []pkixRelativeDistinguishedName{
		{
			{Type: asn1.ObjectIdentifier{2, 5, 4, 5}, Value: serialVal},
		},
		{
			{Type: asn1.ObjectIdentifier{2, 5, 4, 6}, Value: "EC"},
		},
		{
			{Type: asn1.ObjectIdentifier{2, 5, 4, 10}, Value: "Org"},
		},
		{
			{Type: asn1.ObjectIdentifier{2, 5, 4, 11}, Value: "OrgUnit"},
		},
		{
			{Type: asn1.ObjectIdentifier{2, 5, 4, 3}, Value: "CommonName"},
		},
	}

	rawIssuer, err := asn1.Marshal(rdns)
	if err != nil {
		t.Fatalf("Failed to marshal RDNs: %v", err)
	}

	cert := &x509.Certificate{
		RawIssuer: rawIssuer,
	}

	signer := &XMLSigner{}
	issuerName := signer.buildIssuerName(cert)

	hexSerial := hex.EncodeToString(serialDer)
	expected := "CN=CommonName,OU=OrgUnit,O=Org,C=EC,2.5.4.5=#" + hexSerial

	if issuerName != expected {
		t.Errorf("Expected issuerName:\n%s\nGot:\n%s", expected, issuerName)
	}
}

func TestSignDocumentStructure(t *testing.T) {
	signer := NewXMLSigner().(*XMLSigner)

	privKey, _ := rsa.GenerateKey(rand.Reader, 2048)
	template := &x509.Certificate{
		SerialNumber: big.NewInt(1),
		Subject: pkix.Name{
			CommonName: "Test",
		},
	}
	certBytes, _ := x509.CreateCertificate(rand.Reader, template, template, &privKey.PublicKey, privKey)
	cert, _ := x509.ParseCertificate(certBytes)

	doc := []byte("<root>test</root>")
	signedDoc, err := signer.SignDocumentWithSigner(context.Background(), doc, privKey, cert)
	if err != nil {
		t.Fatalf("SignDocumentWithSigner failed: %v", err)
	}

	signedDocStr := string(signedDoc)

	// 1. Check Namespace
	if !strings.Contains(signedDocStr, `xmlns:xades="http://uri.etsi.org/01903/v1.3.2#"`) {
		t.Error("Missing xades namespace definition")
	}
	if strings.Contains(signedDocStr, `xmlns:etsi=`) {
		t.Error("Should not have etsi namespace prefix")
	}

	// 2. Check Algorithms (SHA256)
	if !strings.Contains(signedDocStr, `Algorithm="http://www.w3.org/2001/04/xmlenc#sha256"`) {
		t.Error("Missing SHA256 DigestMethod")
	}
	if !strings.Contains(signedDocStr, `Algorithm="http://www.w3.org/2001/04/xmldsig-more#rsa-sha256"`) {
		t.Error("Missing RSA-SHA256 SignatureMethod")
	}

	// 3. Check References Order and Count
	// Should have exactly 2 references in SignedInfo
	// Document first, then SignedProperties

	parts := strings.Split(signedDocStr, "<ds:Reference")
	// parts[0] before first ref
	// parts[1] first ref
	// parts[2] second ref
	// parts[3]... shouldn't exist if only 2 refs

	if len(parts) != 3 {
		t.Errorf("Expected exactly 2 references, found %d", len(parts)-1)
	} else {
		ref1 := parts[1]
		ref2 := parts[2]

		// Ref 1 should be Document (URI="#comprobante")
		if !strings.Contains(ref1, `URI="#comprobante"`) {
			t.Errorf("First reference should be Document (comprobante), got: %s...", ref1[:50])
		}

		// Ref 2 should be SignedProperties
		if !strings.Contains(ref2, `Type="http://uri.etsi.org/01903#SignedProperties"`) {
			t.Errorf("Second reference should be SignedProperties, got: %s...", ref2[:50])
		}
	}

	// 4. Check KeyInfo (No KeyValue)
	if strings.Contains(signedDocStr, "<ds:KeyValue>") {
		t.Error("KeyInfo should NOT contain KeyValue")
	}
	if !strings.Contains(signedDocStr, "<ds:X509Data>") {
		t.Error("KeyInfo SHOULD contain X509Data")
	}
}
