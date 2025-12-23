package neureka

import (
	"bytes"
	"crypto/tls"
	"net"
	"net/http"
	"net/url"
	"time"
)

// httpRoundtrip configures the HTTP transport.
var httpRoundtrip = &http.Transport{
	TLSClientConfig: &tls.Config{
		InsecureSkipVerify: true,
	},
	DisableKeepAlives: false,
	Proxy:             http.ProxyFromEnvironment,
	DialContext: (&net.Dialer{
		Timeout:   5 * time.Second,
		KeepAlive: 30 * time.Second,
	}).DialContext,
	MaxIdleConns:        100,
	MaxIdleConnsPerHost: 10,
	IdleConnTimeout:     30 * time.Second,
	TLSHandshakeTimeout: 2 * time.Second,
}

// HttpGet sends an HTTP GET request.
func HttpGet(ul string, header http.Header, params url.Values, tmout int64) (*http.Response, error) {
	// Process the parameters.
	query := ""
	if params != nil {
		query += "?" + params.Encode()
	}

	// Initialize the request configuration.
	request, err := http.NewRequest("GET", ul+query, nil)
	if err != nil {
		return nil, err
	}

	// Process the request headers.
	if header != nil {
		request.Header = header
	}

	cli := http.Client{
		Timeout:   time.Second * time.Duration(tmout),
		Transport: httpRoundtrip,
	}

	// Send the request.
	return cli.Do(request)
}

// HttpPost sends an HTTP POST request.
func HttpPost(ul string, header http.Header, data []byte, tmout int64) (*http.Response, error) {
	// Initialize the request configuration.
	request, err := http.NewRequest("POST", ul, bytes.NewReader(data))
	if err != nil {
		return nil, err
	}

	// Process the request headers.
	if header != nil {
		request.Header = header
	}

	cli := http.Client{
		Timeout:   time.Second * time.Duration(tmout),
		Transport: httpRoundtrip,
	}

	// Send the request.
	return cli.Do(request)
}

// HttpPut sends an HTTP PUT request.
func HttpPut(ul string, header http.Header, data []byte, tmout int64) (*http.Response, error) {
	// Initialize the request configuration.
	request, err := http.NewRequest("PUT", ul, bytes.NewReader(data))
	if err != nil {
		return nil, err
	}

	// Process the request headers.
	if header != nil {
		request.Header = header
	}

	cli := http.Client{
		Timeout:   time.Second * time.Duration(tmout),
		Transport: httpRoundtrip,
	}

	// Send the request.
	return cli.Do(request)
}

// HttpDelete sends an HTTP DELETE request.
func HttpDelete(ul string, header http.Header, params url.Values, tmout int64) (*http.Response, error) {
	// Process the parameters.
	query := ""
	if params != nil {
		query += "?" + params.Encode()
	}

	// Initialize the request configuration.
	request, err := http.NewRequest("DELETE", ul+query, nil)
	if err != nil {
		return nil, err
	}

	// Process the request headers.
	if header != nil {
		request.Header = header
	}

	cli := http.Client{
		Timeout:   time.Second * time.Duration(tmout),
		Transport: httpRoundtrip,
	}

	// Send the request.
	return cli.Do(request)
}
