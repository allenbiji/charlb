package middleware

import "net"

type ConnWrapper interface {
	Wrap(conn net.Conn) (net.Conn, error)
}
