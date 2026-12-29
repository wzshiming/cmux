package cmux

import (
	"errors"
	"io"
	"net"
)

func UnwrapUnreadConn(conn net.Conn) (net.Conn, []byte) {
	if us, ok := asUnreadConn(conn); ok {
		_, prefix := UnwrapUnread(us.Reader)
		return us.Conn, prefix
	}
	return conn, nil
}

func UnreadConn(conn net.Conn, prefix []byte) net.Conn {
	if len(prefix) == 0 {
		return conn
	}
	if us, ok := asUnreadConn(conn); ok {
		us.Reader = Unread(us.Reader, prefix)
		return conn
	}
	us := &unreadConn{
		Reader: Unread(conn, prefix),
		Conn:   conn,
	}
	if inner, ok := conn.(copier); ok {
		return &copyUnreadConn{unreadConn: us, inner: inner}
	}
	return us
}

func asUnreadConn(conn net.Conn) (*unreadConn, bool) {
	switch c := conn.(type) {
	case *unreadConn:
		return c, true
	case *copyUnreadConn:
		return c.unreadConn, true
	}
	return nil, false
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

// copier is a connection that copies by itself, as *net.TCPConn does, which
// on Linux has the system move the bytes between two sockets.
type copier interface {
	io.ReaderFrom
	io.WriterTo
}

// copyUnreadConn is an unreadConn whose connection copies by itself. One whose
// connection does not has no such methods, as io.CopyBuffer would leave its
// buffer unused for them.
type copyUnreadConn struct {
	*unreadConn
	inner copier
}

func (c *copyUnreadConn) ReadFrom(r io.Reader) (int64, error) {
	return c.inner.ReadFrom(r)
}

// WriteTo writes what is left of the prefix, and has the connection copy the rest.
func (c *copyUnreadConn) WriteTo(w io.Writer) (int64, error) {
	var written int64
	if u, ok := c.Reader.(*unread); ok && len(u.prefix) > 0 {
		n, err := w.Write(u.prefix)
		u.prefix = u.prefix[n:]
		written = int64(n)
		if err != nil {
			return written, err
		}
	}
	n, err := c.inner.WriteTo(w)
	return written + n, err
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
