package proxyprotocol

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"net"
)

var proxyV2Signature = []byte{
	0x0D, 0x0A, 0x0D, 0x0A, 0x00, 0x0D, 0x0A, 0x51, 0x55, 0x49, 0x54, 0x0A,
}

type ProxyProtocol struct {
	version int
}

func NewProxyProtocol(version int) *ProxyProtocol {
	return &ProxyProtocol{version: version}
}

func (p *ProxyProtocol) Wrap(clientConn net.Conn, backendConn net.Conn) (net.Conn, error) {
	if p.version != 2 {
		return nil, fmt.Errorf("only PROXY protocol v2 is supported in this middleware")
	}

	header, err := p.buildV2Header(clientConn)
	if err != nil {
		return nil, fmt.Errorf("failed to build proxy header: %w", err)
	}

	// Inject the header before any application data flows
	if _, err := backendConn.Write(header); err != nil {
		return nil, fmt.Errorf("failed to write proxy header to backend: %w", err)
	}

	return backendConn, nil
}

func (p *ProxyProtocol) buildV2Header(clientConn net.Conn) ([]byte, error) {
	clientAddr, ok1 := clientConn.RemoteAddr().(*net.TCPAddr)
	proxyAddr, ok2 := clientConn.LocalAddr().(*net.TCPAddr)

	if !ok1 || !ok2 {
		return nil, fmt.Errorf("connections must be TCP")
	}

	clientIP := clientAddr.IP.To4()
	proxyIP := proxyAddr.IP.To4()

	if clientIP == nil || proxyIP == nil {
		return nil, fmt.Errorf("IPv6 not currently supported")
	}

	buf := new(bytes.Buffer)
	buf.Write(proxyV2Signature)
	buf.WriteByte(0x21) // Version 2, Command PROXY
	buf.WriteByte(0x11) // IPv4, TCP

	err := binary.Write(buf, binary.BigEndian, uint16(12))
	if err != nil {
		return nil, err
	} // Address block length

	buf.Write(clientIP)
	buf.Write(proxyIP)
	err = binary.Write(buf, binary.BigEndian, uint16(clientAddr.Port))
	if err != nil {
		return nil, err
	}
	err = binary.Write(buf, binary.BigEndian, uint16(proxyAddr.Port))
	if err != nil {
		return nil, err
	}

	return buf.Bytes(), nil
}
