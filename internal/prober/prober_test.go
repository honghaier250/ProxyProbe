package prober

import (
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"
)

// fakeHTTPProxy simulates an HTTP proxy server.
// It can optionally act as a honeypot (returning 200 immediately without tunneling).
func startFakeHTTPProxy(t *testing.T, isHoneypot bool, targetURL string) net.Listener {
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("failed to listen: %v", err)
	}

	go func() {
		for {
			conn, err := l.Accept()
			if err != nil {
				return
			}
			go func(c net.Conn) {
				defer c.Close()
				
				// Read request (simplified for testing)
				buf := make([]byte, 1024)
				n, err := c.Read(buf)
				if err != nil {
					return
				}
				req := string(buf[:n])

				if strings.HasPrefix(req, "CONNECT") {
					if isHoneypot {
						// Honeypot: Fake CONNECT success, then fake HTTP response
						c.Write([]byte("HTTP/1.1 200 Connection established\r\n\r\n"))
						
						// Wait for the client to send something (like TLS ClientHello)
						c.Read(buf)
						
						// Just send back a fake HTTP response (which will fail TLS Handshake)
						fakeResp := "HTTP/1.1 200 OK\r\nContent-Type: text/plain\r\n\r\nFake Google Response"
						c.Write([]byte(fakeResp))
					} else {
						// Good Proxy: Fake CONNECT success, then wait
						c.Write([]byte("HTTP/1.1 200 Connection established\r\n\r\n"))
						
						// In a real proxy, we'd dial the target and copy bytes.
						// For this test, we just assume the target is another TLS server
						// But honestly, testing full TLS tunneling in a quick unit test is complex.
						// We'll just verify the Handshake fails for honeypots.
					}
				}
			}(conn)
		}
	}()
	return l
}

func TestStrictTransport_Honeypot(t *testing.T) {
	// Start a honeypot proxy
	proxyL := startFakeHTTPProxy(t, true, "")
	defer proxyL.Close()

	proxyURL, _ := url.Parse("http://" + proxyL.Addr().String())
	verifyURL := "https://www.google.com"

	transport := newStrictHTTPTransport(proxyURL, verifyURL, 2*time.Second)
	client := &http.Client{Transport: transport, Timeout: 3 * time.Second}

	// This should fail during TLS handshake, not return a fake 200
	req, _ := http.NewRequest("GET", verifyURL, nil)
	resp, err := client.Do(req)

	if err == nil {
		t.Fatalf("expected error from honeypot proxy, but got a response: %v", resp.StatusCode)
	}

	if !strings.Contains(err.Error(), "TLS handshake failed") {
		t.Errorf("expected TLS handshake error, got: %v", err)
	}
}

func TestStrictTransport_NonHTTPS(t *testing.T) {
	// For non-HTTPS, it should fall back to standard proxy behavior
	// Let's test standard http tunneling
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("Hello HTTP"))
	}))
	defer ts.Close()

	// A very simple proxy that just redirects to the test server
	proxy := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Just act as a direct pass-through for the test
		resp, err := http.Get(r.URL.String())
		if err != nil {
			http.Error(w, err.Error(), 500)
			return
		}
		defer resp.Body.Close()
		io.Copy(w, resp.Body)
	}))
	defer proxy.Close()

	proxyURL, _ := url.Parse(proxy.URL)
	verifyURL := ts.URL // "http://..."

	transport := newStrictHTTPTransport(proxyURL, verifyURL, 2*time.Second)
	client := &http.Client{Transport: transport, Timeout: 3 * time.Second}

	req, _ := http.NewRequest("GET", verifyURL, nil)
	resp, err := client.Do(req)

	if err != nil {
		t.Fatalf("expected success for non-HTTPS target, got error: %v", err)
	}
	defer resp.Body.Close()
	
	if resp.StatusCode != 200 {
		t.Errorf("expected status 200, got %d", resp.StatusCode)
	}
}
