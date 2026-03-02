package prober

import (
	"bufio"
	"context"
	"crypto/tls"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"time"

	"golang.org/x/net/proxy"
)

// newStrictHTTPTransport creates a transport that strictly validates HTTPS proxies
// by enforcing a successful CONNECT tunnel and TLS handshake before sending the HTTP request.
// If the target is HTTP (not HTTPS), it falls back to standard proxying.
func newStrictHTTPTransport(proxyURL *url.URL, verifyURL string, timeout time.Duration) *http.Transport {
	return &http.Transport{
		// For standard HTTP targets, the built-in proxy mechanism works fine.
		Proxy: http.ProxyURL(proxyURL),
		
		// For HTTPS targets, DialTLSContext is called instead of DialContext.
		// We intercept it to manually build the CONNECT tunnel and perform the TLS handshake.
		DialTLSContext: func(ctx context.Context, network, addr string) (net.Conn, error) {
			// 1. Dial the proxy server directly via TCP
			proxyAddr := proxyURL.Host
			if proxyURL.Port() == "" {
				proxyAddr += ":80"
			}
			
			conn, err := net.DialTimeout("tcp", proxyAddr, timeout)
			if err != nil {
				return nil, fmt.Errorf("failed to dial proxy: %w", err)
			}

			// 2. Send the CONNECT request
			connectReq := fmt.Sprintf("CONNECT %s HTTP/1.1\r\nHost: %s\r\n\r\n", addr, addr)
			if _, err := conn.Write([]byte(connectReq)); err != nil {
				conn.Close()
				return nil, fmt.Errorf("failed to send CONNECT: %w", err)
			}

			// 3. Read and verify the CONNECT response
			br := bufio.NewReader(conn)
			resp, err := http.ReadResponse(br, nil)
			if err != nil {
				conn.Close()
				return nil, fmt.Errorf("failed to read CONNECT response: %w", err)
			}
			if resp.StatusCode != 200 {
				conn.Close()
				return nil, fmt.Errorf("proxy refused CONNECT with status: %d", resp.StatusCode)
			}

			// 4. Wrap with TLS and explicitly perform Handshake
			// Since DialTLSContext is supposed to return a TLS connection, this is the correct place.
			host, _, _ := net.SplitHostPort(addr)
			tlsConfig := &tls.Config{
				InsecureSkipVerify: true,
				ServerName:         host,
			}
			tlsConn := tls.Client(conn, tlsConfig)
			
			if err := tlsConn.SetDeadline(time.Now().Add(timeout)); err != nil {
				tlsConn.Close()
				return nil, fmt.Errorf("failed to set tls deadline: %w", err)
			}
			if err := tlsConn.HandshakeContext(ctx); err != nil {
				tlsConn.Close()
				return nil, fmt.Errorf("TLS handshake failed (likely a fake/intercepting proxy): %w", err)
			}
			
			tlsConn.SetDeadline(time.Time{})

			return tlsConn, nil
		},
		TLSClientConfig: &tls.Config{InsecureSkipVerify: true},
	}
}

// newStrictSOCKS5Transport creates a transport that strictly validates HTTPS proxies over SOCKS5
// by explicitly performing the TLS handshake before returning the connection to the HTTP client.
func newStrictSOCKS5Transport(dialer proxy.Dialer, verifyURL string, timeout time.Duration) *http.Transport {
	return &http.Transport{
		// For standard HTTP (non-TLS) targets, use the SOCKS dialer directly.
		DialContext: func(ctx context.Context, network, addr string) (net.Conn, error) {
			if contextDialer, ok := dialer.(proxy.ContextDialer); ok {
				return contextDialer.DialContext(ctx, network, addr)
			}
			// Fallback
			connChan := make(chan net.Conn, 1)
			errChan := make(chan error, 1)
			go func() {
				c, e := dialer.Dial(network, addr)
				if e != nil {
					errChan <- e
					return
				}
				connChan <- c
			}()
			select {
			case <-ctx.Done():
				return nil, ctx.Err()
			case err := <-errChan:
				return nil, fmt.Errorf("socks5 dial failed: %w", err)
			case conn := <-connChan:
				return conn, nil
			}
		},

		// For HTTPS targets, DialTLSContext is called. We use the SOCKS dialer, then wrap in TLS.
		DialTLSContext: func(ctx context.Context, network, addr string) (net.Conn, error) {
			var conn net.Conn
			var err error

			if contextDialer, ok := dialer.(proxy.ContextDialer); ok {
				conn, err = contextDialer.DialContext(ctx, network, addr)
			} else {
				connChan := make(chan net.Conn, 1)
				errChan := make(chan error, 1)
				go func() {
					c, e := dialer.Dial(network, addr)
					if e != nil {
						errChan <- e
						return
					}
					connChan <- c
				}()
				
				select {
				case <-ctx.Done():
					return nil, ctx.Err()
				case err = <-errChan:
				case conn = <-connChan:
				}
			}

			if err != nil {
				return nil, fmt.Errorf("socks5 dial failed: %w", err)
			}

			host, _, _ := net.SplitHostPort(addr)
			tlsConfig := &tls.Config{
				InsecureSkipVerify: true,
				ServerName:         host,
			}
			tlsConn := tls.Client(conn, tlsConfig)

			if err := tlsConn.SetDeadline(time.Now().Add(timeout)); err != nil {
				tlsConn.Close()
				return nil, fmt.Errorf("failed to set tls deadline: %w", err)
			}
			if err := tlsConn.HandshakeContext(ctx); err != nil {
				tlsConn.Close()
				return nil, fmt.Errorf("TLS handshake failed over SOCKS5 (likely a fake/intercepting proxy): %w", err)
			}

			tlsConn.SetDeadline(time.Time{})

			return tlsConn, nil
		},
		TLSClientConfig: &tls.Config{InsecureSkipVerify: true},
	}
}
