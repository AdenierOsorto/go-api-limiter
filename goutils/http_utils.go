package utils

import (
	"bytes"
	"crypto/tls"
	"crypto/x509"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"

	"github.com/sanservices/apilogger/v2"
)

func Get(urlStr string, respBody interface{}, apiKey string, authorization string) error {
	req, err := http.NewRequest("GET", urlStr, nil)
	if err != nil {
		return err
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("apiKey", apiKey)
	req.Header.Set("Authorization", "Bearer "+authorization)

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		// Go's TLS handshake errors are wrapped in *url.Error
		if urlErr, ok := err.(*url.Error); ok {
			switch e := urlErr.Err.(type) {
			case x509.CertificateInvalidError:
				fmt.Println("===== TLS Certificate Invalid =====")
				fmt.Printf("Reason: %v\n", e.Reason)
				printCert(e.Cert)
			case x509.UnknownAuthorityError:
				fmt.Println("===== Unknown Certificate Authority =====")
				printCert(e.Cert)
			case x509.HostnameError:
				fmt.Println("===== Hostname Mismatch =====")
				printCert(e.Certificate)
			default:
				apilogger.Error(req.Context(), apilogger.LogCatServiceOutput, urlErr.Err)
			}
		}
		return err
	}
	defer resp.Body.Close()

	if resp.TLS != nil {
		for _, cert := range resp.TLS.PeerCertificates {
			fmt.Println("===== Certificate =====")
			fmt.Printf("Subject CN: %s\n", cert.Subject.CommonName)
			fmt.Printf("Issuer CN: %s\n", cert.Issuer.CommonName)
			fmt.Printf("Not Before: %s\n", cert.NotBefore)
			fmt.Printf("Not After:  %s\n", cert.NotAfter)
			fmt.Printf("DNS Names:  %v\n", cert.DNSNames)
			fmt.Println()
		}
	}

	// If no error, decode response
	if err := json.NewDecoder(resp.Body).Decode(respBody); err != nil {
		return err
	}

	return nil
}

// Helper to pretty-print certificate info
func printCert(cert *x509.Certificate) {
	if cert == nil {
		fmt.Println("No certificate available")
		return
	}
	fmt.Printf("Subject CN: %s\n", cert.Subject.CommonName)
	fmt.Printf("Issuer CN:  %s\n", cert.Issuer.CommonName)
	fmt.Printf("Valid From: %s\n", cert.NotBefore)
	fmt.Printf("Valid To:   %s\n", cert.NotAfter)
	fmt.Printf("DNS Names:  %v\n", cert.DNSNames)
}

func Post(url string, reqBody interface{}, respBody interface{}, apiKey string, authorization string) error {
	// Marshal the request body into JSON
	requestBodyBytes, err := json.Marshal(reqBody)
	if err != nil {
		return err
	}

	// Create a new POST request with the JSON body
	req, err := http.NewRequest("POST", url, bytes.NewBuffer(requestBodyBytes))
	if err != nil {
		return err
	}

	// Add headers
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("apiKey", apiKey)
	req.Header.Set("Authorization", "Bearer "+authorization)

	// Create a custom HTTP client with TLS configuration
	client := &http.Client{
		Transport: &http.Transport{
			TLSClientConfig: &tls.Config{
				InsecureSkipVerify: true,
			},
		},
	}

	// Send the HTTP request and handle the response
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	bb, err := io.ReadAll(resp.Body)
	if err != nil {
		return err
	}

	err = json.Unmarshal(bb, &respBody)
	if err != nil {
		return err
	}

	return nil
}
