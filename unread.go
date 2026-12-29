package cmux

import (
	"errors"
	"io"
	"net"
)

func UnwrapUnreadConn(conn net.Conn) (net.Conn, []byte) {
	if us, ok := conn.(*unreadConn); ok {
		_, prefix := UnwrapUnread(us.Reader)
		return us.Conn, prefix
	}
	return conn, nil
}

func UnreadConn(conn net.Conn, prefix []byte) net.Conn {
	if len(prefix) == 0 {
		return conn
	}
	if us, ok := conn.(*unreadConn); ok {
		us.Reader = Unread(us.Reader, prefix)
		return us
	}
	return &unreadConn{
		Reader: Unread(conn, prefix),
		Conn:   conn,
	}
}

// errNoCloseWrite is returned by CloseWrite if the connection below has none.
// errors.ErrUnsupported needs a newer Go than this module.
var errNoCloseWrite = errors.New("half-close not supported")

type closeWriter interface {
	CloseWrite() error
}

type unreadConn struct {
	io.Reader
	net.Conn
}

func (c *unreadConn) Read(p []byte) (n int, err error) {
	return c.Reader.Read(p)
}

// CloseWrite passes a half-close on to the connection, which embedding it as a net.Conn hides.
func (c *unreadConn) CloseWrite() error {
	if cw, ok := c.Conn.(closeWriter); ok {
		return cw.CloseWrite()
	}
	return errNoCloseWrite
}

func UnwrapUnread(reader io.Reader) (io.Reader, []byte) {
	if u, ok := reader.(*unread); ok {
		return u.reader, u.prefix
	}
	return reader, nil
}

func Unread(reader io.Reader, prefix []byte) io.Reader {
	if len(prefix) == 0 {
		return reader
	}
	if ur, ok := reader.(*unread); ok {
		ur.prefix = append(prefix, ur.prefix...)
		return reader
	}
	return &unread{
		prefix: prefix,
		reader: reader,
	}
}

type unread struct {
	prefix []byte
	reader io.Reader
}

func (u *unread) Read(p []byte) (n int, err error) {
	if len(u.prefix) == 0 {
		return u.reader.Read(p)
	}
	n = copy(p, u.prefix)
	u.prefix = u.prefix[n:]
	if len(u.prefix) == 0 {
		u.prefix = nil
	}
	return n, nil
}
